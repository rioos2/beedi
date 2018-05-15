// Copyright (c) 2018 Rio Advancement Inc.

package horizontalscaler

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	autoscalingv2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	autoscalingclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	autoscalinginformers "gitlab.com/rioos/beedi/pkg/client/informers/autoscaling/v1"
	autoscalinglisters "gitlab.com/rioos/beedi/pkg/client/listers/autoscaling/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	apiequality "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/equality"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

var (
	tolerance           = 0.1
	scaleUpLimitFactor  = 2.0
	scaleUpLimitMinimum = 4.0
)

func calculateScaleUpLimit(resource int32) int32 {
	return int32(math.Max(scaleUpLimitFactor*float64(resource), scaleUpLimitMinimum))
}

type VerticalScalingController struct {
	aranClient     clientset.Interface
	vsNamespacer   autoscalingclient.VerticalScalingsGetter
	replicaCalc    *ReplicaCalculator
	eventRecorder  record.EventRecorder
	vsLister       autoscalinglisters.VerticalLister
	vsListerSynced cache.InformerSyncedMap
	queue          workqueue.RateLimitingInterface
}

func NewVerticalScalingController(
	evtNamespacer v1core.EventsGetter,
	vsNamespacer autoscalingclient.VerticalScalingsGetter,
	vsInformer autoscalinginformers.VerticalScalingsInformer,
	resyncPeriod time.Duration,
	aranClient clientset.Interface,
) *VerticalScalingController {

	broadcaster := record.NewBroadcaster()

	broadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: evtNamespacer.Events("")})
	recorder := broadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "verticalscaler"})
	vsController := &VerticalScalingController{
		eventRecorder: recorder,
		vsNamespacer:  vsNamespacer,
		replicaCalc:   NewReplicaCalculator(aranClient),
		aranClient:    aranClient,
		queue:         workqueue.NewNamedRateLimitingQueue(NewDefaultHPARateLimiter(resyncPeriod), "verticalscaler"),
	}

	vsInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc:    vsController.enqueueVS,
			UpdateFunc: vsController.updateVS,
			DeleteFunc: vsController.deleteVS,
		},
		resyncPeriod,
	)
	vsController.vsLister = vsInformer.Lister()
	vsController.vsListerSynced = map[string]cache.InformerSynced{
		"horizontal-scalling": vsInformer.Informer().HasSynced,
	}
	return vsController
}

func (a *VerticalScalingController) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer a.queue.ShutDown()
	glog.Infof("Starting VS controller")

	defer glog.Infof("Shutting down VS controller")

	if !controller.WaitForCacheSyncMap("VS", stopCh, a.vsListerSynced) {
		return
	}

	// start a single worker (we may wish to start more in the future)
	go wait.Until(a.worker, time.Second, stopCh)

	<-stopCh
}

// obj could be an *v1.VerticalScaling, or a DeletionFinalStateUnknown marker item.
func (a *VerticalScalingController) updateVS(old, cur interface{}) {
	a.enqueueVS(cur)
}

// obj could be an *v1.VerticalScaling, or a DeletionFinalStateUnknown marker item.
func (a *VerticalScalingController) enqueueVS(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}

	// always add rate-limitted so we don't fetch metrics more that once per resync interval
	a.queue.AddRateLimited(key)
}

func (a *VerticalScalingController) deleteVS(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}

	// TODO: could we leak if we fail to get the key?
	a.queue.Forget(key)
}

func (a *VerticalScalingController) worker() {
	for a.processNextWorkItem() {
	}
	glog.Infof("Vertical scaler controller worker shutting down")
}

func (a *VerticalScalingController) processNextWorkItem() bool {

	key, quit := a.queue.Get()
	if quit {
		return false
	}

	defer a.queue.Done(key)

	err := a.reconcileKey(key.(string))

	if err == nil {
		// don't "forget" here because we want to only process a given HPA once per resync interval
		return true
	}

	a.queue.AddRateLimited(key)
	utilruntime.HandleError(err)
	return true
}

func (a *VerticalScalingController) computeResourcesForMetrics(vs *autoscalingv2.VerticalScaling) (resource autoscalingv2.VerticalScalingResource, metric string, statuses []autoscalingv2.MetricStatus, timestamp time.Time, err error) {

	metricSpecs := vs.Spec.Metrics
	currentResources := vs.Status.CurrentResource
	asmfid := autoscalingv2.GetFactoryIdInObjectMeta(vs.ObjectMeta)
	statuses = make([]autoscalingv2.MetricStatus, len(metricSpecs))
	resourcesMetrics, err := a.aranClient.Autoscalingv1().Assemblysmetrics().List(asmfid)
	if err != nil {
		return autoscalingv2.VerticalScalingResource{}, "", nil, time.Time{}, fmt.Errorf("Unable to get metrics for resources: %v", err)
	}
	scalingMetrics := make(map[string]autoscalingv2.AssemblyMetricsInfo)
	for _, scalingMetric := range resourcesMetrics.Items {
		if len(scalingMetric.Metrics) > 0 {
			scalingMetrics = scalingMetric.Metrics
		}
	}
	for i, metricSpec := range metricSpecs {

		var resourceCountProposal int32
		var timestampProposal time.Time
		var metricNameProposal string
		var currentUtilization float64
		var currentResource int32
		metricName := string(metricSpec.Resource.Name)
		glog.Infof("%#v", currentUtilization)
		switch metricSpec.Type {

		case autoscalingv2.ResourceMetricSourceType:
			switch {
			case metricSpec.Resource.Name == "cpu":
				currentResource = currentResources.CPU
			case metricSpec.Resource.Name == "memory":
				currentResource = currentResources.RAM
			default:
				currentResource = 0
			}
			if metricSpec.Resource != nil {
				MaxTargetValue, _ := strconv.ParseFloat(metricSpec.Resource.MaxTargetValue, 64)
				metricss := autoscalingv2.GetMetricsData(scalingMetrics[metricName])
				resourceCountProposal, currentUtilization, timestampProposal, err = a.replicaCalc.GetRawResources(currentResource, MaxTargetValue, metricSpec.Resource.Name, metricss, asmfid)
				if err != nil {
					a.eventRecorder.Event(vs, v1.EventTypeWarning, "FailedGetResourceMetric", err.Error()) //TODO api
					return autoscalingv2.VerticalScalingResource{}, "", nil, time.Time{}, fmt.Errorf("failed to get %s utilization: %v", metricSpec.Resource.Name, err)
				}
				//TODO proper status update and take look at set conditions
				metricNameProposal = fmt.Sprintf("%s resource", metricSpec.Resource.Name)
				statuses[i] = autoscalingv2.MetricStatus{
					Type: autoscalingv2.ResourceMetricSourceType,
					Resource: &autoscalingv2.ResourceMetricStatus{
						Name: metricSpec.Resource.Name,
						// CurrentAverageValue: *resource.NewMilliQuantity(rawProposal, resource.DecimalSI),//TODO
					},
				}
			}
		default:
			errMsg := fmt.Sprintf("unknown metric source type %q", string(metricSpec.Type))
			a.eventRecorder.Event(vs, v1.EventTypeWarning, "InvalidMetricSourceType", errMsg)
			// setCondition(vs, autoscalingv2.ScalingActive, v1.ConditionFalse, "InvalidMetricSourceType", "the HPA was unable to compute the replica count: %s", errMsg)
			return autoscalingv2.VerticalScalingResource{}, "", nil, time.Time{}, fmt.Errorf(errMsg)
		}

		if metricSpec.Resource.Name == "cpu" {
			timestamp = timestampProposal
			resource.CPU = resourceCountProposal * vs.Status.CurrentResource.CPU
			metric = metricNameProposal
		}
		if metricSpec.Resource.Name == "memory" {
			timestamp = timestampProposal
			resource.RAM = resourceCountProposal * vs.Status.CurrentResource.RAM
			metric = metricNameProposal
		}
	}

	// setCondition(hs, autoscalingv2.ScalingActive, v1.ConditionTrue, "ValidMetricFound", "the HPA was able to succesfully calculate a replica count from %s", metric)
	return resource, metric, statuses, timestamp, nil
}

func (a *VerticalScalingController) reconcileKey(key string) error {
	vs, err := a.vsLister.Get(key)
	if errors.IsNotFound(err) {
		glog.Infof("Verticalscaling has been deleted %v", key)
		return nil
	}
	return a.reconcileAutoscaler(vs)
}

func (a *VerticalScalingController) reconcileAutoscaler(vsv1Shared *autoscalingv2.VerticalScaling) error {

	// make a copy so that we never mutate the shared informer cache (conversion can mutate the object)
	vsv1Raw, err := api.Scheme.DeepCopy(vsv1Shared)
	if err != nil {
		a.eventRecorder.Event(vsv1Shared, v1.EventTypeWarning, "FailedConvertVS", err.Error())
		return fmt.Errorf("failed to deep-copy the VS: %v", err)
	}

	vsv1 := vsv1Raw.(*autoscalingv2.VerticalScaling)
	if err != nil {
		a.eventRecorder.Event(vsv1, v1.EventTypeWarning, "FailedConvertVS", err.Error())

		return fmt.Errorf("failed to convert the given VS to %s: %v", autoscalingv2.SchemeGroupVersion.String(), err)
	}
	vs := vsv1Raw.(*autoscalingv2.VerticalScaling)

	//Here decide wheather vs going to scale or not.
	if vs.ScaleType == string(autoscalingv2.ScaleTypeManualVS) {
		glog.Infof("Replicas is in manual mode")

		return nil
	} else if vs.State == string(autoscalingv2.VSStateLimitReached) {
		glog.Infof("Scaling limit reached")
		return nil
	} else {
		vs.State = string(autoscalingv2.VSStateAbleToScale)
	}

	vsStatusOriginalRaw, err := api.Scheme.DeepCopy(&vs.Status)
	if err != nil {
		a.eventRecorder.Event(vsv1Shared, v1.EventTypeWarning, "FailedConvertS", err.Error())
		return fmt.Errorf("failed to deep-copy the HS status: %v", err)
	}
	vsStatusOriginal := vsStatusOriginalRaw.(*autoscalingv2.VerticalScalingStatus)

	if err != nil {
		a.eventRecorder.Event(vs, v1.EventTypeWarning, "FailedGetScale", err.Error())
		// setCondition(vs, autoscalingv2.AbleToScale, v1.ConditionFalse, "FailedGetScale", "the HPA controller was unable to get the target's current scale: %v", err)
		//has to be enabled
		a.updateStatusIfNeeded(vsStatusOriginal, vs)
		return fmt.Errorf("failed to query scale subresource for %v", err)
	}
	setCondition(vs, autoscalingv2.AbleToScale, v1.ConditionTrue, "SucceededGetScale", "the metrics controller was able to get the target's current scale")
	currentResource := vs.Status.CurrentResource
	var metricStatuses []autoscalingv2.MetricStatus
	glog.V(4).Infof("%v", metricStatuses)
	metricDesiredResources := autoscalingv2.VerticalScalingResource{}
	metricName := ""
	metricTimestamp := time.Time{}

	desiredResource := autoscalingv2.VerticalScalingResource{}
	rescaleReason := ""
	timestamp := time.Now()

	rescale := true

	if currentResource.CPU > vs.Spec.MaxResource.CPU || currentResource.RAM > vs.Spec.MaxResource.RAM {
		rescaleReason = "Current number of resource above MaxResorce"
		desiredResource = vs.Spec.MaxResource
	} else if currentResource.CPU < vs.Spec.MinResource.CPU || currentResource.RAM < vs.Spec.MinResource.RAM {
		rescaleReason = "Current number of resource below MinResource"
		desiredResource = vs.Spec.MinResource
	} else {
		metricDesiredResources, metricName, metricStatuses, metricTimestamp, err = a.computeResourcesForMetrics(vs)
		if err != nil {
			//need to enable
			a.setcurrentResourceInStatus(vs, currentResource)
			if err := a.updateStatusIfNeeded(vsStatusOriginal, vs); err != nil {
				utilruntime.HandleError(err)
			}
			a.eventRecorder.Event(vs, v1.EventTypeWarning, "FailedComputeMetricsResources", err.Error())
			return fmt.Errorf("failed to compute desired resource based on metrics for %v", err)
		}
		glog.V(4).Infof("proposing %s desired resource (based on %s from %s) %s", metricDesiredResources, metricName, timestamp, metricStatuses)

		rescaleMetric := ""
		if metricDesiredResources.CPU > desiredResource.CPU || metricDesiredResources.RAM > desiredResource.RAM {
			desiredResource = metricDesiredResources
			timestamp = metricTimestamp
			rescaleMetric = metricName
		}
		if desiredResource.CPU > currentResource.CPU || desiredResource.RAM > currentResource.RAM {
			rescaleReason = fmt.Sprintf("%s above target", rescaleMetric)
		}
		if desiredResource.CPU < currentResource.CPU || desiredResource.RAM < currentResource.RAM {
			rescaleReason = "All metrics below target"
		}
		scaleUpLimitCpu := calculateScaleUpLimit(currentResource.CPU)
		scaleUpLimitRam := calculateScaleUpLimit(currentResource.RAM)

		switch {
		case desiredResource.CPU > scaleUpLimitCpu:
			setCondition(vs, autoscalingv2.ScalingLimited, v1.ConditionTrue, "ScaleUpLimit", "the desired resource count is increasing faster than the maximum scale rate")
			desiredResource.CPU = scaleUpLimitCpu
		case desiredResource.RAM > scaleUpLimitRam:
			setCondition(vs, autoscalingv2.ScalingLimited, v1.ConditionTrue, "ScaleUpLimit", "the desired resource count is increasing faster than the maximum scale rate")
			desiredResource.RAM = scaleUpLimitRam
		case desiredResource.CPU < vs.Spec.MinResource.CPU || desiredResource.RAM < vs.Spec.MinResource.RAM:
			// make sure we aren't below our minimum
			setCondition(vs, autoscalingv2.ScalingLimited, v1.ConditionTrue, "TooFewReplicas", "the desired resource count was less than the minimum resource count")
			desiredResource = vs.Spec.MinResource
		case desiredResource.CPU > vs.Spec.MaxResource.CPU || desiredResource.RAM > vs.Spec.MaxResource.RAM:
			// make sure we aren't above our maximum
			setCondition(vs, autoscalingv2.ScalingLimited, v1.ConditionTrue, "TooManyReplicas", "the desired resource count was more than the maximum resource count")
			desiredResource = vs.Spec.MaxResource
		default:
			// mark that we're within acceptible limits
			setCondition(vs, autoscalingv2.ScalingLimited, v1.ConditionFalse, "DesiredWithinRange", "the desired resource count is within the acceptible range")
		}
		rescale = a.shouldScale(currentResource, desiredResource)
	}
	if rescale {
		setCondition(vs, autoscalingv2.AbleToScale, v1.ConditionTrue, "SucceededRescale", "the VS controller was able to update the target scale to %d", desiredResource)
		a.eventRecorder.Eventf(vs, v1.EventTypeNormal, "SuccessfulRescale", "New size: %d; reason: %s", desiredResource, rescaleReason)
		glog.Infof("Successful rescale of %s, old size: %d, new size: %d, reason: %s",
			vs.Name, currentResource, desiredResource, rescaleReason)
	} else {
		glog.V(4).Infof("decided not to scale to %v (last scale time was %s)", desiredResource, vs.Status.LastScaleTime)
		desiredResource = currentResource
	}
	a.setStatus(vs, currentResource, desiredResource, rescale)
	return a.updateStatusIfNeeded(vsStatusOriginal, vs)
}

func (a *VerticalScalingController) shouldScale(currentResource, desiredResource autoscalingv2.VerticalScalingResource) bool {

	if desiredResource == currentResource {
		glog.V(4).Infof("Rescale can't processing desiredResource:%#v and currentResource:%#v are same", desiredResource, currentResource)
		return false
	}

	// Going down only if the usageRatio dropped significantly below the target.
	if desiredResource.CPU < currentResource.CPU || desiredResource.RAM < currentResource.RAM {
		return true
	}

	// Going up only if the usage ratio increased significantly above the target.
	if desiredResource.CPU > currentResource.CPU || desiredResource.RAM > currentResource.RAM {
		return true
	}
	return false
}

// setcurrentResourceInStatus sets the current replica count in the status of the HPA.
func (a *VerticalScalingController) setcurrentResourceInStatus(vs *autoscalingv2.VerticalScaling, currentResource autoscalingv2.VerticalScalingResource) {
	a.setStatus(vs, currentResource, vs.Status.DesiredResource, false)
}

// setStatus recreates the status of the given HPA, updating the current and
// desired replicas, as well as the metric statuses
func (a *VerticalScalingController) setStatus(vs *autoscalingv2.VerticalScaling, currentResource autoscalingv2.VerticalScalingResource, desiredResource autoscalingv2.VerticalScalingResource, rescale bool) {
	vs.Status = autoscalingv2.VerticalScalingStatus{
		CurrentResource: currentResource,
		DesiredResource: desiredResource,
		LastScaleTime:   vs.Status.LastScaleTime,
		// CurrentMetrics:  metricStatuses,
		// Conditions:      vs.Status.Conditions,
	}
}

// updateStatusIfNeeded calls updateStatus only if the status of the new HPA is not the same as the old status
func (a *VerticalScalingController) updateStatusIfNeeded(oldStatus *autoscalingv2.VerticalScalingStatus, newHS *autoscalingv2.VerticalScaling) error {
	// skip a write if we wouldn't need to update
	if apiequality.Semantic.DeepEqual(oldStatus, &newHS.Status) {
		return nil
	}
	return a.updateStatus(newHS)
}

func (a *VerticalScalingController) updateStatus(vs *autoscalingv2.VerticalScaling) error {
	_, err := a.vsNamespacer.VerticalScalings().UpdateStatus(vs)
	if err != nil {
		a.eventRecorder.Event(vs, v1.EventTypeWarning, "FailedUpdateStatus", err.Error())
		return fmt.Errorf("Failed to update status for %s: %v", vs.Name, err)
	}
	_, err = a.vsNamespacer.VerticalScalings().ScaleGet(vs.Id)
	if err != nil {
		a.eventRecorder.Event(vs, v1.EventTypeWarning, "FailedScale", err.Error())
		return fmt.Errorf("Failed to scale assembly for %s: %v", vs.Id, err)
	}
	glog.V(2).Infof("Successfully updated status for %s", vs.Name)
	return nil
}

func setCondition(vs *autoscalingv2.VerticalScaling, conditionType autoscalingv2.HorizontalScalerConditionType, status v1.ConditionStatus, reason, message string, args ...interface{}) {
	//vs.Status.Conditions = setConditionInList(vs.Status.Conditions, conditionType, status, reason, message, args...)
}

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

func calculateScaleUpLimit(currentReplicas int32) int32 {
	return int32(math.Max(scaleUpLimitFactor*float64(currentReplicas), scaleUpLimitMinimum))
}

type HorizontalScalerController struct {
	aranClient     clientset.Interface
	hsNamespacer   autoscalingclient.HorizontalScalersGetter
	replicaCalc    *ReplicaCalculator
	eventRecorder  record.EventRecorder
	hsLister       autoscalinglisters.HorizontalLister
	hsListerSynced cache.InformerSyncedMap
	queue          workqueue.RateLimitingInterface
}

func NewHorizontalScalerController(
	evtNamespacer v1core.EventsGetter,
	hsNamespacer autoscalingclient.HorizontalScalersGetter,
	hsInformer autoscalinginformers.HorizontalScalersInformer,
	resyncPeriod time.Duration,
	aranClient clientset.Interface,
) *HorizontalScalerController {

	broadcaster := record.NewBroadcaster()

	broadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: evtNamespacer.Events("")})
	recorder := broadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "horizontalscaler"})
	hsController := &HorizontalScalerController{
		eventRecorder: recorder,
		hsNamespacer:  hsNamespacer,
		replicaCalc:   NewReplicaCalculator(aranClient),
		aranClient:    aranClient,
		queue:         workqueue.NewNamedRateLimitingQueue(NewDefaultHPARateLimiter(resyncPeriod), "horizontalscaler"),
	}

	hsInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc:    hsController.enqueueHS,
			UpdateFunc: hsController.updateHS,
			DeleteFunc: hsController.deleteHS,
		},
		resyncPeriod,
	)
	hsController.hsLister = hsInformer.Lister()
	hsController.hsListerSynced = map[string]cache.InformerSynced{
		"horizontal-scalling": hsInformer.Informer().HasSynced,
	}

	return hsController
}

func (a *HorizontalScalerController) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer a.queue.ShutDown()
	glog.Infof("Starting HS controller")

	defer glog.Infof("Shutting down HS controller")

	if !controller.WaitForCacheSyncMap("HS", stopCh, a.hsListerSynced) {
		return
	}

	// start a single worker (we may wish to start more in the future)
	go wait.Until(a.worker, time.Second, stopCh)

	<-stopCh
}

// obj could be an *v1.HorizontalScaling, or a DeletionFinalStateUnknown marker item.
func (a *HorizontalScalerController) updateHS(old, cur interface{}) {
	a.enqueueHS(cur)
}

// obj could be an *v1.HorizontalScaling, or a DeletionFinalStateUnknown marker item.
func (a *HorizontalScalerController) enqueueHS(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
		return
	}

	// always add rate-limitted so we don't fetch metrics more that once per resync interval
	a.queue.AddRateLimited(key)
}

func (a *HorizontalScalerController) deleteHS(obj interface{}) {
	key, err := controller.AccountKeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("Couldn't get key for object %+v: %v", obj, err))
		return
	}

	// TODO: could we leak if we fail to get the key?
	a.queue.Forget(key)
}

func (a *HorizontalScalerController) worker() {
	for a.processNextWorkItem() {
	}
	glog.Infof("Horizontal scaler controller worker shutting down")
}

func (a *HorizontalScalerController) processNextWorkItem() bool {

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

func (a *HorizontalScalerController) computeResourcesForMetrics(hs *autoscalingv2.HorizontalScaling) (replicas int32, resources []string, statuses []autoscalingv2.MetricStatus, timestamp time.Time, err error) {

	metricSpecs := hs.Spec.Metrics
	currentReplicas := hs.Status.CurrentReplicas
	asmfid := autoscalingv2.GetFactoryIdInObjectMeta(hs.ObjectMeta)
	statuses = make([]autoscalingv2.MetricStatus, len(metricSpecs))
	resourcesMetrics, err := a.aranClient.Autoscalingv1().Assemblysmetrics().List(asmfid)
	if err != nil {
		return 0, resources, nil, time.Time{}, fmt.Errorf("Unable to get metrics for resources: %v", err)
	}
	scalingMetrics := make(map[string]autoscalingv2.AssemblyMetricsInfo)
	for _, scalingMetric := range resourcesMetrics.Items {
		if len(scalingMetric.Metrics) > 0 {
			scalingMetrics = scalingMetric.Metrics
		}
	}

	if len(scalingMetrics) <= 0 {
		return 0, resources, nil, time.Time{}, fmt.Errorf("Unable to process metrics emptry: %v", err)
	}

	var totalReplicaProposals map[string]int32

	for i, metricSpec := range metricSpecs {
		var replicaCountProposal int32
		var timestampProposal time.Time
		var currentUtilization float64
		metricName := string(metricSpec.Resource.Name)
		glog.Infof("%#v", currentUtilization)
		switch metricSpec.Type {

		case autoscalingv2.ResourceMetricSourceType:
			if metricSpec.Resource != nil {
				MaxTargetValue, _ := strconv.ParseFloat(metricSpec.Resource.MaxTargetValue, 64)
				metricss := autoscalingv2.GetMetricsData(scalingMetrics[metricName])
				replicaCountProposal, currentUtilization, timestampProposal, err = a.replicaCalc.GetRawResourceReplicas(currentReplicas, MaxTargetValue, metricSpec.Resource.Name, metricss, asmfid)
				if err != nil {
					a.eventRecorder.Event(hs, nil, v1.EventTypeWarning, "FailedGetResourceMetric", err.Error()) //TODO api
					return 0, resources, nil, time.Time{}, fmt.Errorf("Failed to get %s utilization: %v", metricSpec.Resource.Name, err)
				}
				//TODO proper status update and take look at set conditions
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
			a.eventRecorder.Event(hs, nil, v1.EventTypeWarning, "InvalidMetricSourceType", errMsg)
			// setCondition(hs, autoscalingv2.ScalingActive, v1.ConditionFalse, "InvalidMetricSourceType", "the HPA was unable to compute the replica count: %s", errMsg)
			return 0, resources, nil, time.Time{}, fmt.Errorf(errMsg)
		}
		//TODO decide scale up or down by using relicas count
		if replicas == 0 || replicaCountProposal > replicas {
			timestamp = timestampProposal
			totalReplicaProposals[metricName] = replicaCountProposal
			resources = append(resources, metricName)
		}
	}

	for _, proposalcount := range totalReplicaProposals {
		if proposalcount > replicas {
			// Have decide to choose which proposal
			replicas = proposalcount
		}
	}

	// setCondition(hs, autoscalingv2.ScalingActive, v1.ConditionTrue, "ValidMetricFound", "the HPA was able to succesfully calculate a replica count from %s", metric)
	return replicas, resources, statuses, timestamp, nil
}

func (a *HorizontalScalerController) reconcileKey(key string) error {
	hs, err := a.hsLister.Get(key)
	if errors.IsNotFound(err) {
		glog.Infof("Horizontalscaling has been deleted %v", key)
		return nil
	}
	return a.reconcileAutoscaler(hs)
}

func (a *HorizontalScalerController) reconcileAutoscaler(hsv1Shared *autoscalingv2.HorizontalScaling) error {

	// TODO: Rio/OS Temporary fix : https://gitlab.com/rioos/beedi/issues/64 Informer cache doesn't get updated data
	// make a copy so that we never mutate the shared informer cache (conversion can mutate the object)
	hsv1Raw, err := api.Scheme.DeepCopy(hsv1Shared)
	if err != nil {
		a.eventRecorder.Event(hsv1Shared, nil, v1.EventTypeWarning, "FailedConvertHS", err.Error())
		return fmt.Errorf("Failed to deep-copy the HS (%s): %v", hsv1Shared.Name, err)
	}

	hsv1 := hsv1Raw.(*autoscalingv2.HorizontalScaling)
	if err != nil {
		a.eventRecorder.Event(hsv1, nil, v1.EventTypeWarning, "FailedConvertHS", err.Error())
		return fmt.Errorf("Failed to convert the given HS to %s: %v", autoscalingv2.SchemeGroupVersion.String(), err)
	}
	hs := hsv1Raw.(*autoscalingv2.HorizontalScaling)
	//Here decide wheather hs going to scale or not.
	if hs.ScaleType == string(autoscalingv2.ScaleTypeManualHS) {
		glog.Infof("Replicas is in manual mode")
		return nil
	} else if hs.State == string(autoscalingv2.HSStateLimitReached) {
		glog.Infof("Scaling limit reached")
		return nil
	} else {
		hs.State = string(autoscalingv2.HSStateAbleToScale)
	}

	hsStatusOriginalRaw, err := api.Scheme.DeepCopy(&hs.Status)
	if err != nil {
		a.eventRecorder.Event(hsv1Shared, nil, v1.EventTypeWarning, "FailedConvertS", err.Error())
		return fmt.Errorf("failed to deep-copy the HS status: %v", err)
	}
	hsStatusOriginal := hsStatusOriginalRaw.(*autoscalingv2.HorizontalScalerStatus)

	if err != nil {
		a.eventRecorder.Event(hs, nil, v1.EventTypeWarning, "FailedGetScale", err.Error())
		// setCondition(hs, autoscalingv2.AbleToScale, v1.ConditionFalse, "FailedGetScale", "the HPA controller was unable to get the target's current scale: %v", err)
		//has to be enabled
		a.updateStatusIfNeeded(hsStatusOriginal, hs)
		return fmt.Errorf("failed to query scale subresource for %v", err)
	}
	setCondition(hs, autoscalingv2.AbleToScale, v1.ConditionTrue, "SucceededGetScale", "the metrics controller was able to get the target's current scale")
	currentReplicas := hs.Status.CurrentReplicas
	var metricStatuses []autoscalingv2.MetricStatus
	glog.V(4).Infof("%v", metricStatuses)
	metricDesiredReplicas := int32(0)
	resources := []string{}
	metricTimestamp := time.Time{}

	desiredReplicas := int32(0)
	rescaleReason := ""
	timestamp := time.Now()
	fmt.Printf(rescaleReason)

	rescale := true
	if currentReplicas > hs.Spec.MaxReplicas {
		rescaleReason = "Current number of replicas above MaxReplicas"
		desiredReplicas = hs.Spec.MaxReplicas
	} else if hs.Spec.MinReplicas != nil && currentReplicas < *hs.Spec.MinReplicas {
		rescaleReason = "Current number of replicas below MinReplicas"
		desiredReplicas = *hs.Spec.MinReplicas
	} else if currentReplicas == 0 {
		rescaleReason = "Current number of replicas must be greater than 0"
		desiredReplicas = 1
	} else {
		glog.V(4).Infof("Calculate HS (%s) resources metrics", hs.Name)
		metricDesiredReplicas, resources, metricStatuses, metricTimestamp, err = a.computeResourcesForMetrics(hs)
		if err != nil {
			//need to enable
			a.setCurrentReplicasInStatus(hs, currentReplicas)
			if err := a.updateStatusIfNeeded(hsStatusOriginal, hs); err != nil {
				utilruntime.HandleError(err)
			}
			a.eventRecorder.Event(hs, nil, v1.EventTypeWarning, "FailedComputeMetricsReplicas", err.Error())
			return fmt.Errorf("Failed to compute desired number of replicas based on listed metrics for %v", err)
		}
		glog.V(4).Infof("Proposing %s desired replicas (based on %v from %s) %s", metricDesiredReplicas, resources, timestamp, metricStatuses)

		if metricDesiredReplicas > desiredReplicas {
			desiredReplicas = metricDesiredReplicas
			timestamp = metricTimestamp
		}
		if desiredReplicas > currentReplicas {
			rescaleReason = fmt.Sprintf("%s above target", resources)
		}
		if desiredReplicas < currentReplicas {
			rescaleReason = "All metrics below target"
		}
		scaleUpLimit := calculateScaleUpLimit(currentReplicas)

		switch {
		case desiredReplicas > scaleUpLimit:
			setCondition(hs, autoscalingv2.ScalingLimited, v1.ConditionTrue, "ScaleUpLimit", "the desired replica count is increasing faster than the maximum scale rate")
			desiredReplicas = scaleUpLimit
		case desiredReplicas == 0:
			//  never scale down to 0, reserved for disabling autoscaling
			setCondition(hs, autoscalingv2.ScalingLimited, v1.ConditionTrue, "TooFewReplicas", "the desired replica count was zero")
			desiredReplicas = 1
		case hs.Spec.MinReplicas != nil && desiredReplicas < *hs.Spec.MinReplicas:
			// make sure we aren't below our minimum
			setCondition(hs, autoscalingv2.ScalingLimited, v1.ConditionTrue, "TooFewReplicas", "the desired replica count was less than the minimum replica count")
			desiredReplicas = *hs.Spec.MinReplicas
		case desiredReplicas > hs.Spec.MaxReplicas:
			// make sure we aren't above our maximum
			setCondition(hs, autoscalingv2.ScalingLimited, v1.ConditionTrue, "TooManyReplicas", "the desired replica count was more than the maximum replica count")
			desiredReplicas = hs.Spec.MaxReplicas
		default:
			// mark that we're within acceptible limits
			setCondition(hs, autoscalingv2.ScalingLimited, v1.ConditionFalse, "DesiredWithinRange", "the desired replica count is within the acceptible range")
		}
		rescale = a.shouldScale(hs, currentReplicas, desiredReplicas, timestamp)
	}
	if rescale {
		setCondition(hs, autoscalingv2.AbleToScale, v1.ConditionTrue, "SucceededRescale", "the HPA controller was able to update the target scale to %d", desiredReplicas)
		a.eventRecorder.Eventf(hs, nil, v1.EventTypeNormal, "SuccessfulRescale", "New size: %d; reason: %s", desiredReplicas, rescaleReason)
		glog.Infof("Successful rescale of %s, old size: %d, new size: %d, reason: %s",
			hs.Name, currentReplicas, desiredReplicas, rescaleReason)
	} else {
		glog.V(4).Infof("Decided not to scale to %v (last scale time was %s)", desiredReplicas, hs.Status.LastScaleTime)
		desiredReplicas = currentReplicas
	}
	a.setStatus(hs, currentReplicas, desiredReplicas, rescale)
	return a.updateStatusIfNeeded(hsStatusOriginal, hs)
}

func (a *HorizontalScalerController) shouldScale(hs *autoscalingv2.HorizontalScaling, currentReplicas, desiredReplicas int32, timestamp time.Time) bool {
	var LastScaleTime time.Time
	var ScaleDownWaitTime, ScaleUpWaitTime int
	var err error

	if desiredReplicas == currentReplicas {
		glog.V(4).Infof("Rescale can't processing desiredReplicas:%#v and currentReplicas:%#v are same", desiredReplicas, currentReplicas)
		return false
	}

	LastScaleTime, err = time.Parse(time.RFC3339, hs.Status.LastScaleTime)
	ScaleDownWaitTime = int(hs.Spec.ScaleDownWaitTime)
	ScaleUpWaitTime = int(hs.Spec.ScaleUpWaitTime)
	if err != nil {
		fmt.Errorf("Invalid date/time format %s", err)
		// Going down only if the usageRatio dropped significantly below the target.
		if desiredReplicas < currentReplicas {
			return true
		}
		// Going up only if the usage ratio increased significantly above the target.
		if desiredReplicas > currentReplicas {
			return true
		}
	} else {
		// Going down only if the usageRatio dropped significantly below the target.
		if desiredReplicas < currentReplicas && LastScaleTime.Add(time.Duration(ScaleDownWaitTime)*time.Minute).Before(timestamp) {
			return true
		}

		// Going up only if the usage ratio increased significantly above the target.
		if desiredReplicas > currentReplicas && LastScaleTime.Add(time.Duration(ScaleUpWaitTime)*time.Minute).Before(timestamp) {
			return true
		}
	}

	return false
}

// func (a *HorizontalScalerController) handleService(serviceList *v1.ServiceList)(serviceLbFound bool, serviceRes *v1.Service, error) {
// 	var serviceLbFound bool
// 	var serviceRes v1.Service
// 	var err error
// 	for _, service := range serviceList.Items {
// 		if service.Type == clientv1.ServiceTypeLoadBalancer {
// 			serviceLbFound = true
// 			service.Status.Phase = clientv1.ServiceNeedtoupdate
// 			//update service
// 		 serviceRes, err = a.aranClient.CoreV1().Services().UpdateStatus(service)
// 				if err != nil {
// 					return true, nil, err
// 				}
// 			break
// 		}
// 	}
// 	if !serviceLbFound {
// 		//Create service
//
// 		serviceRes, err = a.aranClient.CoreV1().Services().Create(service)
// 		if err != nil {
// 			return false, nil, err
// 		}
// 	}
// 	// return false,nil,
// }

// setCurrentReplicasInStatus sets the current replica count in the status of the HPA.
func (a *HorizontalScalerController) setCurrentReplicasInStatus(hs *autoscalingv2.HorizontalScaling, currentReplicas int32) {
	a.setStatus(hs, currentReplicas, hs.Status.DesiredReplicas, false)
}

// setStatus recreates the status of the given HPA, updating the current and
// desired replicas, as well as the metric statuses
func (a *HorizontalScalerController) setStatus(hs *autoscalingv2.HorizontalScaling, currentReplicas, desiredReplicas int32, rescale bool) {
	hs.Status = autoscalingv2.HorizontalScalerStatus{
		CurrentReplicas: currentReplicas,
		DesiredReplicas: desiredReplicas,
		LastScaleTime:   hs.Status.LastScaleTime,
		// CurrentMetrics:  metricStatuses,
		// Conditions:      hs.Status.Conditions,
	}
}

// updateStatusIfNeeded calls updateStatus only if the status of the new HPA is not the same as the old status
func (a *HorizontalScalerController) updateStatusIfNeeded(oldStatus *autoscalingv2.HorizontalScalerStatus, newHS *autoscalingv2.HorizontalScaling) error {
	// skip a write if we wouldn't need to update
	if apiequality.Semantic.DeepEqual(oldStatus, &newHS.Status) {
		glog.V(4).Infof("Skip horizontalscaling status update, no changes in status")
		return nil
	}
	return a.updateStatus(newHS)
}

func (a *HorizontalScalerController) updateStatus(hs *autoscalingv2.HorizontalScaling) error {
	currentTime := time.Now()
	hs.Status.LastScaleTime = currentTime.Format(time.RFC3339)
	_, err := a.hsNamespacer.HorizontalScalers().UpdateStatus(hs)
	if err != nil {
		a.eventRecorder.Event(hs, nil, v1.EventTypeWarning, "FailedUpdateStatus", err.Error())
		return fmt.Errorf("Failed to update status for %s: %v", hs.Id, err)
	}
	_, err = a.hsNamespacer.HorizontalScalers().ScaleGet(hs.Id)
	if err != nil {
		a.eventRecorder.Event(hs, nil, v1.EventTypeWarning, "FailedScale", err.Error())
		return fmt.Errorf("Failed to scale assembly for %s: %v", hs.Id, err)
	}
	glog.V(2).Infof("Successfully updated status for %s", hs.Id)
	return nil
}

func setCondition(hs *autoscalingv2.HorizontalScaling, conditionType autoscalingv2.HorizontalScalerConditionType, status v1.ConditionStatus, reason, message string, args ...interface{}) {
	// hs.Status.Conditions = setConditionInList(hs.Status.Conditions, conditionType, status, reason, message, args...)
}

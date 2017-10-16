// Copyright (c) 2017 RioCorp Inc.

package podautoscaler

import (
	"fmt"
	"math"
	"strconv"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	autoscalingclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1"
	// extensionsclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/extensions/v1beta1"
	autoscalinginformers "gitlab.com/rioos/beedi/pkg/client/informers/autoscaling/v1"
	autoscalinglisters "gitlab.com/rioos/beedi/pkg/client/listers/autoscaling/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	autoscalingv2 "k8s.io/api/autoscaling/v1"
	"k8s.io/api/core/v1"
	clientv1 "k8s.io/api/core/v1"
	// extensions "k8s.io/api/extensions/v1beta1"
	apiequality "k8s.io/apimachinery/pkg/api/equality"
	"k8s.io/apimachinery/pkg/api/errors"
	// "k8s.io/apimachinery/pkg/labels"
	// "k8s.io/apimachinery/pkg/api/resource"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
)

var (
	tolerance = 0.1
	scaleUpLimitFactor  = 2.0
	scaleUpLimitMinimum = 4.0
)

func calculateScaleUpLimit(currentReplicas int32) int32 {
	return int32(math.Max(scaleUpLimitFactor*float64(currentReplicas), scaleUpLimitMinimum))
}

// UnsafeConvertToVersionVia is like api.Scheme.UnsafeConvertToVersion, but it does so via an internal version first.
// We use it since working with v2 is convenient here, but we want to use the v1 client (and
// can't just use the internal version).  Note that conversion mutates the object, so you need to deepcopy
// *before* you call this if the input object came out of a shared cache.
func UnsafeConvertToVersionVia(obj runtime.Object, externalVersion schema.GroupVersion) (runtime.Object, error) {
	objInt, err := api.Scheme.UnsafeConvertToVersion(obj, schema.GroupVersion{Group: externalVersion.Group, Version: runtime.APIVersionInternal})
	if err != nil {
		return nil, fmt.Errorf("failed to convert the given object to the internal version: %v", err)
	}

	objExt, err := api.Scheme.UnsafeConvertToVersion(objInt, externalVersion)
	if err != nil {
		return nil, fmt.Errorf("failed to convert the given object back to the external version: %v", err)
	}

	return objExt, err
}

type HorizontalScalerController struct {
	rioClient       clientset.Interface
	hsNamespacer    autoscalingclient.HorizontalPodAutoscalersGetter
	replicaCalc     *ReplicaCalculator
	eventRecorder   record.EventRecorder
	hsLister        autoscalinglisters.HorizontalLister
	hsListerSynced  cache.InformerSynced
	queue           workqueue.RateLimitingInterface
}

func NewHorizontalScalerController(
	evtNamespacer v1core.EventsGetter,
	hsNamespacer autoscalingclient.HorizontalPodAutoscalersGetter,
	hpaInformer autoscalinginformers.HorizontalPodAutoscalerInformer,
	resyncPeriod time.Duration,
	rioClient clientset.Interface,
) *HorizontalScalerController {

	broadcaster := record.NewBroadcaster()

	broadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: evtNamespacer.Events("")})
	recorder := broadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "horizontalscaler"})
	hsController := &HorizontalScalerController{
		eventRecorder:            recorder,
		hsNamespacer:            hsNamespacer,
		replicaCalc:              NewReplicaCalculator(rioClient),
		rioClient:                rioClient,
		queue: workqueue.NewNamedRateLimitingQueue(NewDefaultHPARateLimiter(resyncPeriod), "horizontalscaler"),
	}

	hpaInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc:    hsController.enqueueHS,
			UpdateFunc: hsController.updateHS,
			DeleteFunc: hsController.deleteHS,
		},
		resyncPeriod,
	)
	hsController.hsLister = hpaInformer.Lister()
	hsController.hsListerSynced = hpaInformer.Informer().HasSynced

	return hsController
}

func (a *HorizontalScalerController) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer a.queue.ShutDown()
	glog.Infof("Starting HS controller")

	defer glog.Infof("Shutting down HS controller")

	if !controller.WaitForCacheSync("HS", stopCh, a.hsListerSynced) {
		return
	}

	// start a single worker (we may wish to start more in the future)
	go wait.Until(a.worker, time.Second, stopCh)

	<-stopCh
}

// obj could be an *v1.HorizontalPodAutoscaler, or a DeletionFinalStateUnknown marker item.
func (a *HorizontalScalerController) updateHS(old, cur interface{}) {
	a.enqueueHS(cur)
}

// obj could be an *v1.HorizontalPodAutoscaler, or a DeletionFinalStateUnknown marker item.
func (a *HorizontalScalerController) enqueueHS(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}

	// always add rate-limitted so we don't fetch metrics more that once per resync interval
	a.queue.AddRateLimited(key)
}

func (a *HorizontalScalerController) deleteHS(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}

	// TODO: could we leak if we fail to get the key?
	a.queue.Forget(key)
}

func (a *HorizontalScalerController) worker() {
	for a.processNextWorkItem() {
	}
	glog.Infof("horizontal pod autoscaler controller worker shutting down")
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

// Computes the desired number of replicas for the metric specifications listed in the HPA, returning the maximum
// of the computed replica counts, a description of the associated metric, and the statuses of all metrics
// computed.
func (a *HorizontalScalerController) computeReplicasForMetrics(hpa *autoscalingv2.HorizontalPodAutoscaler, metricSpecs []autoscalingv2.MetricSpec) (shouldScaleUp bool, replicas int32, metric string, statuses []autoscalingv2.MetricStatus, timestamp time.Time, err error) {

	// currentReplicas := scale.Status.Replicas
	currentReplicas := hpa.Status.CurrentReplicas

	statuses = make([]autoscalingv2.MetricStatus, len(metricSpecs))

	for i, metricSpec := range metricSpecs {

		var replicaCountProposal int32
		// var utilizationProposal int64
		var timestampProposal time.Time
		var metricNameProposal string
		var doScaleUp bool
		var currentUtilization int64

		switch metricSpec.Type {

		case autoscalingv2.ResourceMetricSourceType:
			if metricSpec.Resource != nil {
				// var rawProposal int64
				// strconv.ParseInt(metricSpec.Resource.MaxTargetValue, 10, 64)
				// doScaleUp = false
				MaxTargetValue, _ := strconv.ParseInt(metricSpec.Resource.MaxTargetValue, 10, 64)
				doScaleUp, currentUtilization, timestampProposal, err = a.replicaCalc.GetRawResourceReplicas(currentReplicas, MaxTargetValue, metricSpec.Resource.Name, hpa.Id)
				glog.Infof("CurrentUtilization is :%v", currentUtilization)
				if err != nil {
					a.eventRecorder.Event(hpa, v1.EventTypeWarning, "FailedGetResourceMetric", err.Error())
					// setCondition(hpa, autoscalingv2.ScalingActive, v1.ConditionFalse, "FailedGetResourceMetric", "the HPA was unable to compute the replica count: %v", err)
					return false, 0, "", nil, time.Time{}, fmt.Errorf("failed to get %s utilization: %v", metricSpec.Resource.Name, err)
				}
				metricNameProposal = fmt.Sprintf("%s resource", metricSpec.Resource.Name)
				statuses[i] = autoscalingv2.MetricStatus{
					Type: autoscalingv2.ResourceMetricSourceType,
					Resource: &autoscalingv2.ResourceMetricStatus{
						Name:                metricSpec.Resource.Name,
						// CurrentAverageValue: *resource.NewMilliQuantity(rawProposal, resource.DecimalSI),//TODO
					},
				}
			}
		default:
			errMsg := fmt.Sprintf("unknown metric source type %q", string(metricSpec.Type))
			a.eventRecorder.Event(hpa, v1.EventTypeWarning, "InvalidMetricSourceType", errMsg)
			// setCondition(hpa, autoscalingv2.ScalingActive, v1.ConditionFalse, "InvalidMetricSourceType", "the HPA was unable to compute the replica count: %s", errMsg)
			return false, 0, "", nil, time.Time{}, fmt.Errorf(errMsg)
		}

		if replicas == 0 || replicaCountProposal > replicas {
			timestamp = timestampProposal
			replicas = replicaCountProposal
			metric = metricNameProposal
		}
		if doScaleUp {
			shouldScaleUp := true
			glog.Infof("Autoscaler ready to scale up :%v", shouldScaleUp)
		}
	}

	// setCondition(hpa, autoscalingv2.ScalingActive, v1.ConditionTrue, "ValidMetricFound", "the HPA was able to succesfully calculate a replica count from %s", metric)
	return shouldScaleUp, replicas, metric, statuses, timestamp, nil
}

func (a *HorizontalScalerController) reconcileKey(key string) error {
	hpa, err := a.hsLister.Get(key)
	if errors.IsNotFound(err) {
		glog.Infof("Horizontalscaling has been deleted %v", key)
		return nil
	}
	return a.reconcileAutoscaler(hpa)
}

func (a *HorizontalScalerController) reconcileAutoscaler(hpav1Shared *autoscalingv2.HorizontalPodAutoscaler) error {

	// make a copy so that we never mutate the shared informer cache (conversion can mutate the object)
	hpav1Raw, err := api.Scheme.DeepCopy(hpav1Shared)
	if err != nil {
		a.eventRecorder.Event(hpav1Shared, v1.EventTypeWarning, "FailedConvertHS", err.Error())
		return fmt.Errorf("failed to deep-copy the HS: %v", err)
	}

	// then, convert to autoscaling/v2, which makes our lives easier when calculating metrics
	hpav1 := hpav1Raw.(*autoscalingv2.HorizontalPodAutoscaler)
	// hpaRaw, err := UnsafeConvertToVersionVia(hpav1, autoscalingv2.SchemeGroupVersion)
	if err != nil {
		a.eventRecorder.Event(hpav1, v1.EventTypeWarning, "FailedConvertHS", err.Error())
		return fmt.Errorf("failed to convert the given HS to %s: %v", autoscalingv2.SchemeGroupVersion.String(), err)
	}
	hpa := hpav1Raw.(*autoscalingv2.HorizontalPodAutoscaler)

	hpaStatusOriginalRaw, err := api.Scheme.DeepCopy(&hpa.Status)
	if err != nil {
		a.eventRecorder.Event(hpav1Shared, v1.EventTypeWarning, "FailedConvertS", err.Error())
		return fmt.Errorf("failed to deep-copy the HS status: %v", err)
	}
	hpaStatusOriginal := hpaStatusOriginalRaw.(*autoscalingv2.HorizontalPodAutoscalerStatus)

	if err != nil {
		a.eventRecorder.Event(hpa, v1.EventTypeWarning, "FailedGetScale", err.Error())
		// setCondition(hpa, autoscalingv2.AbleToScale, v1.ConditionFalse, "FailedGetScale", "the HPA controller was unable to get the target's current scale: %v", err)
		//has to be enabled
		a.updateStatusIfNeeded(hpaStatusOriginal, hpa)
		return fmt.Errorf("failed to query scale subresource for %v", err)
	}
	setCondition(hpa, autoscalingv2.AbleToScale, v1.ConditionTrue, "SucceededGetScale", "the metrics controller was able to get the target's current scale")
	currentReplicas := hpa.Status.CurrentReplicas
	var metricStatuses []autoscalingv2.MetricStatus
	fmt.Println("%v", metricStatuses)
	metricDesiredReplicas := int32(0)
	metricName := ""
	metricTimestamp := time.Time{}
	shouldScaleUp := false

	desiredReplicas := int32(0)
	rescaleReason := ""
	timestamp := time.Now()

	rescale := true

	if hpa.Status.DesiredReplicas == 0 {
		// Autoscaling is disabled for this resource
		desiredReplicas = 0
		rescale = false
		setCondition(hpa, autoscalingv2.ScalingActive, v1.ConditionFalse, "ScalingDisabled", "scaling is disabled since the replica count of the target is zero")
		glog.V(4).Infof("%#v", metricTimestamp)
	} else if currentReplicas > hpa.Spec.MaxReplicas {
		rescaleReason = "Current number of replicas above MaxReplicas"
		desiredReplicas = hpa.Spec.MaxReplicas
	} else if hpa.Spec.MinReplicas != nil && currentReplicas < *hpa.Spec.MinReplicas {
		rescaleReason = "Current number of replicas below MinReplicas"
		desiredReplicas = *hpa.Spec.MinReplicas
	} else if currentReplicas == 0 {
		rescaleReason = "Current number of replicas must be greater than 0"
		desiredReplicas = 1
	} else {
		shouldScaleUp, metricDesiredReplicas, metricName, metricStatuses, metricTimestamp, err = a.computeReplicasForMetrics(hpa, hpa.Spec.Metrics)
		if err != nil {
			//need to enable
			a.setCurrentReplicasInStatus(hpa, currentReplicas)
			if err := a.updateStatusIfNeeded(hpaStatusOriginal, hpa); err != nil {
				utilruntime.HandleError(err)
			}
			a.eventRecorder.Event(hpa, v1.EventTypeWarning, "FailedComputeMetricsReplicas", err.Error())
			return fmt.Errorf("failed to compute desired number of replicas based on listed metrics for %v", err)
		}
		glog.V(4).Infof("proposing %v desired replicas (based on %s from %s) %s", metricDesiredReplicas, metricName, timestamp, metricStatuses)

		// if currentReplicas >= desiredReplicas {
		// 	desiredReplicas = metricDesiredReplicas
		// 	timestamp = metricTimestamp
		// 	rescaleMetric = metricName
		// }
		// if desiredReplicas > currentReplicas {
		// 	rescaleReason = fmt.Sprintf("%s above target", rescaleMetric)
		// }
		// if currentReplicas <= hpa.Spec.MaxReplicas || currentReplicas >= *hpa.Spec.MinReplicas {
		// 	doScaleUp = false
		// }

		// Do not upscale too much to prevent incorrect rapid increase of the number of master replicas caused by
		// bogus CPU usage report from heapster/nodelet (like in issue #32304).
		// scaleUpLimit := calculateScaleUpLimit(currentReplicas)

		// switch {
		// case desiredReplicas > scaleUpLimit:
		// 	setCondition(hpa, autoscalingv2.ScalingLimited, v1.ConditionTrue, "ScaleUpLimit", "the desired replica count is increasing faster than the maximum scale rate")
		// 	desiredReplicas = scaleUpLimit
		// case desiredReplicas == 0:
		// 	//  never scale down to 0, reserved for disabling autoscaling
		// 	setCondition(hpa, autoscalingv2.ScalingLimited, v1.ConditionTrue, "TooFewReplicas", "the desired replica count was zero")
		// 	desiredReplicas = 1
		// case hpa.Spec.MinReplicas != nil && desiredReplicas < *hpa.Spec.MinReplicas:
		// 	// make sure we aren't below our minimum
		// 	setCondition(hpa, autoscalingv2.ScalingLimited, v1.ConditionTrue, "TooFewReplicas", "the desired replica count was less than the minimum replica count")
		// 	desiredReplicas = *hpa.Spec.MinReplicas
		// case desiredReplicas > hpa.Spec.MaxReplicas:
		// 	// make sure we aren't above our maximum
		// 	setCondition(hpa, autoscalingv2.ScalingLimited, v1.ConditionTrue, "TooManyReplicas", "the desired replica count was more than the maximum replica count")
		// 	desiredReplicas = hpa.Spec.MaxReplicas
		// default:
		// 	// mark that we're within acceptible limits
		// 	setCondition(hpa, autoscalingv2.ScalingLimited, v1.ConditionFalse, "DesiredWithinRange", "the desired replica count is within the acceptible range")
		// }

		// rescale = a.shouldScale(hpa, currentReplicas, desiredReplicas, timestamp)
	}

	if currentReplicas > hpa.Spec.MaxReplicas {
		shouldScaleUp = false
	}

	if shouldScaleUp {
		assembly := controller.Assembly()
		assembly.Name = hpa.Spec.ScaleTargetRef + "replicas"
		assembly.ParentId = hpa.Spec.ScaleTargetRef
		_, err := a.rioClient.CoreV1().Assemblys().Create(assembly)
		if err != nil {
			return err
		}
		hpa.Status.CurrentReplicas++
		a.hsNamespacer.HorizontalPodAutoscalers().UpdateStatus(hpa)

		a.eventRecorder.Eventf(hpa, v1.EventTypeNormal, "SuccessfulRescale", "New size: %d; reason: %s", desiredReplicas, rescaleReason)
		glog.Infof("Successful rescale of %s, old size: %d, new size: %d, reason: %s",
			hpa.Name, currentReplicas, desiredReplicas, rescaleReason)
	} else {
		glog.V(4).Infof("decided not to scale to %v (last scale time was %s)", desiredReplicas, hpa.Status.LastScaleTime)
		desiredReplicas = currentReplicas
	}

	a.setStatus(hpa, currentReplicas, desiredReplicas, rescale)
	return a.updateStatusIfNeeded(hpaStatusOriginal, hpa)
	// return nil
}

func (a *HorizontalScalerController) shouldScale(hpa *autoscalingv2.HorizontalPodAutoscaler, currentReplicas, desiredReplicas int32, timestamp time.Time) bool {
	if desiredReplicas == currentReplicas {
		return false
	}

	// if hpa.Status.LastScaleTime == nil {
	// 	return true
	// }

	// Going down only if the usageRatio dropped significantly below the target
	// and there was no rescaling in the last downscaleForbiddenWindow.
	// if desiredReplicas < currentReplicas {
	// hpa.Status.CurrentReplicas--
	// 	return true
	// }

	// Going up only if the usage ratio increased significantly above the target
	// and there was no rescaling in the last upscaleForbiddenWindow.
	if desiredReplicas > currentReplicas {
		hpa.Status.CurrentReplicas++
		return true
	}

	return false
}

// setCurrentReplicasInStatus sets the current replica count in the status of the HPA.
func (a *HorizontalScalerController) setCurrentReplicasInStatus(hpa *autoscalingv2.HorizontalPodAutoscaler, currentReplicas int32) {
	a.setStatus(hpa, currentReplicas, hpa.Status.DesiredReplicas, false)
}

// setStatus recreates the status of the given HPA, updating the current and
// desired replicas, as well as the metric statuses
func (a *HorizontalScalerController) setStatus(hpa *autoscalingv2.HorizontalPodAutoscaler, currentReplicas, desiredReplicas int32, rescale bool) {
	hpa.Status = autoscalingv2.HorizontalPodAutoscalerStatus{
		CurrentReplicas: currentReplicas,
		DesiredReplicas: desiredReplicas,
		LastScaleTime:   hpa.Status.LastScaleTime,
		// CurrentMetrics:  metricStatuses,
		// Conditions:      hpa.Status.Conditions,
	}
}

// updateStatusIfNeeded calls updateStatus only if the status of the new HPA is not the same as the old status
func (a *HorizontalScalerController) updateStatusIfNeeded(oldStatus *autoscalingv2.HorizontalPodAutoscalerStatus, newHPA *autoscalingv2.HorizontalPodAutoscaler) error {
	// skip a write if we wouldn't need to update
	if apiequality.Semantic.DeepEqual(oldStatus, &newHPA.Status) {
		return nil
	}
	//return a.updateStatus(newHPA)
	return nil
}

func setCondition(hpa *autoscalingv2.HorizontalPodAutoscaler, conditionType autoscalingv2.HorizontalPodAutoscalerConditionType, status v1.ConditionStatus, reason, message string, args ...interface{}) {
	//hpa.Status.Conditions = setConditionInList(hpa.Status.Conditions, conditionType, status, reason, message, args...)
}

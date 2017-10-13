// Copyright (c) 2017 RioCorp Inc.

package podautoscaler

import (
	"fmt"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	autoscalingclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1"
	extensionsclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/extensions/v1beta1"
	autoscalinginformers "gitlab.com/rioos/beedi/pkg/client/informers/autoscaling/v1"
	autoscalinglisters "gitlab.com/rioos/beedi/pkg/client/listers/autoscaling/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	autoscalingv2 "k8s.io/api/autoscaling/v1"
	// "k8s.io/api/core/v1"
	clientv1 "k8s.io/api/core/v1"
	//	extensions "k8s.io/api/extensions/v1beta1"
	"k8s.io/apimachinery/pkg/api/errors"
	//	"k8s.io/apimachinery/pkg/api/resource"
	//	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
)

type HorizontalController struct {
	aranClient clientset.Interface

	scaleNamespacer extensionsclient.ScalesGetter
	hpaNamespacer   autoscalingclient.HorizontalPodAutoscalersGetter

	eventRecorder record.EventRecorder

	upscaleForbiddenWindow   time.Duration
	downscaleForbiddenWindow time.Duration

	// hpaLister is able to list/get HPAs from the shared cache from the informer passed in to
	// NewHorizontalController.
	// hpaLister       autoscalinglisters.HorizontalPodAutoscalerLister
	hpaLister       autoscalinglisters.HorizontalLister
	hpaListerSynced cache.InformerSynced

	// Controllers that need to be synced
	queue workqueue.RateLimitingInterface
}

func NewHorizontalController(
	evtNamespacer v1core.EventsGetter,
	scaleNamespacer extensionsclient.ScalesGetter,
	hpaNamespacer autoscalingclient.HorizontalPodAutoscalersGetter,
	hpaInformer autoscalinginformers.HorizontalPodAutoscalerInformer,
	resyncPeriod time.Duration,
	upscaleForbiddenWindow time.Duration,
	downscaleForbiddenWindow time.Duration,

) *HorizontalController {
	broadcaster := record.NewBroadcaster()
	// TODO: remove the wrapper when every clients have moved to use the clientset.
	broadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: evtNamespacer.Events("")})
	recorder := broadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "horizontal-assembly-autoscaler"})
// resyncPeriod = 5000000000
	hpaController := &HorizontalController{
		eventRecorder:            recorder,
		scaleNamespacer:          scaleNamespacer,
		hpaNamespacer:            hpaNamespacer,
		upscaleForbiddenWindow:   upscaleForbiddenWindow,
		downscaleForbiddenWindow: downscaleForbiddenWindow,
		queue: workqueue.NewNamedRateLimitingQueue(NewDefaultHPARateLimiter(resyncPeriod), "horizontalpodautoscaler"),
	}

	hpaInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc:    hpaController.enqueueHPA,
			UpdateFunc: hpaController.updateHPA,
			DeleteFunc: hpaController.deleteHPA,
		},
		resyncPeriod,
	)
	hpaController.hpaLister = hpaInformer.Lister()
	hpaController.hpaListerSynced = hpaInformer.Informer().HasSynced

	return hpaController
}

func (a *HorizontalController) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer a.queue.ShutDown()

	glog.Infof("Starting HPA controller")
	defer glog.Infof("Shutting down HPA controller")
	if !controller.WaitForCacheSync("HPA", stopCh, a.hpaListerSynced) {
		return
	}

	// start a single worker (we may wish to start more in the future)
	go wait.Until(a.worker, time.Second, stopCh)

	<-stopCh
}

// obj could be an *v1.HorizontalPodAutoscaler, or a DeletionFinalStateUnknown marker item.
func (a *HorizontalController) updateHPA(old, cur interface{}) {
	a.enqueueHPA(cur)
}

// obj could be an *v1.HorizontalPodAutoscaler, or a DeletionFinalStateUnknown marker item.
func (a *HorizontalController) enqueueHPA(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}

	// always add rate-limitted so we don't fetch metrics more that once per resync interval
	a.queue.AddRateLimited(key)
}

func (a *HorizontalController) deleteHPA(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}

	// TODO: could we leak if we fail to get the key?
	a.queue.Forget(key)
}

func (a *HorizontalController) worker() {
	// glog.Infof("$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$")
	for a.processNextWorkItem() {
	}
	glog.Infof("horizontal pod autoscaler controller worker shutting down")
}

func (a *HorizontalController) processNextWorkItem() bool {
	key, quit := a.queue.Get()
	// glog.Infof("$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$2222222")

	if quit {
		return false
	}

	defer a.queue.Done(key)

	err := a.autoscalerKey(key.(string))
	if err == nil {
		// don't "forget" here because we want to only process a given HPA once per resync interval
		return true
	}

	a.queue.AddRateLimited(key)
	utilruntime.HandleError(err)
	return true
}

func (a *HorizontalController) autoscalerKey(key string) error {
	// glog.Infof("$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$okay001%#v",key)
	fmt.Printf("%#v",key)

	// namespace, name, err := cache.SplitMetaNamespaceKey(key)
	// if err != nil {
	// 	return err
	// }
	// glog.Infof("$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$okay001end")


	hpa, err := a.hpaLister.Get(key)
	if errors.IsNotFound(err) {
		glog.Infof("Horizontal Pod Autoscaler has been deleted %v", key)
		return nil
	}
	// glog.Infof("$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$okay003%#v",hpa)

	return a.synAutoscaler(hpa)
}

func (a *HorizontalController) synAutoscaler(hpa *autoscalingv2.HorizontalPodAutoscaler) error {
	glog.Infof("<<<<<$$$$$$$$$$$$$$$$$$$$$$$$$$$$welcome$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$======>")
	//
	// hpav1Raw, err := api.Scheme.DeepCopy(hpav1Shared)
	// if err != nil {
	// 	return fmt.Errorf("failed to deep-copy the HPA: %v", err)
	// }
	// // glog.Infof("$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$okay")
	// // then, convert to autoscaling/v2, which makes our lives easier when calculating metrics
	// hpav1 := hpav1Raw.(*autoscalingv2.HorizontalPodAutoscaler)
	// hpaRaw, err := UnsafeConvertToVersionVia(hpav1, autoscalingv2.SchemeGroupVersion)
	// if err != nil {
	// 	a.eventRecorder.Event(hpav1, v1.EventTypeWarning, "FailedConvertHPA", err.Error())
	// 	return fmt.Errorf("failed to convert the given HPA to %s: %v", autoscalingv2.SchemeGroupVersion.String(), err)
	// }
	// hpa := hpaRaw.(*autoscalingv2.HorizontalPodAutoscaler)
	if hpa.Status.DesiredReplicas == 0 {
		glog.Infof("<<<<<$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$======>%#v",hpa.Status.DesiredReplicas)

		glog.Infof("Replicas is 0 so skip the HPA")
		return nil

	} else if hpa.ScaleType == string(autoscalingv2.ScaleTypeManualHS) {
		glog.Infof("Replicas is in manual mode")
		glog.Infof("<<<<<$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$======>%#v",hpa.ScaleType)

		return nil

	} else if hpa.RepresentationSkew == string(autoscalingv2.RepresentationSkewInactive) {
		glog.Infof("<<<<<$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$======>%#v",hpa.RepresentationSkew)

		glog.Infof("Replicas is inactive")
		return nil
	} else {
		hpa.State = string(autoscalingv2.HAAStateAbleToScale)
		glog.Infof("<<<<<$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$$======>%#v",hpa.State)

	}
	a.hpaNamespacer.HorizontalPodAutoscalers().UpdateStatus(hpa)
	glog.V(2).Infof("Successfully updated status for %s", hpa.Name)
	return nil
}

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

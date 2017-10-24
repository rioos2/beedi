/* Copyright (c) 2017 RioCorp Inc. */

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
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	// "k8s.io/apimachinery/pkg/runtime"
	// "k8s.io/apimachinery/pkg/runtime/schema"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"k8s.io/client-go/util/workqueue"
)

type HorizontalScalerDecideController struct {
	rioClient clientset.Interface
	scaleNamespacer extensionsclient.ScalesGetter
	hsdNamespacer   autoscalingclient.HorizontalPodAutoscalersGetter
	eventRecorder record.EventRecorder
	hsdLister       autoscalinglisters.HorizontalLister
	hsdListerSynced cache.InformerSynced
	queue workqueue.RateLimitingInterface
}

func NewHorizontalScalerDeciderController(
	evtNamespacer v1core.EventsGetter,
	hsdNamespacer autoscalingclient.HorizontalPodAutoscalersGetter,
	hpaInformer autoscalinginformers.HorizontalPodAutoscalerInformer,
	resyncPeriod time.Duration,
) *HorizontalScalerDecideController {
	broadcaster := record.NewBroadcaster()
	broadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: evtNamespacer.Events("")})
	recorder := broadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "horizontalscalerdecider"})
	hsdController := &HorizontalScalerDecideController{
		eventRecorder:            recorder,
		hsdNamespacer:            hsdNamespacer,
		queue: workqueue.NewNamedRateLimitingQueue(NewDefaultHPARateLimiter(resyncPeriod), "horizontalscalerdecider"),
	}

	hpaInformer.Informer().AddEventHandlerWithResyncPeriod(
		cache.ResourceEventHandlerFuncs{
			AddFunc:    hsdController.enqueueHSD,
			UpdateFunc: hsdController.updateHSD,
			DeleteFunc: hsdController.deleteHSD,
		},
		resyncPeriod,
	)
	hsdController.hsdLister = hpaInformer.Lister()
	hsdController.hsdListerSynced = hpaInformer.Informer().HasSynced

	return hsdController
}

func (a *HorizontalScalerDecideController) Run(stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer a.queue.ShutDown()

	glog.Infof("Starting HSD controller")
	defer glog.Infof("Shutting down HSD controller")
	if !controller.WaitForCacheSync("HSD", stopCh, a.hsdListerSynced) {
		return
	}

	// start a single worker (we may wish to start more in the future)
	go wait.Until(a.worker, time.Second, stopCh)

	<-stopCh
}

// obj could be an *v1.HorizontalPodAutoscaler, or a DeletionFinalStateUnknown marker item.
func (a *HorizontalScalerDecideController) updateHSD(old, cur interface{}) {
	a.enqueueHSD(cur)
}

// obj could be an *v1.HorizontalPodAutoscaler, or a DeletionFinalStateUnknown marker item.
func (a *HorizontalScalerDecideController) enqueueHSD(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}

	// always add rate-limitted so we don't fetch metrics more that once per resync interval
	a.queue.AddRateLimited(key)
}

func (a *HorizontalScalerDecideController) deleteHSD(obj interface{}) {
	key, err := controller.KeyFunc(obj)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %+v: %v", obj, err))
		return
	}

	// TODO: could we leak if we fail to get the key?
	a.queue.Forget(key)
}

func (a *HorizontalScalerDecideController) worker() {
	for a.processNextWorkItem() {
	}
	glog.Infof("HSD controller worker shutting down") //todo
}

func (a *HorizontalScalerDecideController) processNextWorkItem() bool {
	key, quit := a.queue.Get()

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

func (a *HorizontalScalerDecideController) autoscalerKey(key string) error {
	fmt.Printf("%#v", key)

	hsd, err := a.hsdLister.Get(key)
	if errors.IsNotFound(err) {
		glog.Infof("Horizontalscaling has been deleted %v", key) //TODO
		return nil
	}
	return a.synAutoscaler(hsd)
}

func (a *HorizontalScalerDecideController) synAutoscaler(hsd *autoscalingv2.HorizontalPodAutoscaler) error {

	if hsd.Status.DesiredReplicas == 0 {
		glog.Infof("Replicas is 0 so skip the HSD")
		return nil

	} else if hsd.ScaleType == string(autoscalingv2.ScaleTypeManualHS) {
		glog.Infof("Replicas is in manual mode")
		return nil

	} else if hsd.RepresentationSkew == string(autoscalingv2.RepresentationSkewInactive) {
		glog.Infof("Replicas is inactive")
		return nil
	} else if hsd.Status.CurrentReplicas > hsd.Spec.MaxReplicas {
		glog.Infof("Current Replicas max limits reached")
		hsd.State = string(autoscalingv2.HAAStateLimitReached)
	} else if hsd.Status.CurrentReplicas < *hsd.Spec.MinReplicas {
		glog.Infof("Current Replicas min limits reached")
		hsd.State = string(autoscalingv2.HAAStateLimitReached)
	} else {
		hsd.State = string(autoscalingv2.HAAStateAbleToScale)
	}
	a.hsdNamespacer.HorizontalPodAutoscalers().UpdateStatus(hsd)
	glog.V(2).Infof("Successfully updated status for %s", hsd.Name)
	return nil
}

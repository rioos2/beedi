/*Copyright (c) 2018 Rio Advancement Inc.*/

package secret

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	secretapi "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	secretinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	secretlisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	controller "gitlab.com/rioos/beedi/pkg/controller"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	"time"
)

const (
	// We must avoid processing build assemblys until the build and assembly stores have synced.
	// If they haven't synced, to avoid a hot loop, we'll wait this long between checks.
	maxRetries = 15
)

// BuildConfigController watches assemblys running builds and manages the build state
type SecretController struct {
	secretLister secretlisters.SecretLister

	queue workqueue.RateLimitingInterface

	storeSyncedMap cache.InformerSyncedMap

	apiclient clientset.Interface

	recorder record.EventRecorder
}

// NewSecretController creates a new SecretController.
func NewSecretController(
	secretInformer secretinformers.SecretInformer,
	aranClient clientset.Interface,
) *SecretController {
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	c := &SecretController{
		apiclient:    aranClient,
		secretLister: secretInformer.Lister(),
		queue:        workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(10*time.Second, 1*time.Minute), "secret"),
		recorder:     eventBroadcaster.NewRecorder(api.Scheme, corev1.EventSource{Component: "secret-controller"}),
	}

	secretInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    c.addSecret,
		UpdateFunc: c.updateSecret,
	})

	c.storeSyncedMap = map[string]cache.InformerSynced{
		"secret": secretInformer.Informer().HasSynced,
	}

	return c
}

// Run begins watching and syncing.
func (c *SecretController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer c.queue.ShutDown()
	// Wait for the build store to sync before starting any work in this controller.
	if !controller.WaitForCacheSyncMap("secret", stopCh, c.storeSyncedMap) {
		utilruntime.HandleError(fmt.Errorf("timed out waiting for caches to sync"))
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(c.worker, time.Second, stopCh)
	}

	<-stopCh
	glog.Infof("Shutting down secret controller")
}

func (sc *SecretController) worker() {
	for {
		if quit := sc.work(); quit {
			return
		}
	}
}

func (sc *SecretController) work() bool {
	key, quit := sc.queue.Get()
	if quit {
		return true
	}
	defer sc.queue.Done(key)

	secret, err := sc.getSecretByKey(key.(string))
	if err != nil {
		utilruntime.HandleError(err)
	}

	if secret == nil {
		return false
	}

	err = sc.HandleSecret(secret)
	sc.handleError(err, key, secret)

	return false
}

func (c *SecretController) HandleSecret(sc *secretapi.Secret) error {
	glog.V(4).Infof("Handling Secret %s/%s", sc.Namespace, sc.Name)

	if sc.Type == "" {
		return nil
	}

	if sc.Type == "blockchain" {
		// call the interface based on  configtxgen or crpytogen
	}

	return nil
}

func (sc *SecretController) addSecret(obj interface{}) {
	secret := obj.(*secretapi.Secret)
	sc.enqueueSecret(secret)
}

func (sc *SecretController) updateSecret(old, cur interface{}) {
	build := cur.(*secretapi.Secret)
	sc.enqueueSecret(build)
}

func (sc *SecretController) enqueueSecret(secret *secretapi.Secret) {
	key, err := controller.AccountKeyFunc(secret)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %#v: %v", secret, err))
		return
	}
	sc.queue.Add(key)
}

func (sc *SecretController) getSecretByKey(key string) (*secretapi.Secret, error) {
	obj, err := sc.secretLister.Secrets("").Get(key)
	if err != nil {
		glog.Infof("Unable to retrieve Secret %q from store: %v", key, err)
		sc.queue.AddRateLimited(key)
		return nil, err
	}

	return obj, nil
}

func (sc *SecretController) handleError(err error, key interface{}, secret *secretapi.Secret) {
	if err == nil {
		sc.queue.Forget(key)
		return
	}

	if sc.queue.NumRequeues(key) < maxRetries {
		glog.V(4).Infof("Retrying secret %s/%s: %v", secret.Namespace, secret.Name, err)
		sc.queue.AddRateLimited(key)
		return
	}

	glog.V(2).Infof("Giving up retrying secret %s/%s: %v", secret.Namespace, secret.Name, err)
	sc.queue.Forget(key)
}

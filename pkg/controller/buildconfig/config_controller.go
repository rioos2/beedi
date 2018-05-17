package buildconfig

import (
	"fmt"
	"strings"
	"time"

	docker "github.com/fsouza/go-dockerclient"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	buildclient "gitlab.com/rioos/beedi/pkg/build/generator"
	buildgenerator "gitlab.com/rioos/beedi/pkg/build/generator"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	buildinformers "gitlab.com/rioos/beedi/pkg/client/informers/build/v1"
	buildlisters "gitlab.com/rioos/beedi/pkg/client/listers/build/v1"
	kcontroller "gitlab.com/rioos/beedi/pkg/controller"
	kerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	// strategy "gitlab.com/rioos/beedi/pkg/build/controller/strategy"
)

// ConfigControllerFatalError represents a fatal error while generating a build.
// An operation that fails because of a fatal error should not be retried.
type ConfigControllerFatalError struct {
	// Reason the fatal error occurred
	Reason string
}

// Error returns the error string for this fatal error
func (e *ConfigControllerFatalError) Error() string {
	return fmt.Sprintf("fatal error processing BuildConfig: %s", e.Reason)
}

// IsFatal returns true if err is a fatal error
func IsFatal(err error) bool {
	_, isFatal := err.(*ConfigControllerFatalError)
	return isFatal
}

const (
	// We must avoid processing build pods until the build and pod stores have synced.
	// If they haven't synced, to avoid a hot loop, we'll wait this long between checks.
	storeSyncedPollPeriod = 100 * time.Millisecond
	maxRetries            = 15
	maxNotFoundRetries    = 5
)

// BuildConfigController watches pods running builds and manages the build state
type BuildConfigController struct {
	buildConfigLister buildlisters.BuildConfigLister

	queue workqueue.RateLimitingInterface

	storeSyncedMap cache.InformerSyncedMap

	BuildConfigInstantiator buildclient.BuildConfigInstantiator

	apiclient clientset.Interface

	recorder record.EventRecorder
}

// NewBuildConfigController creates a new BuildConfigController.
func NewBuildConfigController(
	buildConfigInformer buildinformers.BuildConfigInformer,
	aranClient clientset.Interface,
	buildConfigInstantiator buildclient.BuildConfigInstantiator,
) *BuildConfigController {
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	c := &BuildConfigController{
		apiclient:               aranClient,
		buildConfigLister:       buildConfigInformer.Lister(),
		BuildConfigInstantiator: buildConfigInstantiator,
		queue:    workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(10*time.Second, 1*time.Minute), "buildconfig"),
		recorder: eventBroadcaster.NewRecorder(api.Scheme, corev1.EventSource{Component: "build-config-controller"}),
	}

	buildConfigInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc:    c.addBuildConfig,
		UpdateFunc: c.updateBuildConfig,
	})

	c.storeSyncedMap = map[string]cache.InformerSynced{
		"build-config": buildConfigInformer.Informer().HasSynced,
	}

	return c
}

// Run begins watching and syncing.
func (c *BuildConfigController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer c.queue.ShutDown()
	// Wait for the build store to sync before starting any work in this controller.
	if !kcontroller.WaitForCacheSyncMap("buildconfig", stopCh, c.storeSyncedMap) {
		utilruntime.HandleError(fmt.Errorf("timed out waiting for caches to sync"))
		return
	}

	for i := 0; i < workers; i++ {
		go wait.Until(c.worker, time.Second, stopCh)
	}

	<-stopCh
	glog.Infof("Shutting down build pod controller")
}

func (bc *BuildConfigController) worker() {
	for {
		if quit := bc.work(); quit {
			return
		}
	}
}

func (bc *BuildConfigController) work() bool {
	key, quit := bc.queue.Get()
	if quit {
		return true
	}
	defer bc.queue.Done(key)

	bconfig, err := bc.getBuildConfigByKey(key.(string))
	if err != nil {
		utilruntime.HandleError(err)
	}

	if bconfig == nil {
		return false
	}

	err = bc.HandleBuildConfig(bconfig)
	bc.handleError(err, key, bconfig)

	return false
}

func (bc *BuildConfigController) addBuildConfig(obj interface{}) {
	build := obj.(*buildapi.BuildConfig)
	bc.enqueueBuildConfig(build)
}

func (bc *BuildConfigController) updateBuildConfig(old, cur interface{}) {
	build := cur.(*buildapi.BuildConfig)
	bc.enqueueBuildConfig(build)
}

func (c *BuildConfigController) enqueueBuildConfig(config *buildapi.BuildConfig) {
	key, err := kcontroller.AccountKeyFunc(config)
	if err != nil {
		utilruntime.HandleError(fmt.Errorf("couldn't get key for object %#v: %v", config, err))
		return
	}
	c.queue.Add(key)
}

func (bc *BuildConfigController) getBuildConfigByKey(key string) (*buildapi.BuildConfig, error) {
	obj, err := bc.buildConfigLister.Get(key)
	if err != nil {
		glog.Infof("Unable to retrieve buildConfig %q from store: %v", key, err)
		bc.queue.AddRateLimited(key)
		return nil, err
	}
	// if !exists {
	// 	glog.Infof("BuildConfig %q has been deleted", key)
	// 	return nil, nil
	// }

	return obj, nil
}

func (c *BuildConfigController) HandleBuildConfig(bc *buildapi.BuildConfig) error {
	glog.V(4).Infof("Handling BuildConfig %s/%s", bc.Namespace, bc.Name)
	// TODO: handle by status
	// hasChangeTrigger := buildapi.HasTriggerType(buildapi.ConfigChangeBuildTriggerType, bc)
	// if !hasChangeTrigger {
	// 	return nil
	// }

	if bc.Spec.LastVersion > 0 {
		return nil
	}

	glog.V(4).Infof("Running build for BuildConfig %s/%s", bc.Namespace, bc.Name)

	buildTriggerCauses := []buildapi.BuildTriggerCause{}
	// instantiate new build
	lastVersion := int64(0)
	request := &buildapi.BuildRequest{
		TriggeredBy: append(buildTriggerCauses,
			buildapi.BuildTriggerCause{
				Message: buildapi.BuildTriggerCauseConfigMsg,
			}),
		ObjectMeta: metav1.ObjectMeta{
			UID:             bc.Id,
			Name:            bc.Name,
			Namespace:       bc.Namespace,
			OwnerReferences: bc.GetOwnerReferences(),
		},
		LastVersion: &lastVersion,
	}
	if _, err := c.BuildConfigInstantiator.Instantiate(request); err != nil {
		var instantiateErr error
		if kerrors.IsConflict(err) {
			instantiateErr = fmt.Errorf("unable to instantiate Build for BuildConfig %s/%s due to a conflicting update: %v", bc.Namespace, bc.Name, err)
			utilruntime.HandleError(instantiateErr)
		} else if buildgenerator.IsFatal(err) || kerrors.IsNotFound(err) || kerrors.IsBadRequest(err) || kerrors.IsForbidden(err) {
			instantiateErr = fmt.Errorf("gave up on Build for BuildConfig %s/%s due to fatal error: %v", bc.Namespace, bc.Name, err)
			utilruntime.HandleError(instantiateErr)
			c.recorder.Event(bc, nil, corev1.EventTypeWarning, "BuildConfigInstantiateFailed", instantiateErr.Error())
			return &ConfigControllerFatalError{err.Error()}
		} else {
			instantiateErr = fmt.Errorf("error instantiating Build from BuildConfig %s/%s: %v", bc.Namespace, bc.Name, err)
			c.recorder.Event(bc, nil, corev1.EventTypeWarning, "BuildConfigInstantiateFailed", instantiateErr.Error())
			utilruntime.HandleError(instantiateErr)
		}
		return instantiateErr
	}

	// If yes create new refereces other wise update old referece with new tags.
	imgRef, err := c.apiclient.BuildV1().ImageReferences("").GetByConfig(bc.Id, metav1.GetOptions{})
	if err != nil && !(strings.Contains(err.Error(), "not found")) {
		return err
	}
	if imgRef == nil {
		glog.V(4).Infof("ImageReference already created for this build config %s", bc.Name)
		return nil
	}

	if err := c.CreateImageReference(bc); err != nil {
		glog.V(4).Infof("Failed to create ImageReference for build %s %v", bc.Name, err)
		return err
	}

	return nil
}

func (bc *BuildConfigController) CreateImageReference(bconfig *buildapi.BuildConfig) error {
	repo, _ := docker.ParseRepositoryTag(bconfig.Spec.Output.To.Name)
	imgref := &buildapi.ImageReference{
		ObjectMeta: apihelpers.FormObjectMeta(bconfig, bconfig.Id, bconfig.Name),
		Spec: buildapi.ImageReferenceSpec{
			// LookupPolicy bool
			MapMarks: map[string]string{},
		},
		Status: buildapi.ImageReferenceStatus{
			DockerImageRepository:       repo,
			PublicDockerImageRepository: "",
			Tags: map[string]buildapi.TagEventList{},
		},
	}
	imgref.TypeMeta = apihelpers.TypeMeta(imgref)

	_, err := bc.apiclient.BuildV1().ImageReferences("").Create(imgref)
	return err
}

func (bc *BuildConfigController) handleError(err error, key interface{}, bconfig *buildapi.BuildConfig) {
	if err == nil {
		bc.queue.Forget(key)
		return
	}

	// if strategy.IsFatal(err) {
	// 	glog.V(2).Infof("Will not retry fatal error for buildconfig %s/%s: %v", bconfig.Namespace, bconfig.Name, err)
	// 	bc.queue.Forget(key)
	// 	return
	// }

	if bc.queue.NumRequeues(key) < maxRetries {
		glog.V(4).Infof("Retrying buildconfig %s/%s: %v", bconfig.Namespace, bconfig.Name, err)
		bc.queue.AddRateLimited(key)
		return
	}

	glog.V(2).Infof("Giving up retrying buildconfig %s/%s: %v", bconfig.Namespace, bconfig.Name, err)
	bc.queue.Forget(key)
}

// Copyright (c) 2018 Rio Advancement Inc.

package build

import (
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/build/meta"
	"gitlab.com/rioos/beedi/rio.io/repository"

	"gitlab.com/rioos/beedi/pkg/api/legacyscheme"
	v1lister "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	utilerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"

	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	buildlister "gitlab.com/rioos/beedi/pkg/client/listers/build/v1"
	imagelister "gitlab.com/rioos/beedi/pkg/client/listers/build/v1"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/build/common"
	"gitlab.com/rioos/beedi/pkg/build/policy"
	buildutil "gitlab.com/rioos/beedi/pkg/build/util"

	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	imageapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	kapi "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	kclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	rioclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	buildinformers "gitlab.com/rioos/beedi/pkg/client/informers/build/v1"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

const (
	// Interval of synchronizing service status from apiserver
	buildSyncPeriod = 10 * time.Second
	// Interval of synchronizing node status from apiserver
	serviceSyncPeriod = 100 * time.Second

	maxRetries = 15

	// maxExcerptLength is the maximum length of the LogSnippet on a build.
	maxExcerptLength = 5
)

var emptyTime metav1.Time

// resourceTriggerQueue tracks a set of resource keys to trigger when another object changes.
type resourceTriggerQueue struct {
	lock  sync.Mutex
	queue map[string][]string
}

// newResourceTriggerQueue creates a resourceTriggerQueue.
func newResourceTriggerQueue() *resourceTriggerQueue {
	return &resourceTriggerQueue{
		queue: make(map[string][]string),
	}
}

// Add ensures resource will be returned the next time any of on are invoked
// on Pop().
func (q *resourceTriggerQueue) Add(resource string, on []string) {
	q.lock.Lock()
	defer q.lock.Unlock()
	for _, key := range on {
		q.queue[key] = append(q.queue[key], resource)
	}
}

func (q *resourceTriggerQueue) Remove(resource string, on []string) {
	q.lock.Lock()
	defer q.lock.Unlock()
	for _, key := range on {
		resources := q.queue[key]
		newResources := make([]string, 0, len(resources))
		for _, existing := range resources {
			if existing == resource {
				continue
			}
			newResources = append(newResources, existing)
		}
		q.queue[key] = newResources
	}
}

func (q *resourceTriggerQueue) Pop(key string) []string {
	q.lock.Lock()
	defer q.lock.Unlock()
	resources := q.queue[key]
	delete(q.queue, key)
	return resources
}

// BuildController watches builds and synchronizes them with their
// corresponding build assemblys. It is also responsible for resolving image
// stream references in the Build to docker images prior to invoking the assembly.
// The build controller late binds image stream references so that users can
// create a build config before they create the image stream (or before
// an image is pushed to a tag) which allows actions to converge. It also
// allows multiple Build objects to directly reference images created by another
// Build, acting as a simple dependency graph for a logical multi-image build
// that reuses many individual Builds.
//
// Like other controllers that do "on behalf of" image resolution, the controller
// resolves the reference which allows users to see what image ID corresponds to a tag
// simply by requesting resolution. This is consistent with other image policy in the
// system (image tag references in deployments, triggers, and image policy). The only
// leaked image information is the ID which is considered acceptable. Secrets are also
// resolved, allowing a user in the same account to in theory infer the presence of
// a secret or make it usable by a build - but this is identical to our existing model
// where a service account determines access to secrets used in assemblys.
type BuildController struct {
	buildLister       buildlister.BuildLister
	buildConfigLister buildlister.BuildConfigLister
	aranClient        kclientset.Interface

	buildQueue       workqueue.RateLimitingInterface
	buildConfigQueue workqueue.RateLimitingInterface

	buildStore    buildlister.BuildLister
	secretStore   v1lister.SecretLister
	assemblyStore v1lister.AssemblyLister

	assemblyInformer cache.SharedIndexInformer
	buildInformer    cache.SharedIndexInformer

	storeSyncedMap cache.InformerSyncedMap
	recorder       record.EventRecorder

	runPolicies []policy.RunPolicy

	imageStreamStoreSynced func() bool
	imageStreamQueue       *resourceTriggerQueue
	imageStreamStore       imagelister.ImageReferenceLister
}

// BuildControllerParams is the set of parameters needed to
// create a new BuildController
type BuildControllerParams struct {
	BuildInformer       buildinformers.BuildInformer
	BuildConfigInformer buildinformers.BuildConfigInformer

	AssemblyInformer coreinformers.AssemblyInformer
	SecretInformer   coreinformers.SecretInformer
	AranClient       rioclientset.Interface
	buildinformers.ImageReferenceInformer
}

// NewBuildController creates a new BuildController.
func NewBuildController(params *BuildControllerParams) *BuildController {
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(params.AranClient.Core().RESTClient()).Events("")})

	buildLister := params.BuildInformer.Lister()
	buildConfigLister := params.BuildConfigInformer.Lister()
	c := &BuildController{
		buildLister:       buildLister,
		buildConfigLister: buildConfigLister,
		secretStore:       params.SecretInformer.Lister(),
		aranClient:        params.AranClient,
		assemblyInformer:  params.AssemblyInformer.Informer(),
		assemblyStore:     params.AssemblyInformer.Lister(),
		buildInformer:     params.BuildInformer.Informer(),
		buildStore:        params.BuildInformer.Lister(),

		buildQueue:       workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(10*time.Second, 20*time.Minute), "build"),
		imageStreamQueue: newResourceTriggerQueue(),
		buildConfigQueue: workqueue.NewNamedRateLimitingQueue(workqueue.NewItemExponentialFailureRateLimiter(10*time.Second, 20*time.Minute), "buildconfig"),

		recorder:    eventBroadcaster.NewRecorder(legacyscheme.Scheme, corev1.EventSource{Component: "build-controller"}),
		runPolicies: policy.GetAllRunPolicies(buildLister, params.AranClient),
	}

	c.assemblyInformer.AddEventHandlerWithResyncPeriod(cache.ResourceEventHandlerFuncs{
		UpdateFunc: c.assemblyUpdated,
		DeleteFunc: c.assemblyDeleted,
	}, buildSyncPeriod)
	c.buildInformer.AddEventHandlerWithResyncPeriod(cache.ResourceEventHandlerFuncs{
		AddFunc:    c.buildAdded,
		UpdateFunc: c.buildUpdated,
		DeleteFunc: c.buildDeleted,
	}, buildSyncPeriod)

	params.ImageReferenceInformer.Informer().AddEventHandlerWithResyncPeriod(cache.ResourceEventHandlerFuncs{
		AddFunc:    c.imageStreamAdded,
		UpdateFunc: c.imageStreamUpdated,
	}, buildSyncPeriod)

	c.storeSyncedMap = map[string]cache.InformerSynced{
		"build":    c.buildInformer.HasSynced,
		"assembly": c.assemblyInformer.HasSynced,
		"secret":   params.SecretInformer.Informer().HasSynced,
	}

	c.imageStreamStoreSynced = params.ImageReferenceInformer.Informer().HasSynced

	return c
}

// Run begins watching and syncing.
func (bc *BuildController) Run(workers int, stopCh <-chan struct{}) {
	defer utilruntime.HandleCrash()
	defer bc.buildQueue.ShutDown()
	defer bc.buildConfigQueue.ShutDown()

	// Wait for the controller stores to sync before starting any work in this controller.
	if !controller.WaitForCacheSyncMap("build", stopCh, bc.storeSyncedMap) {
		utilruntime.HandleError(fmt.Errorf("timed out waiting for caches to sync"))
		return
	}

	glog.Infof("Starting build controller")

	for i := 0; i < workers; i++ {
		go wait.Until(bc.buildWorker, time.Second, stopCh)
	}

	for i := 0; i < workers; i++ {
		go wait.Until(bc.buildConfigWorker, time.Second, stopCh)
	}

	<-stopCh
	glog.Infof("Shutting down build controller")
}

func (bc *BuildController) buildWorker() {
	for {
		if quit := bc.buildWork(); quit {
			return
		}
	}
}

// buildWork gets the next build from the buildQueue and invokes handleBuild on it
func (bc *BuildController) buildWork() bool {
	key, quit := bc.buildQueue.Get()
	if quit {
		return true
	}

	defer bc.buildQueue.Done(key)

	build, err := bc.getBuildByKey(key.(string))
	if err != nil {
		bc.handleBuildError(err, key)
		return false
	}
	if build == nil {
		return false
	}
	err = bc.handleBuild(build)
	bc.handleBuildError(err, key)
	return false
}

func (bc *BuildController) buildConfigWorker() {
	for {
		if quit := bc.buildConfigWork(); quit {
			return
		}
	}
}

// buildConfigWork gets the next build config from the buildConfigQueue and invokes handleBuildConfig on it
func (bc *BuildController) buildConfigWork() bool {
	key, quit := bc.buildConfigQueue.Get()
	if quit {
		return true
	}
	defer bc.buildConfigQueue.Done(key)

	account, name, err := parseBuildConfigKey(key.(string))
	if err != nil {
		utilruntime.HandleError(err)
		return false
	}

	err = bc.handleBuildConfig(account, name)
	bc.handleBuildConfigError(err, key)
	return false
}

func parseBuildConfigKey(key string) (string, string, error) {
	parts := strings.SplitN(key, "/", 2)
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid build config key: %s", key)
	}
	return parts[0], parts[1], nil
}

// handleBuild retrieves the build's corresponding assembly and calls the appropriate
// handle function based on the build's current state. Each handler returns a buildUpdate
// object that includes any updates that need to be made on the build.
func (bc *BuildController) handleBuild(build *buildapi.Build) error {

	// if shouldIgnore(build) {
	// 	return nil
	// }

	glog.V(4).Infof("Handling build %s", buildDesc(build))
	// buildapi.GetBuildAssemblyName(build)
	assemblylist, assemblyErr := bc.getBuildAssemblys(build)
	// Technically the only error that is returned from retrieving the assembly is the
	// NotFound error so this check should not be needed, but leaving here in case
	// that changes in the future.
	if assemblyErr != nil && !errors.IsNotFound(assemblyErr) {
		return assemblyErr
	}
	assembly := &assemblylist.Items[0]
	var update *buildUpdate
	var err, updateErr error

	switch {
	case shouldCancel(build):
		update, err = bc.cancelBuild(build)
	case build.Status.Phase == buildapi.BuildPhaseNew:
		update, err = bc.handleNewBuild(build, assembly)
	case build.Status.Phase == buildapi.BuildPhasePending,
		build.Status.Phase == buildapi.BuildPhaseRunning:
		update, err = bc.handleActiveBuild(build, assembly)
	case buildutil.IsBuildComplete(build):
		update, err = bc.handleCompletedBuild(build, assembly)
	}
	if update != nil && !update.isEmpty() {
		updateErr = bc.updateBuild(build, update, assembly)
	}
	if err != nil {
		return err
	}
	if updateErr != nil {
		return updateErr
	}
	return nil
}

func (bc *BuildController) ParentId(build *buildapi.Build) string {
	for _, owner := range build.ObjectMeta.GetOwnerReferences() {
		if owner.Kind == "AssemblyFactory" {
			return owner.UID
		}
	}
	return ""
}

// shouldIgnore returns true if a build should be ignored by the controller.
// These include pipeline builds as well as builds that are in a terminal state.
// However if the build is either complete or failed and its completion timestamp
// has not been set, then it returns false so that the build's completion timestamp
// gets updated.
func shouldIgnore(build *buildapi.Build) bool {
	// If pipeline build, do nothing.
	// These builds are processed/updated/etc by the jenkins sync plugin
	if build.Spec.Strategy.JenkinsPipelineStrategy != nil {
		glog.V(4).Infof("Ignoring build %s with jenkins pipeline strategy", buildDesc(build))
		return true
	}

	// If a build is in a terminal state, ignore it; unless it is in a succeeded or failed
	// state and its completion time or logsnippet is not set, then we should at least attempt to set its
	// completion time and logsnippet if possible because the build assembly may have put the build in
	// this state and it would have not set the completion timestamp or logsnippet data.
	if buildutil.IsBuildComplete(build) {
		switch build.Status.Phase {
		case buildapi.BuildPhaseComplete:
			if build.Status.CompletionTimestamp == emptyTime {
				return false
			}
		case buildapi.BuildPhaseFailed:
			// TODO: open LogSnippet
			if build.Status.CompletionTimestamp == emptyTime || len(build.Status.LogSnippet) == 0 {
				return false
			}
		}
		glog.V(4).Infof("Ignoring build %s in completed state", buildDesc(build))
		return true
	}

	return false
}

// shouldCancel returns true if a build is active and its cancellation flag is set
func shouldCancel(build *buildapi.Build) bool {
	return !buildutil.IsBuildComplete(build) && build.Status.Cancelled
}

// cancelBuild deletes a build assembly and returns an update to mark the build as cancelled
func (bc *BuildController) cancelBuild(build *buildapi.Build) (*buildUpdate, error) {
	glog.V(4).Infof("Cancelling build %s", buildDesc(build))

	// assemblyName := buildapi.GetBuildAssemblyName(build)
	// err := bc.aranClient.CoreV1().Assemblys().Delete(assemblyName, &metav1.DeleteOptions{})
	// if err != nil && !errors.IsNotFound(err) {
	// 	return nil, fmt.Errorf("could not delete build assembly %s/%s to cancel build %s: %v", build.Account, assemblyName, buildDesc(build), err)
	// }

	return transitionToPhase(buildapi.BuildPhaseCancelled, buildapi.StatusReasonCancelledBuild, buildapi.StatusMessageCancelledBuild), nil
}

// handleNewBuild will check whether policy allows running the new build and if so, creates a assembly
// for the build and returns an update to move it to the Pending phase
func (bc *BuildController) handleNewBuild(build *buildapi.Build, assembly *corev1.Assembly) (*buildUpdate, error) {
	// If a assembly was found, and it was created after the build was created, it
	// means that the build is active and its status should be updated
	if assembly != nil {
		//TODO: Use a better way to determine whether the assembly corresponds to the build (maybe using the owner field)
		if !assembly.CreationTimestamp.Before(build.CreationTimestamp) {
			return bc.handleActiveBuild(build, assembly)
		}
		// If a assembly was created before the current build, move the build to error
		return transitionToPhase(buildapi.BuildPhaseError, buildapi.StatusReasonBuildAssemblyExists, buildapi.StatusMessageBuildAssemblyExists), nil
	}

	runPolicy := policy.ForBuild(build, bc.runPolicies)
	if runPolicy == nil {
		return nil, fmt.Errorf("unable to determine build policy for %s", buildDesc(build))
	}

	// The runPolicy decides whether to execute this build or not.
	if run, err := runPolicy.IsRunnable(build); err != nil || !run {
		return nil, err
	}

	bu := &buildUpdate{}
	return bu, nil
}

// resourceName creates a string that can be used to uniquely key the provided resource.
func resourceName(account, name string) string {
	return account + "/" + name
}

var (
	// errInvalidImageReferences is a marker error for when a build contains invalid object
	// reference names.
	errInvalidImageReferences = fmt.Errorf("one or more image references were invalid")
	// errNoIntegratedRegistry is a marker error for when the output image points to a registry
	// that cannot be resolved.
	errNoIntegratedRegistry = fmt.Errorf("the integrated registry is not configured")
)

// unresolvedImageReferenceReferences finds all image stream references in the provided
// mutator that need to be resolved prior to the resource being accepted and returns
// them as an array of "account/name" strings. If any references are invalid, an error
// is returned.
func unresolvedImageReferenceReferences(m meta.ImageReferenceMutator, defaultAccount string) ([]string, error) {
	var streams []string
	fn := func(ref *kapi.ObjectReference) error {
		switch ref.Kind {
		case "ImageMark":
			account := ref.Namespace
			if len(account) == 0 {
				account = defaultAccount
			}
			name, _, ok := imageapi.SplitImageMark(ref.Name)
			if !ok {
				return errInvalidImageReferences
			}
			streams = append(streams, resourceName(account, name))
		}
		return nil
	}
	errs := m.Mutate(fn)
	if len(errs) > 0 {
		return nil, errInvalidImageReferences
	}
	return streams, nil
}

// resolveImageReferenceLocation transforms the provided reference into a string pointing to the integrated registry,
// or returns an error.
func resolveImageReferenceLocation(ref *kapi.ObjectReference, lister imagelister.ImageReferenceLister, defaultAccount string) (string, error) {
	account := ref.Namespace
	if len(account) == 0 {
		account = defaultAccount
	}

	var (
		name string
		tag  string
	)
	switch ref.Kind {
	case "ImageReferenceImage":
		var ok bool
		name, _, ok = imageapi.SplitImageReferenceImage(ref.Name)
		if !ok {
			return "", errInvalidImageReferences
		}
		// for backwards compatibility, image stream images will be resolved to the :latest tag
		tag = imageapi.DefaultImageTag
	case "ImageMark":
		var ok bool
		name, tag, ok = imageapi.SplitImageMark(ref.Name)
		if !ok {
			return "", errInvalidImageReferences
		}
	case "ImageReference":
		name = ref.Name
	}

	stream, err := lister.ImageReferences(account).Get(name)
	if err != nil {
		if errors.IsNotFound(err) {
			return "", err
		}
		return "", fmt.Errorf("the referenced output image stream %s/%s could not be found: %v", account, name, err)
	}

	// TODO: this check will not work if the admin installs the registry without restarting the controller, because
	// only a relist from the API server will correct the empty value here (no watch events are sent)
	if len(stream.Status.DockerImageRepository) == 0 {
		return "", errNoIntegratedRegistry
	}

	repo, err := imageapi.ParseDockerImageReference(stream.Status.DockerImageRepository)
	if err != nil {
		return "", fmt.Errorf("the referenced output image stream does not represent a valid reference name: %v", err)
	}
	repo.ID = ""
	repo.Tag = tag
	return repo.Exact(), nil
}

func resolveImageReferenceImage(ref *kapi.ObjectReference, lister imagelister.ImageReferenceLister, defaultAccount string) (*kapi.ObjectReference, error) {
	account := ref.Namespace
	if len(account) == 0 {
		account = defaultAccount
	}
	name, imageID, ok := imageapi.SplitImageReferenceImage(ref.Name)
	if !ok {
		return nil, errInvalidImageReferences
	}
	stream, err := lister.ImageReferences(account).Get(name)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil, err
		}
		return nil, fmt.Errorf("the referenced image stream %s/%s could not be found: %v", account, name, err)
	}
	event, err := imageapi.ResolveImageID(stream, imageID)
	if err != nil {
		return nil, err
	}
	if len(event.DockerImageReference) == 0 {
		return nil, fmt.Errorf("the referenced image stream image %s/%s does not have a pull spec", account, ref.Name)
	}
	return &kapi.ObjectReference{Kind: "DockerImage", Name: event.DockerImageReference}, nil
}

func resolveImageMark(ref *kapi.ObjectReference, lister imagelister.ImageReferenceLister, defaultAccount string) (*kapi.ObjectReference, error) {
	account := ref.Namespace
	if len(account) == 0 {
		account = defaultAccount
	}
	name, tag, ok := imageapi.SplitImageMark(ref.Name)
	if !ok {
		return nil, errInvalidImageReferences
	}
	stream, err := lister.ImageReferences(account).Get(name)
	if err != nil {
		if errors.IsNotFound(err) {
			return nil, err
		}
		return nil, fmt.Errorf("the referenced image stream %s/%s could not be found: %v", account, name, err)
	}
	if newRef, ok := imageapi.ResolveLatestTaggedImage(stream, tag); ok {
		return &kapi.ObjectReference{Kind: "DockerImage", Name: newRef}, nil
	}
	return nil, fmt.Errorf("the referenced image stream tag %s/%s does not exist", account, ref.Name)
}

// resolveOutputDockerImageReference updates the output spec to a docker image reference.
func (bc *BuildController) resolveOutputDockerImageReference(build *buildapi.Build) error {
	ref := build.Spec.Output.To
	if ref == nil || ref.Name == "" {
		return nil
	}

	switch ref.Kind {
	case "ImageReference", "ImageMark":
		newRef, err := resolveImageReferenceLocation(ref, bc.imageStreamStore, build.Account)
		if err != nil {
			return err
		}
		*ref = kapi.ObjectReference{Kind: "DockerImage", Name: newRef}
		return nil
	default:
		return nil
	}
}

// resolveImageReferences resolves references to Docker images computed from the build.Spec. It will update
// the output spec as well if it has not already been updated.
func (bc *BuildController) resolveImageReferences(build *buildapi.Build, update *buildUpdate) error {
	m := meta.NewBuildMutator(build)

	// get a list of all unresolved references to add to the cache
	streams, err := unresolvedImageReferenceReferences(m, build.Account)
	if err != nil {
		return err
	}
	if len(streams) == 0 {
		glog.V(5).Infof("Build %s contains no unresolved image references", build.Name)
		return nil
	}

	// build references are level driven, so we queue here to ensure we get notified if
	// we are racing against updates in the image stream store
	buildKey := resourceName(build.Account, build.Name)
	bc.imageStreamQueue.Add(buildKey, streams)

	// resolve the output image reference
	if err := bc.resolveOutputDockerImageReference(build); err != nil {
		// If we cannot resolve the output reference, the output image stream
		// may not yet exist. The build should remain in the new state and show the
		// reason that it is still in the new state.
		update.setReason(buildapi.StatusReasonInvalidOutputReference)
		update.setMessage(buildapi.StatusMessageInvalidOutputRef)
		if err == errNoIntegratedRegistry {
			e := fmt.Errorf("an image stream cannot be used as build output because the integrated Docker registry is not configured")
			bc.recorder.Eventf(build, nil, kapi.EventTypeWarning, "InvalidOutput", "Error starting build: %v", e)
		}
		return err
	}
	// resolve the remaining references
	errs := m.Mutate(func(ref *kapi.ObjectReference) error {
		switch ref.Kind {
		case "ImageReferenceImage":
			newRef, err := resolveImageReferenceImage(ref, bc.imageStreamStore, build.Account)
			if err != nil {
				return err
			}
			*ref = *newRef
		case "ImageMark":
			newRef, err := resolveImageMark(ref, bc.imageStreamStore, build.Account)
			if err != nil {
				return err
			}
			*ref = *newRef
		}
		return nil
	})

	if len(errs) > 0 {
		update.setReason(buildapi.StatusReasonInvalidImageReference)
		update.setMessage(buildapi.StatusMessageInvalidImageRef)
		return errs.ToAggregate()
	}
	// we have resolved all images, and will not need any further notifications
	// bc.imageStreamQueue.Remove(buildKey, streams)
	return nil
}

// handleActiveBuild handles a build in either pending or running state
func (bc *BuildController) handleActiveBuild(build *buildapi.Build, assembly *corev1.Assembly) (*buildUpdate, error) {
	if assembly == nil {
		assembly = bc.findMissingAssembly(build)
		if assembly == nil {
			glog.V(4).Infof("Failed to find the build assembly for build %s. Moving it to Error state", buildDesc(build))
			return transitionToPhase(buildapi.BuildPhaseError, buildapi.StatusReasonBuildAssemblyDeleted, buildapi.StatusMessageBuildAssemblyDeleted), nil
		}
	}

	assemblyPhase := assembly.Status.Phase
	var update *buildUpdate
	// Assemblys don't report running until initcontainers are done, but from a build's perspective
	// the assembly is running as soon as the first init container has run.
	if build.Status.Phase == buildapi.BuildPhasePending || build.Status.Phase == buildapi.BuildPhaseNew {
		// TODO: based periodic container state
		// for _, initContainer := range assembly.Status.InitContainerStatuses {
		// 	if initContainer.Name == strategy.GitCloneContainer && initContainer.State.Running != nil {
		// 		assemblyPhase = corev1.AssemblyRunning
		// 	}
		// }
	}
	switch assemblyPhase {
	case corev1.AssemblyPending:
		if build.Status.Phase != buildapi.BuildPhasePending {
			update = transitionToPhase(buildapi.BuildPhasePending, "", "")
		}
		if secret := build.Spec.Output.PushSecret; secret != nil && build.Status.Reason != buildapi.StatusReasonMissingPushSecret {
			if _, err := bc.secretStore.Secrets(build.Account).Get(*secret); err != nil && errors.IsNotFound(err) {
				glog.V(4).Infof("Setting reason for pending build to %q due to missing secret for %s", build.Status.Reason, buildDesc(build))
				update = transitionToPhase(buildapi.BuildPhasePending, buildapi.StatusReasonMissingPushSecret, buildapi.StatusMessageMissingPushSecret)
			}
		}
	case corev1.AssemblyRunning:
		if build.Status.Phase != buildapi.BuildPhaseRunning {
			update = transitionToPhase(buildapi.BuildPhaseRunning, "", "")
			// if assembly.Status.StartTime != nil {
			// 	update.setStartTime(*assembly.Status.StartTime)
			// }
		}
	case corev1.AssemblyDestroyed:
		if build.Status.Phase != buildapi.BuildPhaseComplete {
			update = transitionToPhase(buildapi.BuildPhaseComplete, "", "")
		}
		// TODO: manage assembly status for termination for failure or user request
		if assembly.Status == nil {
			// no containers in the assembly means something went terribly wrong, so the build
			// should be set to an error state
			glog.V(2).Infof("Setting build %s to error state because its assembly has no containers", buildDesc(build))
			update = transitionToPhase(buildapi.BuildPhaseError, "StatusReasonNoBuildContainerStatus", "StatusMessageNoBuildContainerStatus")
		} else {
			if assembly.Status.Phase == corev1.AssemblyDestroyed && assembly.Status.Reason != "" {
				glog.V(2).Infof("Setting build %s to error state because a container in its assembly has non-zero exit code", buildDesc(build))
				update = transitionToPhase(buildapi.BuildPhaseError, "StatusReasonFailedContainer", "StatusMessageFailedContainer")
				break
			}
		}
	case corev1.AssemblyFailed:
		if build.Status.Phase != buildapi.BuildPhaseFailed {
			// If a DeletionTimestamp has been set, it means that the assembly will
			// soon be deleted. The build should be transitioned to the Error phase.
			if assembly.DeletionTimestamp != nil {
				update = transitionToPhase(buildapi.BuildPhaseError, buildapi.StatusReasonBuildAssemblyDeleted, buildapi.StatusMessageBuildAssemblyDeleted)
			} else {
				update = transitionToPhase(buildapi.BuildPhaseFailed, buildapi.StatusReasonGenericBuildFailed, buildapi.StatusMessageGenericBuildFailed)
			}
		}
	}
	return update, nil
}

// handleCompletedBuild will only be called on builds that are already in a terminal phase.  It is used to setup the
// completion timestamp and failure logsnippet as needed.
func (bc *BuildController) handleCompletedBuild(build *buildapi.Build, assembly *corev1.Assembly) (*buildUpdate, error) {
	update := &buildUpdate{}
	setBuildCompletionData(build, assembly, update)
	bcId := build.OwnerID("BuildConfig")

	//TODO: check the process of WebHookTrigger
	// bcg, err := bc.GetBuildConfig(bcId)
	// if err != nil {
	// 	glog.V(4).Infof("Failed to get buildconfig %s : %v", build.Name, err)
	// 	return nil, err
	// }
	// if bcg.IsEnabledWebHook() {
	// 	if err := bc.TriggerHook(build, bcg); err != nil {
	// 		glog.V(4).Infof("Failed to create webhook %v", err)
	// 		return nil, err
	// 	}
	// }

	mapMarks := map[string]string{}
	marksList, err := bc.aranClient.BuildV1().ImageMarks("").List(build.Id, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	marksRef, err := bc.aranClient.BuildV1().ImageReferences("").GetByConfig(bcId, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	for _, item := range marksList.Items {
		mapMarks[item.Tag.Name] = item.Id
	}
	err = bc.UpdateImageReference(marksRef, mapMarks)
	if err != nil {
		return nil, err
	}
	assemblyList, err := bc.getBuildAssemblys(build)
	if err != nil {
		return nil, err
	}

	err = bc.initiateBuildAssembly(build, assemblyList)
	if err != nil {
		return nil, err
	}
	return update, err
}

func (bc *BuildController) TriggerHook(build *buildapi.Build, bcg *buildapi.BuildConfig) error {
	hookType := bcg.GetWebHookType()
	trigger := bcg.WebHookTrigger(hookType)
	if trigger == nil {
		return fmt.Errorf("Unsupported hook type %v  ", hookType)
	}
	// TODO: MVIJ have to design who is going to set this secret for
	// the sercret is GitHub/GitLab webhook api credentials
	secret, err := bc.aranClient.CoreV1().Secrets("").Get(trigger.Secret, metav1.GetOptions{})
	if err != nil {
		glog.V(4).Infof("Failed to get secret %s for repository type %v", trigger.Secret, err)
		return err
	}

	account, err := bc.aranClient.CoreV1().Accounts().Get(build.GetAccount(), metav1.GetOptions{})
	if err != nil {
		glog.V(4).Infof("Failed to get account %s for repository type %v  ", build.GetAccount(), err)
		return err
	}

	gUrl := bcg.GitURL()
	u, err := url.Parse(gUrl)
	if err != nil {
		glog.V(4).Infof("Failed to create hook with upsupported git url  %v %v", gUrl, err)
		return err
	}

	repo := repository.Repo{
		Type: string(hookType),
		URL:  fmt.Sprintf("%s://%s", u.Scheme, u.Host),
		Hook: &repository.Hook{
			Enabled:     true,
			Token:       secret.Data[corev1.RepositoryToken],
			UserName:    secret.Data[corev1.RepositoryUserName],
			CartonId:    bcg.Id,
			BoxId:       bcg.OwnerID("AssemblyFactory"),
			RioAPIToken: account.Token,
		},
	}

	repoMgr := repository.Manager(hookType)
	_, err = repoMgr.CreateHook(repo)
	if err != nil {
		glog.V(4).Infof("Failed to create hook %v error ", gUrl)
		return err
	}
	return nil
}

func (bc *BuildController) GetBuildConfig(id string) (*buildapi.BuildConfig, error) {
	return bc.aranClient.BuildV1().BuildConfigs().Get(id)
}

// getBuildAssemblyName get assemblys of this build assemblyfactory
func (bc *BuildController) getBuildAssemblys(build *buildapi.Build) (*corev1.AssemblyList, error) {
	id := build.OwnerID(corev1.KindAssemblyFactory)
	if id == "" {
		return nil, fmt.Errorf("Missing %s reference id", corev1.KindAssemblyFactory)
	}

	return bc.aranClient.CoreV1().AssemblyFactorys().Describe(id)
}

func (bc *BuildController) initiateBuildAssembly(build *buildapi.Build, assemblyList *corev1.AssemblyList) error {
	var errs []string
	for _, assembly := range assemblyList.Items {
		// TODO: Apiserver put the assembly phase with AssemblyStandStill
		// if assembly.Status.Phase == corev1.AssemblyStandStill {
		// 	assembly.Status.Phase = corev1.AssemblyPending
		// 	assembly.Status.Reason = corev1.BuildCompleted
		// 	if _, err := bc.aranClient.CoreV1().Assemblys().UpdateStatus(&assembly); err != nil {
		// 		errs = append(errs, err.Error())
		// 	}
		// }

		assembly.Status.Phase = corev1.AssemblyPending
		assembly.Status.Reason = corev1.BuildCompleted
		if _, err := bc.aranClient.CoreV1().Assemblys().UpdateStatus(&assembly); err != nil {
			errs = append(errs, err.Error())
		}

	}
	if len(errs) > 0 {
		return fmt.Errorf("%v", strings.Join(errs, "; "))
	}
	return nil
}

func (bc *BuildController) UpdateImageReference(imgref *buildapi.ImageReference, mapMarks map[string]string) error {
	imgref.TypeMeta = apihelpers.TypeMeta(imgref)
	imgref.Spec.MapMarks = mapMarks
	_, err := bc.aranClient.BuildV1().ImageReferences("").Update(imgref)
	return err
}

// updateBuild is the single place where any update to a build is done in the build controller.
// It will check that the update is valid, peform any necessary processing such as calling HandleBuildCompletion,
// and apply the buildUpdate object as a patch.
func (bc *BuildController) updateBuild(build *buildapi.Build, update *buildUpdate, assembly *corev1.Assembly) error {

	stateTransition := false
	// Check whether we are transitioning to a different build phase
	if update.phase != nil && (*update.phase) != build.Status.Phase {
		stateTransition = true
	} else if build.Status.Phase == buildapi.BuildPhaseFailed && update.completionTime != nil {
		// Treat a failed->failed update as a state transition when the completionTime is getting
		// updated. This will cause an event to be emitted and completion processing to trigger.
		// We get into this state when the assembly updates the phase through the build/details subresource.
		// The phase, reason, and message are set, but no event has been emitted about the failure,
		// and the policy has not been given a chance to start the next build if one is waiting to
		// start.
		update.setPhase(buildapi.BuildPhaseFailed)
		stateTransition = true
	}

	if stateTransition {
		// Make sure that the transition is valid
		if !isValidTransition(build.Status.Phase, *update.phase) {
			return fmt.Errorf("Invalid phase transition %s -> %s", buildDesc(build), *update.phase)
		}

		// Log that we are updating build status
		reasonText := ""
		if update.reason != nil && *update.reason != "" {
			reasonText = fmt.Sprintf(" ( %s )", *update.reason)
		}

		// Update build completion timestamp if transitioning to a terminal phase
		if buildutil.IsTerminalPhase(*update.phase) {
			setBuildCompletionData(build, assembly, update)
		}
		glog.V(4).Infof("Updating build %s -> %s%s", buildDesc(build), *update.phase, reasonText)
	}

	// Ensure that a assembly name annotation has been set on the build if a assembly is available
	if update.assemblyNameAnnotation == nil && !common.HasBuildAssemblyNameAnnotation(build) && assembly != nil {
		update.setAssemblyNameAnnotation(assembly.Name)
	}

	patchedBuild, err := bc.patchBuild(build, update)
	if err != nil {
		return err
	}

	// Emit events and handle build completion if transitioned to a terminal phase
	if stateTransition {
		switch *update.phase {
		case buildapi.BuildPhaseRunning:
			bc.recorder.Eventf(patchedBuild, nil, kapi.EventTypeNormal, buildapi.BuildStartedEventReason, fmt.Sprintf(buildapi.BuildStartedEventMessage, patchedBuild.Account, patchedBuild.Name))
		case buildapi.BuildPhaseCancelled:
			bc.recorder.Eventf(patchedBuild, nil, kapi.EventTypeNormal, buildapi.BuildCancelledEventReason, fmt.Sprintf(buildapi.BuildCancelledEventMessage, patchedBuild.Account, patchedBuild.Name))
		case buildapi.BuildPhaseComplete:
			bc.recorder.Eventf(patchedBuild, nil, kapi.EventTypeNormal, buildapi.BuildCompletedEventReason, fmt.Sprintf(buildapi.BuildCompletedEventMessage, patchedBuild.Account, patchedBuild.Name))
		case buildapi.BuildPhaseError,
			buildapi.BuildPhaseFailed:
			bc.recorder.Eventf(patchedBuild, nil, kapi.EventTypeNormal, buildapi.BuildFailedEventReason, fmt.Sprintf(buildapi.BuildFailedEventMessage, patchedBuild.Account, patchedBuild.Name))
		}
		if buildutil.IsTerminalPhase(*update.phase) {
			bc.handleBuildCompletion(patchedBuild)
		}
	}
	return nil
}

func (bc *BuildController) handleBuildCompletion(build *buildapi.Build) {
	bcName := buildutil.ConfigNameForBuild(build)
	bc.enqueueBuildConfig(build.Account, bcName)
	if err := common.HandleBuildPruning(bcName, build.Account, bc.buildLister, bc.buildConfigLister, bc.aranClient); err != nil {
		utilruntime.HandleError(fmt.Errorf("Failed to prune old builds %s/%s: %v", build.Account, build.Name, err))
	}
}

func (bc *BuildController) enqueueBuildConfig(ns, name string) {
	key := resourceName(ns, name)
	bc.buildConfigQueue.Add(key)
}

func (bc *BuildController) handleBuildConfig(bcAccount string, bcName string) error {
	glog.V(4).Infof("Handing build config %s/%s", bcAccount, bcName)
	nextBuilds, hasRunningBuilds, err := policy.GetNextConfigBuild(bc.buildLister, bcAccount, bcName)
	if err != nil {
		glog.V(2).Infof("Error getting next builds for %s/%s: %v", bcAccount, bcName, err)
		return err
	}
	glog.V(5).Infof("Build config %s/%s: has %d next builds, is running builds: %v", bcAccount, bcName, len(nextBuilds), hasRunningBuilds)
	if hasRunningBuilds {
		glog.V(4).Infof("Build config %s/%s has running builds, will retry", bcAccount, bcName)
		return fmt.Errorf("build config %s/%s has running builds and cannot run more builds", bcAccount, bcName)
	}
	if len(nextBuilds) == 0 {
		glog.V(4).Infof("Build config %s/%s has no builds to run next, will retry", bcAccount, bcName)
		return fmt.Errorf("build config %s/%s has no builds to run next", bcAccount, bcName)
	}

	// Enqueue any builds to build next
	for _, build := range nextBuilds {
		glog.V(5).Infof("Queueing next build for build config %s/%s: %s", bcAccount, bcName, build.Name)
		bc.enqueueBuild(build)
	}
	return nil
}

// patchBuild generates a patch for the given build and buildUpdate
// and applies that patch using the REST client
func (bc *BuildController) patchBuild(build *buildapi.Build, update *buildUpdate) (*buildapi.Build, error) {
	// // Create a patch using the buildUpdate object
	// // updatedBuild := build.DeepCopy()
	// updatedBuild := build
	// update.apply(updatedBuild)
	//
	// patch, err := validation.CreateBuildPatch(build, updatedBuild)
	// if err != nil {
	// 	return nil, fmt.Errorf("failed to create a build patch: %v", err)
	// }
	//
	// glog.V(5).Infof("Patching build %s with %v", buildDesc(build), update)
	// return bc.aranClient.BuildV1().Builds().Patch(build.Account, build.Name, updatedBuild)
	return build, nil
}

// findMissingAssembly uses the REST client directly to determine if a assembly exists or not.
// It is called when a corresponding assembly for a build is not found in the cache.
func (bc *BuildController) findMissingAssembly(build *buildapi.Build) *corev1.Assembly {
	// Make one last attempt to fetch the assembly using the REST client
	// TODO: open buildapi.GetBuildAssemblyName(build)
	assembly, err := bc.aranClient.CoreV1().Assemblys().Get(build.Name, metav1.GetOptions{})
	if err == nil {
		glog.V(2).Infof("Found missing assembly for build %s by using direct client.", buildDesc(build))
		return assembly
	}
	return nil
}

// getBuildByKey looks up a build by key in the buildInformer cache
func (bc *BuildController) getBuildByKey(key string) (*buildapi.Build, error) {
	obj, exists, err := bc.buildInformer.GetIndexer().GetByKey(key)
	if err != nil {
		glog.V(2).Infof("Unable to retrieve build %q from store: %v", key, err)
		return nil, err
	}
	if !exists {
		glog.V(2).Infof("Build %q has been deleted", key)
		return nil, nil
	}

	return obj.(*buildapi.Build), nil
}

// assemblyUpdated gets called by the assembly informer event handler whenever a assembly
// is updated or there is a relist of assemblys
func (bc *BuildController) assemblyUpdated(old, cur interface{}) {
	// A periodic relist will send update events for all known assemblys.
	curAssembly := cur.(*corev1.Assembly)
	oldAssembly := old.(*corev1.Assembly)
	// The old and new ResourceVersion will be the same in a relist of assemblys.
	// Here we ignore assembly relists because we already listen to build relists.
	if curAssembly.ResourceVersion == oldAssembly.ResourceVersion {
		return
	}
	if isBuildAssembly(curAssembly) {
		bc.enqueueBuildForAssembly(curAssembly)
	}
}

// assemblyDeleted gets called by the assembly informer event handler whenever a assembly
// is deleted
func (bc *BuildController) assemblyDeleted(obj interface{}) {
	assembly, ok := obj.(*corev1.Assembly)
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("couldn't get object from tombstone: %+v", obj))
			return
		}
		assembly, ok = tombstone.Obj.(*corev1.Assembly)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("tombstone contained object that is not a assembly: %+v", obj))
			return
		}
	}
	if isBuildAssembly(assembly) {
		bc.enqueueBuildForAssembly(assembly)
	}
}

// buildAdded is called by the build informer event handler whenever a build
// is created
func (bc *BuildController) buildAdded(obj interface{}) {
	build := obj.(*buildapi.Build)
	bc.enqueueBuild(build)
}

// buildUpdated is called by the build informer event handler whenever a build
// is updated or there is a relist of builds
func (bc *BuildController) buildUpdated(old, cur interface{}) {
	build := cur.(*buildapi.Build)
	bc.enqueueBuild(build)
}

// buildDeleted is called by the build informer event handler whenever a build
// is deleted
func (bc *BuildController) buildDeleted(obj interface{}) {
	build, ok := obj.(*buildapi.Build)
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("couldn't get object from tombstone: %+v", obj))
			return
		}
		build, ok = tombstone.Obj.(*buildapi.Build)
		if !ok {
			utilruntime.HandleError(fmt.Errorf("tombstone contained object that is not a assembly: %+v", obj))
			return
		}
	}
	// If the build was not in a complete state, poke the buildconfig to run the next build
	if !buildutil.IsBuildComplete(build) {
		bcName := buildutil.ConfigNameForBuild(build)
		bc.enqueueBuildConfig(build.Account, bcName)
	}
}

// enqueueBuild adds the given build to the buildQueue.
func (bc *BuildController) enqueueBuild(build *buildapi.Build) {
	key := resourceName(build.Account, build.Name)
	bc.buildQueue.Add(key)
}

// enqueueBuildForAssembly adds the build corresponding to the given assembly to the controller
// buildQueue. If a build is not found for the assembly, then an error is logged.
func (bc *BuildController) enqueueBuildForAssembly(assembly *corev1.Assembly) {
	bc.buildQueue.Add(resourceName(assembly.Account, buildutil.GetBuildName(assembly)))
}

// imageStreamAdded queues any builds that have registered themselves for this image stream.
// Because builds are level driven when resolving images, we are not concerned with duplicate
// build events.
func (bc *BuildController) imageStreamAdded(obj interface{}) {
	stream := obj.(*imageapi.ImageReference)
	for _, buildKey := range bc.imageStreamQueue.Pop(resourceName(stream.Account, stream.Name)) {
		bc.buildQueue.Add(buildKey)
	}
}

// imageStreamUpdated queues any builds that have registered themselves for the image stream.
func (bc *BuildController) imageStreamUpdated(old, cur interface{}) {
	bc.imageStreamAdded(cur)
}

// handleBuildError is called by the main work loop to check the return of calling handleBuild.
// If an error occurred, then the key is re-added to the buildQueue unless it has been retried too many
// times.
func (bc *BuildController) handleBuildError(err error, key interface{}) {
	if err == nil {
		bc.buildQueue.Forget(key)
		return
	}

	// if strategy.IsFatal(err) {
	// 	glog.V(2).Infof("Will not retry fatal error for key %v: %v", key, err)
	// 	bc.buildQueue.Forget(key)
	// 	return
	// }

	if bc.buildQueue.NumRequeues(key) < maxRetries {
		glog.V(4).Infof("Retrying key %v: %v", key, err)
		bc.buildQueue.AddRateLimited(key)
		return
	}

	glog.V(2).Infof("Giving up retrying %v: %v", key, err)
	bc.buildQueue.Forget(key)
}

// handleBuildConfigError is called by the buildConfig work loop to check the return of calling handleBuildConfig.
// If an error occurred, then the key is re-added to the buildConfigQueue unless it has been retried too many
// times.
func (bc *BuildController) handleBuildConfigError(err error, key interface{}) {
	if err == nil {
		bc.buildConfigQueue.Forget(key)
		return
	}

	if bc.buildConfigQueue.NumRequeues(key) < maxRetries {
		glog.V(4).Infof("Retrying key %v: %v", key, err)
		bc.buildConfigQueue.AddRateLimited(key)
		return
	}

	glog.V(2).Infof("Giving up retrying %v: %v", key, err)
	bc.buildConfigQueue.Forget(key)
}

// isBuildAssembly returns true if the given assembly is a build assembly
func isBuildAssembly(assembly *corev1.Assembly) bool {
	return len(buildutil.GetBuildName(assembly)) > 0
}

// buildDesc is a utility to format the account/name and phase of a build
// for errors and logging
func buildDesc(build *buildapi.Build) string {
	return fmt.Sprintf("%s/%s (%s)", build.Account, build.Name, build.Status.Phase)
}

// transitionToPhase returns a buildUpdate object to transition a build to a new
// phase with the given reason and message
func transitionToPhase(phase buildapi.BuildPhase, reason buildapi.StatusReason, message string) *buildUpdate {
	update := &buildUpdate{}
	update.setPhase(phase)
	update.setReason(reason)
	update.setMessage(message)
	return update
}

// isValidTransition returns true if the given phase transition is valid
func isValidTransition(from, to buildapi.BuildPhase) bool {
	if from == to {
		return true
	}

	switch {
	case buildutil.IsTerminalPhase(from):
		return false
	case from == buildapi.BuildPhasePending:
		switch to {
		case buildapi.BuildPhaseNew:
			return false
		}
	case from == buildapi.BuildPhaseRunning:
		switch to {
		case buildapi.BuildPhaseNew,
			buildapi.BuildPhasePending:
			return false
		}
	}

	return true
}

// setBuildCompletionData sets the build completion time and duration as well as the start time
// if not already set on the given buildUpdate object.  It also sets the log tail data
// if applicable.
func setBuildCompletionData(build *buildapi.Build, assembly *corev1.Assembly, update *buildUpdate) {
	now := metav1.Now()

	startTime := build.Status.StartTimestamp
	if startTime == emptyTime {
		if assembly != nil {
			// startTime = assembly.Status.StartTime
		}

		if startTime == emptyTime {
			startTime = now
		}
		update.setStartTime(startTime)
	}
	if build.Status.CompletionTimestamp == emptyTime {
		update.setCompletionTime(now)
		update.setDuration(now.Rfc3339Copy().Time.Sub(startTime.Rfc3339Copy().Time))
	}

	if build.Status.Phase == buildapi.BuildPhaseFailed && assembly != nil && len(build.Status.LogSnippet) == 0 { // && len(assembly.Status.ContainerStatuses) != 0 && assembly.Status.ContainerStatuses[0].State.Terminated != nil
		msg := assembly.Status.Message // assembly.Status.ContainerStatuses[0].State.Terminated.Message
		if len(msg) != 0 {
			parts := strings.Split(strings.TrimRight(msg, "\n"), "\n")

			excerptLength := maxExcerptLength
			if len(parts) < maxExcerptLength {
				excerptLength = len(parts)
			}
			excerpt := parts[len(parts)-excerptLength:]
			for i, line := range excerpt {
				if len(line) > 120 {
					excerpt[i] = line[:58] + "..." + line[len(line)-59:]
				}
			}
			msg = strings.Join(excerpt, "\n")
			update.setLogSnippet(msg)
		}
	}

}

// hasError returns true if any error (aggregate or no) matches any of the
// provided functions.
func hasError(err error, fns ...utilerrors.Matcher) bool {
	if err == nil {
		return false
	}
	if agg, ok := err.(utilerrors.Aggregate); ok {
		for _, err := range agg.Errors() {
			if hasError(err, fns...) {
				return true
			}
		}
		return false
	}
	for _, fn := range fns {
		if fn(err) {
			return true
		}
	}
	return false
}

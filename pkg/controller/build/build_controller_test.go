package build

import (
	"fmt"
	"reflect"
	"testing"
	"time"

	"gitlab.com/rioos/beedi/pkg/api/legacyscheme"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	kapi "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	rioclientsetfake "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	rioinformers "gitlab.com/rioos/beedi/pkg/client/informers"
	apiequality "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/equality"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"

	clientgotesting "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"

	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	imageapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/build/v1/validation"
	"gitlab.com/rioos/beedi/pkg/build/common"
	"gitlab.com/rioos/beedi/pkg/build/policy"
	strategy "gitlab.com/rioos/beedi/pkg/build/strategy"
	buildutil "gitlab.com/rioos/beedi/pkg/build/util"
	imageclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	buildfakeclient "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	imagefakeclient "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
)

// TestHandleBuild is the main test for build updates through the controller
func TestHandleBuild(t *testing.T) {

	// patch appears to drop sub-second accuracy from times, which causes problems
	// during equality testing later, so start with a rounded number of seconds for a time.
	now := metav1.NewTime(time.Now().Round(time.Second))
	before := metav1.NewTime(now.Time.Add(-1 * time.Hour))

	build := func(phase buildapi.BuildPhase) *buildapi.Build {
		b := dockerStrategy(mockBuild(phase, buildapi.BuildOutput{}))
		if phase != buildapi.BuildPhaseNew {
			assemblyName := buildapi.GetBuildAssemblyName(b)
			common.SetBuildAssemblyNameAnnotation(b, assemblyName)
		}
		return b
	}
	assembly := func(phase v1.AssemblyPhase) *v1.Assembly {
		p := mockBuildAssembly(build(buildapi.BuildPhaseNew))
		p.Status.Phase = phase
		return p
	}
	withTerminationMessage := func(assembly *v1.Assembly) *v1.Assembly {
		assembly.Status.Message = "termination message"
		return assembly
	}
	withAssemblyCreationTS := func(assembly *v1.Assembly, tm metav1.Time) *v1.Assembly {
		assembly.CreationTimestamp = tm
		return assembly
	}

	cancelled := func(build *buildapi.Build) *buildapi.Build {
		build.Status.Cancelled = true
		return build
	}
	withCompletionTS := func(build *buildapi.Build) *buildapi.Build {
		build.Status.CompletionTimestamp = &now
		return build
	}
	withBuildCreationTS := func(build *buildapi.Build, tm metav1.Time) *buildapi.Build {
		build.CreationTimestamp = tm
		return build
	}
	withLogSnippet := func(build *buildapi.Build) *buildapi.Build {
		build.Status.Message = "termination message"
		return build
	}

	tests := []struct {
		name string

		// Conditions
		build                 *buildapi.Build
		assembly              *v1.Assembly
		runPolicy             *fakeRunPolicy
		errorOnAssemblyDelete bool
		errorOnAssemblyCreate bool
		errorOnBuildUpdate    bool

		// Expected Result
		expectUpdate          *buildUpdate
		expectAssemblyCreated bool
		expectAssemblyDeleted bool
		expectError           bool
	}{
		{
			name:     "cancel running build",
			build:    cancelled(build(buildapi.BuildPhaseRunning)),
			assembly: assembly(v1.AssemblyRunning),
			expectUpdate: newUpdate().phase(buildapi.BuildPhaseCancelled).
				reason(buildapi.StatusReasonCancelledBuild).
				message(buildapi.StatusMessageCancelledBuild).
				completionTime(now).
				startTime(now).update,
			expectAssemblyDeleted: true,
		},
		{
			name:         "cancel build in terminal state",
			build:        cancelled(withCompletionTS(build(buildapi.BuildPhaseComplete))),
			assembly:     assembly(v1.AssemblyRunning),
			expectUpdate: nil,
		},
		{
			name:  "cancel build with delete assembly error",
			build: cancelled(build(buildapi.BuildPhaseRunning)),
			errorOnAssemblyDelete: true,
			expectUpdate:          nil,
			expectError:           true,
		},
		{
			name:  "new -> pending",
			build: build(buildapi.BuildPhaseNew),
			expectUpdate: newUpdate().
				phase(buildapi.BuildPhasePending).
				reason("").
				message("").
				assemblyNameAnnotation(assembly(v1.AssemblyPending).Name).
				update,
			expectAssemblyCreated: true,
		},
		{
			name:     "new with existing newer assembly",
			build:    withBuildCreationTS(build(buildapi.BuildPhaseNew), before),
			assembly: withAssemblyCreationTS(assembly(v1.AssemblyRunning), now),
			expectUpdate: newUpdate().
				phase(buildapi.BuildPhaseRunning).
				reason("").
				message("").
				startTime(now).
				assemblyNameAnnotation(assembly(v1.AssemblyRunning).Name).
				update,
		},
		{
			name:     "new with existing older assembly",
			build:    withBuildCreationTS(build(buildapi.BuildPhaseNew), now),
			assembly: withAssemblyCreationTS(assembly(v1.AssemblyRunning), before),
			expectUpdate: newUpdate().
				phase(buildapi.BuildPhaseError).
				reason(buildapi.StatusReasonBuildAssemblyExists).
				message(buildapi.StatusMessageBuildAssemblyExists).
				assemblyNameAnnotation(assembly(v1.AssemblyRunning).Name).
				startTime(now).
				completionTime(now).
				update,
		},
		{
			name:         "new not runnable by policy",
			build:        build(buildapi.BuildPhaseNew),
			runPolicy:    &fakeRunPolicy{notRunnable: true},
			expectUpdate: nil,
		},
		{
			name:                  "new -> pending with update error",
			build:                 build(buildapi.BuildPhaseNew),
			errorOnBuildUpdate:    true,
			expectUpdate:          nil,
			expectAssemblyCreated: true,
			expectError:           true,
		},
		{
			name:     "pending -> running",
			build:    build(buildapi.BuildPhasePending),
			assembly: assembly(v1.AssemblyRunning),
			expectUpdate: newUpdate().
				phase(buildapi.BuildPhaseRunning).
				reason("").
				message("").
				startTime(now).
				update,
		},
		{
			name:               "pending -> running with update error",
			build:              build(buildapi.BuildPhasePending),
			assembly:           assembly(v1.AssemblyRunning),
			errorOnBuildUpdate: true,
			expectUpdate:       nil,
			expectError:        true,
		},
		{
			name:     "pending -> failed",
			build:    build(buildapi.BuildPhasePending),
			assembly: assembly(v1.AssemblyFailed),
			expectUpdate: newUpdate().
				phase(buildapi.BuildPhaseFailed).
				reason(buildapi.StatusReasonGenericBuildFailed).
				message(buildapi.StatusMessageGenericBuildFailed).
				startTime(now).
				completionTime(now).
				update,
		},
		{
			name:         "pending -> pending",
			build:        build(buildapi.BuildPhasePending),
			assembly:     assembly(v1.AssemblyPending),
			expectUpdate: nil,
		},
		{
			name:     "running -> complete",
			build:    build(buildapi.BuildPhaseRunning),
			assembly: assembly(v1.AssemblyDestroyed),
			expectUpdate: newUpdate().
				phase(buildapi.BuildPhaseComplete).
				reason("").
				message("").
				startTime(now).
				completionTime(now).
				update,
		},
		{
			name:         "running -> running",
			build:        build(buildapi.BuildPhaseRunning),
			assembly:     assembly(v1.AssemblyRunning),
			expectUpdate: nil,
		},
		{
			name:  "running with missing assembly",
			build: build(buildapi.BuildPhaseRunning),
			expectUpdate: newUpdate().
				phase(buildapi.BuildPhaseError).
				reason(buildapi.StatusReasonBuildAssemblyDeleted).
				message(buildapi.StatusMessageBuildAssemblyDeleted).
				startTime(now).
				completionTime(now).
				update,
		},
		{
			name:     "failed -> failed with no completion timestamp",
			build:    build(buildapi.BuildPhaseFailed),
			assembly: assembly(v1.AssemblyFailed),
			expectUpdate: newUpdate().
				startTime(now).
				completionTime(now).
				update,
		},
		{
			name:     "failed -> failed with completion timestamp+message and no logsnippet",
			build:    withCompletionTS(build(buildapi.BuildPhaseFailed)),
			assembly: withTerminationMessage(assembly(v1.AssemblyFailed)),
			expectUpdate: newUpdate().
				startTime(now).
				logSnippet("termination message").
				update,
		},
		{
			name:     "failed -> failed with completion timestamp+message and logsnippet",
			build:    withLogSnippet(withCompletionTS(build(buildapi.BuildPhaseFailed))),
			assembly: withTerminationMessage(assembly(v1.AssemblyFailed)),
		},
	}

	for _, tc := range tests {
		func() {
			var patchedBuild *buildapi.Build
			var appliedPatch string
			buildClient := fakeBuildClient(tc.build)
			buildClient.(*rioclientsetfake.Clientset).PrependReactor("patch", "builds",
				func(action clientgotesting.Action) (bool, runtime.Object, error) {
					if tc.errorOnBuildUpdate {
						return true, nil, fmt.Errorf("error")
					}
					var err error
					patchAction := action.(clientgotesting.PatchActionImpl)
					appliedPatch = string(patchAction.Patch)
					patchedBuild, err = validation.ApplyBuildPatch(tc.build, patchAction.Patch)
					if err != nil {
						panic(fmt.Sprintf("unexpected error: %v", err))
					}
					return true, patchedBuild, nil
				})
			var aranClient rioclientset.Interface
			if tc.assembly != nil {
				aranClient = fakeRioOSClientSet(tc.assembly)
			} else {
				aranClient = fakeRioOSClientSet()
			}
			assemblyDeleted := false
			assemblyCreated := false
			aranClient.(*rioclientsetfake.Clientset).PrependReactor("delete", "assemblys",
				func(action clientgotesting.Action) (bool, runtime.Object, error) {
					if tc.errorOnAssemblyDelete {
						return true, nil, fmt.Errorf("error")
					}
					assemblyDeleted = true
					return true, nil, nil
				})
			aranClient.(*rioclientsetfake.Clientset).PrependReactor("create", "assemblys",
				func(action clientgotesting.Action) (bool, runtime.Object, error) {
					if tc.errorOnAssemblyCreate {
						return true, nil, fmt.Errorf("error")
					}
					assemblyCreated = true
					return true, nil, nil
				})

			bc := newFakeBuildController(buildClient, nil, aranClient, nil)
			defer bc.stop()

			runPolicy := tc.runPolicy
			if runPolicy == nil {
				runPolicy = &fakeRunPolicy{}
			}
			bc.runPolicies = []policy.RunPolicy{runPolicy}

			err := bc.handleBuild(tc.build)
			if err != nil {
				if !tc.expectError {
					t.Errorf("%s: unexpected error: %v", tc.name, err)
				}
			}
			if err == nil && tc.expectError {
				t.Errorf("%s: expected error, got none", tc.name)
			}
			if tc.expectUpdate == nil && patchedBuild != nil {
				t.Errorf("%s: did not expect a build update, got patch %s", tc.name, appliedPatch)
			}
			if tc.expectAssemblyCreated != assemblyCreated {
				t.Errorf("%s: assembly created. expected: %v, actual: %v", tc.name, tc.expectAssemblyCreated, assemblyCreated)
			}
			if tc.expectUpdate != nil {
				if patchedBuild == nil {
					t.Errorf("%s: did not get an update. Expected: %v", tc.name, tc.expectUpdate)
					return
				}
				expectedBuild := tc.build
				tc.expectUpdate.apply(expectedBuild)

				// For start/completion/duration fields, simply validate that they are set/not set

				if tc.expectUpdate.startTime != nil && patchedBuild.Status.StartTimestamp != nil {
					expectedBuild.Status.StartTimestamp = patchedBuild.Status.StartTimestamp
				}
				if tc.expectUpdate.completionTime != nil && patchedBuild.Status.CompletionTimestamp != nil {
					expectedBuild.Status.CompletionTimestamp = patchedBuild.Status.CompletionTimestamp
					expectedBuild.Status.Duration = patchedBuild.Status.Duration
				}
				expectedBuild.CreationTimestamp = patchedBuild.CreationTimestamp

				if !apiequality.Semantic.DeepEqual(*expectedBuild, *patchedBuild) {
					t.Errorf("%s: did not get expected %v on build. Patch: %s", tc.name, tc.expectUpdate, appliedPatch)
				}
			}
		}()
	}

}

// TestWork - High-level test of the work function to ensure that a build
// in the queue will be handled by updating the build status to pending
func TestWorkWithNewBuild(t *testing.T) {
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{}))
	var patchedBuild *buildapi.Build
	buildClient := fakeBuildClient(build)
	buildClient.(*rioclientsetfake.Clientset).PrependReactor("patch", "builds", applyBuildPatchReaction(t, build, &patchedBuild))

	bc := newFakeBuildController(buildClient, nil, nil, nil)
	defer bc.stop()
	bc.enqueueBuild(build)

	bc.buildWork()

	if bc.buildQueue.Len() > 0 {
		t.Errorf("Expected queue to be empty")
	}
	if patchedBuild == nil {
		t.Errorf("Expected patched build not to be nil")
	}

	if patchedBuild != nil && patchedBuild.Status.Phase != buildapi.BuildPhasePending {
		t.Errorf("Expected patched build status set to Pending. It is %s", patchedBuild.Status.Phase)
	}
}

func TestCreateBuildAssembly(t *testing.T) {
	aranClient := fakeRioOSClientSet()
	bc := newFakeBuildController(nil, nil, aranClient, nil)
	defer bc.stop()
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{}))

	update, err := bc.createBuildAssembly(build)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
		return
	}
	assemblyName := buildapi.GetBuildAssemblyName(build)
	// Validate update
	expected := &buildUpdate{}
	expected.setAssemblyNameAnnotation(assemblyName)
	expected.setPhase(buildapi.BuildPhasePending)
	expected.setReason("")
	expected.setMessage("")
	validateUpdate(t, "create build assembly", expected, update)
	// Make sure that a assembly was created
	_, err = aranClient.Core().Assemblys().Get(assemblyName, metav1.GetOptions{})
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestCreateBuildAssemblyWithImageReferenceOutput(t *testing.T) {
	imageStream := &imageapi.ImageReference{}
	imageStream.Namespace = "isnamespace"
	imageStream.Name = "isname"
	imageStream.Status.DockerImageRepository = "namespace/image-name"
	imageClient := fakeImageClient(imageStream)
	imageStreamRef := &kapi.ObjectReference{Name: "isname:latest", Namespace: "isnamespace", Kind: "ImageMark"}
	bc := newFakeBuildController(nil, imageClient, nil, nil)
	defer bc.stop()
	pushsecret := ""
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{To: imageStreamRef, PushSecret: &pushsecret}))
	assemblyName := buildapi.GetBuildAssemblyName(build)

	update, err := bc.createBuildAssembly(build)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	expected := &buildUpdate{}
	expected.setAssemblyNameAnnotation(assemblyName)
	expected.setPhase(buildapi.BuildPhasePending)
	expected.setReason("")
	expected.setMessage("")
	expected.setOutputRef("namespace/image-name:latest")
	validateUpdate(t, "create build assembly with imagestream output", expected, update)
	if len(bc.imageStreamQueue.Pop("isnamespace/isname")) > 0 {
		t.Errorf("should not have queued build update")
	}
}

func TestCreateBuildAssemblyWithOutputImageReferenceMissing(t *testing.T) {
	imageStreamRef := &kapi.ObjectReference{Name: "isname:latest", Namespace: "isnamespace", Kind: "ImageMark"}
	bc := newFakeBuildController(nil, nil, nil, nil)
	defer bc.stop()
	pushsecret := ""
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{To: imageStreamRef, PushSecret: &pushsecret}))

	update, err := bc.createBuildAssembly(build)

	if err != nil {
		t.Fatalf("Expected no error")
	}
	expected := &buildUpdate{}
	expected.setReason(buildapi.StatusReasonInvalidOutputReference)
	expected.setMessage(buildapi.StatusMessageInvalidOutputRef)
	validateUpdate(t, "create build assembly with image stream error", expected, update)
	if !reflect.DeepEqual(bc.imageStreamQueue.Pop("isnamespace/isname"), []string{"namespace/data-build"}) {
		t.Errorf("should have queued build update: %#v", bc.imageStreamQueue)
	}
}

func TestCreateBuildAssemblyWithImageReferenceMissing(t *testing.T) {
	imageStreamRef := &kapi.ObjectReference{Name: "isname:latest", Kind: "DockerImage"}
	bc := newFakeBuildController(nil, nil, nil, nil)
	defer bc.stop()
	pushsecret := ""
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{To: imageStreamRef, PushSecret: &pushsecret}))
	build.Spec.Strategy.DockerStrategy.From = &kapi.ObjectReference{Kind: "ImageMark", Name: "isname:latest"}

	update, err := bc.createBuildAssembly(build)
	if err != nil {
		t.Fatalf("Expected no error: %v", err)
	}
	expected := &buildUpdate{}
	expected.setReason(buildapi.StatusReasonInvalidImageReference)
	expected.setMessage(buildapi.StatusMessageInvalidImageRef)
	validateUpdate(t, "create build assembly with image stream error", expected, update)
	if !reflect.DeepEqual(bc.imageStreamQueue.Pop("namespace/isname"), []string{"namespace/data-build"}) {
		t.Errorf("should have queued build update: %#v", bc.imageStreamQueue)
	}
}

func TestCreateBuildAssemblyWithImageReferenceUnresolved(t *testing.T) {
	imageStream := &imageapi.ImageReference{}
	imageStream.Namespace = "isnamespace"
	imageStream.Name = "isname"
	imageStream.Status.DockerImageRepository = ""
	imageClient := fakeImageClient(imageStream)
	imageStreamRef := &kapi.ObjectReference{Name: "isname:latest", Namespace: "isnamespace", Kind: "ImageMark"}
	bc := newFakeBuildController(nil, imageClient, nil, nil)
	defer bc.stop()
	pushsecret := ""
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{To: imageStreamRef, PushSecret: &pushsecret}))

	update, err := bc.createBuildAssembly(build)

	if err == nil {
		t.Fatalf("Expected error")
	}
	expected := &buildUpdate{}
	expected.setReason(buildapi.StatusReasonInvalidOutputReference)
	expected.setMessage(buildapi.StatusMessageInvalidOutputRef)
	validateUpdate(t, "create build assembly with image stream error", expected, update)
	if !reflect.DeepEqual(bc.imageStreamQueue.Pop("isnamespace/isname"), []string{"namespace/data-build"}) {
		t.Errorf("should have queued build update")
	}
}

type errorStrategy struct{}

func (*errorStrategy) CreateBuildAssembly(build *buildapi.Build) (*v1.Assembly, error) {
	return nil, fmt.Errorf("error")
}

func TestCreateBuildAssemblyWithAssemblySpecCreationError(t *testing.T) {
	bc := newFakeBuildController(nil, nil, nil, nil)
	defer bc.stop()
	bc.createStrategy = &errorStrategy{}
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{}))

	update, err := bc.createBuildAssembly(build)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	expected := &buildUpdate{}
	expected.setReason(buildapi.StatusReasonCannotCreateBuildAssemblySpec)
	expected.setMessage(buildapi.StatusMessageCannotCreateBuildAssemblySpec)
	validateUpdate(t, "create build assembly with assembly spec creation error", expected, update)
}

func TestCreateBuildAssemblyWithNewerExistingAssembly(t *testing.T) {
	now := metav1.Now()
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{}))
	build.Status.StartTimestamp = &now

	existingAssembly := &v1.Assembly{Status: &v1.AssemblyStatus{}, Spec: &v1.AssemblySpec{}}
	existingAssembly.Name = buildapi.GetBuildAssemblyName(build)
	existingAssembly.Namespace = build.Namespace
	existingAssembly.CreationTimestamp = metav1.NewTime(now.Time.Add(time.Hour))

	aranClient := fakeRioOSClientSet(existingAssembly)
	errorReaction := func(action clientgotesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.NewAlreadyExists(schema.GroupResource{Group: "", Resource: "assemblys"}, existingAssembly.Name)
	}
	aranClient.(*rioclientsetfake.Clientset).PrependReactor("create", "assemblys", errorReaction)
	bc := newFakeBuildController(nil, nil, aranClient, nil)
	bc.start()
	defer bc.stop()

	update, err := bc.createBuildAssembly(build)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	if update != nil {
		t.Errorf("unexpected update: %v", update)
	}
}

func TestCreateBuildAssemblyWithOlderExistingAssembly(t *testing.T) {
	now := metav1.Now()
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{}))
	build.CreationTimestamp = now

	existingAssembly := &v1.Assembly{Status: &v1.AssemblyStatus{}, Spec: &v1.AssemblySpec{}}
	existingAssembly.Name = buildapi.GetBuildAssemblyName(build)
	existingAssembly.Namespace = build.Namespace
	existingAssembly.CreationTimestamp = metav1.NewTime(now.Time.Add(-1 * time.Hour))

	aranClient := fakeRioOSClientSet(existingAssembly)
	errorReaction := func(action clientgotesting.Action) (bool, runtime.Object, error) {
		return true, nil, errors.NewAlreadyExists(schema.GroupResource{Group: "", Resource: "assemblys"}, existingAssembly.Name)
	}
	aranClient.(*rioclientsetfake.Clientset).PrependReactor("create", "assemblys", errorReaction)
	bc := newFakeBuildController(nil, nil, aranClient, nil)
	defer bc.stop()

	update, err := bc.createBuildAssembly(build)

	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}

	expected := &buildUpdate{}
	expected.setPhase(buildapi.BuildPhaseError)
	expected.setReason(buildapi.StatusReasonBuildAssemblyExists)
	expected.setMessage(buildapi.StatusMessageBuildAssemblyExists)
	validateUpdate(t, "create build assembly with assembly with older existing assembly", expected, update)
}

func TestCreateBuildAssemblyWithAssemblyCreationError(t *testing.T) {
	aranClient := fakeRioOSClientSet()
	errorReaction := func(action clientgotesting.Action) (bool, runtime.Object, error) {
		return true, nil, fmt.Errorf("error")
	}
	aranClient.(*rioclientsetfake.Clientset).PrependReactor("create", "assemblys", errorReaction)
	bc := newFakeBuildController(nil, nil, aranClient, nil)
	defer bc.stop()
	build := dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{}))

	update, err := bc.createBuildAssembly(build)

	if err == nil {
		t.Errorf("expected error")
	}

	expected := &buildUpdate{}
	expected.setReason(buildapi.StatusReasonCannotCreateBuildAssembly)
	expected.setMessage(buildapi.StatusMessageCannotCreateBuildAssembly)
	validateUpdate(t, "create build assembly with assembly creation error", expected, update)
}

func TestCancelBuild(t *testing.T) {
	build := mockBuild(buildapi.BuildPhaseRunning, buildapi.BuildOutput{})
	build.Name = "canceltest"
	build.Namespace = "testns"
	assembly := &v1.Assembly{Status: &v1.AssemblyStatus{}, Spec: &v1.AssemblySpec{}}
	assembly.Name = "canceltest-build"
	assembly.Namespace = "testns"
	client := rioclientsetfake.NewSimpleClientset(assembly)
	bc := BuildController{
		aranClient: client,
	}
	update, err := bc.cancelBuild(build)
	if err != nil {
		t.Errorf("unexpected error: %v", err)
	}
	if _, err := client.Core().Assemblys().Get("canceltest-build", metav1.GetOptions{}); err == nil {
		t.Errorf("expect assembly canceltest-build to have been deleted")
	}
	if update.phase == nil || *update.phase != buildapi.BuildPhaseCancelled {
		t.Errorf("expected phase to be set to cancelled")
	}
	if update.reason == nil || *update.reason != buildapi.StatusReasonCancelledBuild {
		t.Errorf("expected status reason to be set to %s", buildapi.StatusReasonCancelledBuild)
	}
	if update.message == nil || *update.message != buildapi.StatusMessageCancelledBuild {
		t.Errorf("expected status message to be set to %s", buildapi.StatusMessageCancelledBuild)
	}
}

func TestShouldIgnore(t *testing.T) {

	setCompletionTimestamp := func(build *buildapi.Build) *buildapi.Build {
		now := metav1.Now()
		build.Status.CompletionTimestamp = &now
		return build
	}

	tests := []struct {
		name         string
		build        *buildapi.Build
		expectIgnore bool
	}{
		{
			name:         "new docker build",
			build:        dockerStrategy(mockBuild(buildapi.BuildPhaseNew, buildapi.BuildOutput{})),
			expectIgnore: false,
		},
		{
			name:         "running docker build",
			build:        dockerStrategy(mockBuild(buildapi.BuildPhaseRunning, buildapi.BuildOutput{})),
			expectIgnore: false,
		},
		{
			name:         "cancelled docker build",
			build:        dockerStrategy(mockBuild(buildapi.BuildPhaseCancelled, buildapi.BuildOutput{})),
			expectIgnore: true,
		},
		{
			name:         "completed docker build with no completion timestamp",
			build:        dockerStrategy(mockBuild(buildapi.BuildPhaseComplete, buildapi.BuildOutput{})),
			expectIgnore: false,
		},
		{
			name:         "completed docker build with completion timestamp",
			build:        setCompletionTimestamp(dockerStrategy(mockBuild(buildapi.BuildPhaseComplete, buildapi.BuildOutput{}))),
			expectIgnore: true,
		},
		{
			name:         "running pipeline build",
			build:        pipelineStrategy(mockBuild(buildapi.BuildPhaseRunning, buildapi.BuildOutput{})),
			expectIgnore: true,
		},
	}

	for _, test := range tests {
		actual := shouldIgnore(test.build)
		if expected := test.expectIgnore; actual != expected {
			t.Errorf("%s: expected result: %v, actual: %v", test.name, expected, actual)
		}
	}

}

func TestIsValidTransition(t *testing.T) {
	phases := []buildapi.BuildPhase{
		buildapi.BuildPhaseNew,
		buildapi.BuildPhasePending,
		buildapi.BuildPhaseRunning,
		buildapi.BuildPhaseComplete,
		buildapi.BuildPhaseFailed,
		buildapi.BuildPhaseError,
		buildapi.BuildPhaseCancelled,
	}
	for _, fromPhase := range phases {
		for _, toPhase := range phases {
			if buildutil.IsTerminalPhase(fromPhase) && fromPhase != toPhase {
				if isValidTransition(fromPhase, toPhase) {
					t.Errorf("transition %v -> %v should be invalid", fromPhase, toPhase)
				}
				continue
			}
			if fromPhase == buildapi.BuildPhasePending && toPhase == buildapi.BuildPhaseNew {
				if isValidTransition(fromPhase, toPhase) {
					t.Errorf("transition %v -> %v should be invalid", fromPhase, toPhase)
				}
				continue
			}
			if fromPhase == buildapi.BuildPhaseRunning && (toPhase == buildapi.BuildPhaseNew || toPhase == buildapi.BuildPhasePending) {
				if isValidTransition(fromPhase, toPhase) {
					t.Errorf("transition %v -> %v shluld be invalid", fromPhase, toPhase)
				}
				continue
			}

			if !isValidTransition(fromPhase, toPhase) {
				t.Errorf("transition %v -> %v should be valid", fromPhase, toPhase)
			}
		}
	}
}

func TestIsTerminal(t *testing.T) {
	tests := map[buildapi.BuildPhase]bool{
		buildapi.BuildPhaseNew:       false,
		buildapi.BuildPhasePending:   false,
		buildapi.BuildPhaseRunning:   false,
		buildapi.BuildPhaseComplete:  true,
		buildapi.BuildPhaseFailed:    true,
		buildapi.BuildPhaseError:     true,
		buildapi.BuildPhaseCancelled: true,
	}
	for phase, expected := range tests {
		if actual := buildutil.IsTerminalPhase(phase); actual != expected {
			t.Errorf("unexpected response for %s: %v", phase, actual)
		}
	}
}

func TestSetBuildCompletionTimestampAndDuration(t *testing.T) {
	// set start time to 2 seconds ago to have some significant duration
	startTime := metav1.NewTime(time.Now().Add(time.Second * -2))
	earlierTime := metav1.NewTime(startTime.Add(time.Hour * -1))

	// Marker times used for validation
	afterStartTimeBeforeNow := metav1.NewTime(time.Time{})

	// Marker durations used for validation
	greaterThanZeroLessThanSinceStartTime := time.Duration(0)
	atLeastOneHour := time.Duration(0)
	zeroDuration := time.Duration(0)

	buildWithStartTime := &buildapi.Build{}
	buildWithStartTime.Status.StartTimestamp = &startTime
	buildWithNoStartTime := &buildapi.Build{}
	tests := []struct {
		name              string
		build             *buildapi.Build
		assemblyStartTime *metav1.Time
		expected          *buildUpdate
	}{
		{
			name:              "build with start time",
			build:             buildWithStartTime,
			assemblyStartTime: &earlierTime,
			expected: &buildUpdate{
				completionTime: &afterStartTimeBeforeNow,
				duration:       &greaterThanZeroLessThanSinceStartTime,
			},
		},
		{
			name:              "build with no start time",
			build:             buildWithNoStartTime,
			assemblyStartTime: &earlierTime,
			expected: &buildUpdate{
				startTime:      &earlierTime,
				completionTime: &afterStartTimeBeforeNow,
				duration:       &atLeastOneHour,
			},
		},
		{
			name:              "build with no start time, no assembly start time",
			build:             buildWithNoStartTime,
			assemblyStartTime: nil,
			expected: &buildUpdate{
				startTime:      &afterStartTimeBeforeNow,
				completionTime: &afterStartTimeBeforeNow,
				duration:       &zeroDuration,
			},
		},
	}

	for _, test := range tests {
		update := &buildUpdate{}
		assembly := &v1.Assembly{}
		setBuildCompletionData(test.build, assembly, update)
		// Ensure that only the fields in the expected update are set
		if test.expected.assemblyNameAnnotation == nil && (test.expected.assemblyNameAnnotation != update.assemblyNameAnnotation) {
			t.Errorf("%s: assemblyNameAnnotation should not be set", test.name)
			continue
		}
		if test.expected.phase == nil && (test.expected.phase != update.phase) {
			t.Errorf("%s: phase should not be set", test.name)
			continue
		}
		if test.expected.reason == nil && (test.expected.reason != update.reason) {
			t.Errorf("%s: reason should not be set", test.name)
			continue
		}
		if test.expected.message == nil && (test.expected.message != update.message) {
			t.Errorf("%s: message should not be set", test.name)
			continue
		}
		if test.expected.startTime == nil && (test.expected.startTime != update.startTime) {
			t.Errorf("%s: startTime should not be set", test.name)
			continue
		}
		if test.expected.completionTime == nil && (test.expected.completionTime != update.completionTime) {
			t.Errorf("%s: completionTime should not be set", test.name)
			continue
		}
		if test.expected.duration == nil && (test.expected.duration != update.duration) {
			t.Errorf("%s: duration should not be set", test.name)
			continue
		}
		if test.expected.outputRef == nil && (test.expected.outputRef != update.outputRef) {
			t.Errorf("%s: outputRef should not be set", test.name)
			continue
		}
		now := metav1.NewTime(time.Now().Add(2 * time.Second))
		if test.expected.startTime != nil {
			if update.startTime == nil {
				t.Errorf("%s: expected startTime to be set", test.name)
				continue
			}
			switch test.expected.startTime {
			case &afterStartTimeBeforeNow:
				if !update.startTime.Time.After(startTime.Time) && !update.startTime.Time.Before(now.Time) {
					t.Errorf("%s: startTime (%v) not within expected range (%v - %v)", test.name, update.startTime, startTime, now)
					continue
				}
			default:
				if !update.startTime.Time.Equal(test.expected.startTime.Time) {
					t.Errorf("%s: startTime (%v) not equal expected time (%v)", test.name, update.startTime, test.expected.startTime)
					continue
				}
			}
		}
		if test.expected.completionTime != nil {
			if update.completionTime == nil {
				t.Errorf("%s: expected completionTime to be set", test.name)
				continue
			}
			switch test.expected.completionTime {
			case &afterStartTimeBeforeNow:
				if !update.completionTime.Time.After(startTime.Time) && !update.completionTime.Time.Before(now.Time) {
					t.Errorf("%s: completionTime (%v) not within expected range (%v - %v)", test.name, update.completionTime, startTime, now)
					continue
				}
			default:
				if !update.completionTime.Time.Equal(test.expected.completionTime.Time) {
					t.Errorf("%s: completionTime (%v) not equal expected time (%v)", test.name, update.completionTime, test.expected.completionTime)
					continue
				}
			}
		}
		if test.expected.duration != nil {
			if update.duration == nil {
				t.Errorf("%s: expected duration to be set", test.name)
				continue
			}
			switch test.expected.duration {
			case &greaterThanZeroLessThanSinceStartTime:
				sinceStart := now.Rfc3339Copy().Time.Sub(startTime.Rfc3339Copy().Time)
				if !(*update.duration > 0) || !(*update.duration <= sinceStart) {
					t.Errorf("%s: duration (%v) not within expected range (%v - %v)", test.name, update.duration, 0, sinceStart)
					continue
				}
			case &atLeastOneHour:
				if !(*update.duration >= time.Hour) {
					t.Errorf("%s: duration (%v) is not at least one hour", test.name, update.duration)
					continue
				}
			default:
				if *update.duration != *test.expected.duration {
					t.Errorf("%s: duration (%v) not equal expected duration (%v)", test.name, update.duration, test.expected.duration)
					continue
				}
			}
		}
	}
}

func mockBuild(phase buildapi.BuildPhase, output buildapi.BuildOutput) *buildapi.Build {
	return &buildapi.Build{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "data-build",
			Namespace: "namespace",
			Annotations: map[string]string{
				buildapi.BuildConfigAnnotation: "test-bc",
			},
			Labels: map[string]string{
				"name": "dataBuild",
				buildapi.BuildRunPolicyLabel: string(buildapi.BuildRunPolicyParallel),
				buildapi.BuildConfigLabel:    "test-bc",
			},
		},
		Spec: buildapi.BuildSpec{
			CommonSpec: buildapi.CommonSpec{
				Source: buildapi.BuildSource{
					Git: &buildapi.GitBuildSource{
						URI: "http://my.build.com/the/build/Dockerfile",
					},
					ContextDir: "contextimage",
				},
				Output: output,
			},
		},
		Status: buildapi.BuildStatus{
			Phase: phase,
		},
	}
}

func dockerStrategy(build *buildapi.Build) *buildapi.Build {
	build.Spec.Strategy = buildapi.BuildStrategy{
		DockerStrategy: &buildapi.DockerBuildStrategy{},
	}
	return build
}

func pipelineStrategy(build *buildapi.Build) *buildapi.Build {
	build.Spec.Strategy = buildapi.BuildStrategy{
		JenkinsPipelineStrategy: &buildapi.JenkinsPipelineBuildStrategy{},
	}
	return build
}

func fakeImageClient(objects ...runtime.Object) imageclientset.Interface {
	return imagefakeclient.NewSimpleClientset(objects...)
}

func fakeBuildClient(objects ...runtime.Object) rioclientset.Interface {
	return buildfakeclient.NewSimpleClientset(objects...)
}

func fakeRioOSClientSet(objects ...runtime.Object) rioclientset.Interface {
	return rioclientsetfake.NewSimpleClientset(objects...)
}

func fakeRioOSInformers(clientSet rioclientset.Interface) rioinformers.SharedInformerFactory {
	return rioinformers.NewSharedInformerFactory(clientSet, 0)
}

type fakeBuildController struct {
	*BuildController
	rioosInformers rioinformers.SharedInformerFactory
	buildInformers rioinformers.SharedInformerFactory
	imageInformers rioinformers.SharedInformerFactory
	stopChan       chan struct{}
}

func (c *fakeBuildController) start() {
	c.rioosInformers.Start(c.stopChan)
	c.imageInformers.Start(c.stopChan)
	c.buildInformers.Start(c.stopChan)
	if !cache.WaitForCacheSync(wait.NeverStop, c.buildStoreSynced, c.assemblyStoreSynced, c.secretStoreSynced, c.imageStreamStoreSynced) {
		panic("cannot sync cache")
	}
}

func (c *fakeBuildController) stop() {
	close(c.stopChan)
}

func newFakeBuildController(buildClient rioclientset.Interface, imageClient imageclientset.Interface, rioosClient rioclientset.Interface, aranClient rioclientset.Interface) *fakeBuildController {
	if buildClient == nil {
		buildClient = fakeBuildClient()
	}
	if imageClient == nil {
		imageClient = fakeImageClient()
	}
	if rioosClient == nil {
		rioosClient = fakeRioOSClientSet()
	}
	if aranClient == nil {
		builderSA := kapi.ServiceAccount{}
		builderSA.Name = "builder"
		builderSA.Namespace = "namespace"
		aranClient = fakeRioOSClientSet(&builderSA)
	}

	rioosInformers := fakeRioOSInformers(rioosClient)
	buildInformers := rioinformers.NewSharedInformerFactory(buildClient, 0)
	imageInformers := rioinformers.NewSharedInformerFactory(imageClient, 0)
	stopChan := make(chan struct{})

	params := &BuildControllerParams{
		BuildInformer:          buildInformers.Build().V1().Builds(),
		BuildConfigInformer:    buildInformers.Build().V1().BuildConfigs(),
		ImageReferenceInformer: imageInformers.Build().V1().ImageReferences(),
		AssemblyInformer:       rioosInformers.Core().V1().Assemblys(),
		SecretInformer:         rioosInformers.Core().V1().Secrets(),
		AranClient:             aranClient,
		DockerBuildStrategy: &strategy.DockerBuildStrategy{
			Image: "test/image:latest",
			Codec: legacyscheme.Codecs.LegacyCodec(buildapi.SchemeGroupVersion),
		},
		SourceBuildStrategy: &strategy.SourceBuildStrategy{
			Image: "test/image:latest",
			Codec: legacyscheme.Codecs.LegacyCodec(buildapi.SchemeGroupVersion),
		},
		CustomBuildStrategy: &strategy.CustomBuildStrategy{
			Codec: legacyscheme.Codecs.LegacyCodec(buildapi.SchemeGroupVersion),
		},
	}
	bc := &fakeBuildController{
		BuildController: NewBuildController(params),
		stopChan:        stopChan,
		rioosInformers:  rioosInformers,
		buildInformers:  buildInformers,
		imageInformers:  imageInformers,
	}
	bc.BuildController.recorder = &record.FakeRecorder{}
	bc.start()
	return bc
}

func validateUpdate(t *testing.T, name string, expected, actual *buildUpdate) {
	if expected.assemblyNameAnnotation == nil {
		if actual.assemblyNameAnnotation != nil {
			t.Errorf("%s: assemblyNameAnnotation should be nil. Actual: %s", name, *actual.assemblyNameAnnotation)
		}
	} else {
		if actual.assemblyNameAnnotation == nil {
			t.Errorf("%s: assemblyNameAnnotation should not be nil.", name)
		} else {
			if *expected.assemblyNameAnnotation != *actual.assemblyNameAnnotation {
				t.Errorf("%s: unexpected value for assemblyNameAnnotation. Expected: %s. Actual: %s", name, *expected.assemblyNameAnnotation, *actual.assemblyNameAnnotation)
			}
		}
	}
	if expected.phase == nil {
		if actual.phase != nil {
			t.Errorf("%s: phase should be nil. Actual: %s", name, *actual.phase)
		}
	} else {
		if actual.phase == nil {
			t.Errorf("%s: phase should not be nil.", name)
		} else {
			if *expected.phase != *actual.phase {
				t.Errorf("%s: unexpected value for phase. Expected: %s. Actual: %s", name, *expected.phase, *actual.phase)
			}
		}
	}
	if expected.reason == nil {
		if actual.reason != nil {
			t.Errorf("%s: reason should be nil. Actual: %s", name, *actual.reason)
		}
	} else {
		if actual.reason == nil {
			t.Errorf("%s: reason should not be nil.", name)
		} else {
			if *expected.reason != *actual.reason {
				t.Errorf("%s: unexpected value for reason. Expected: %s. Actual: %s", name, *expected.reason, *actual.reason)
			}
		}
	}
	if expected.message == nil {
		if actual.message != nil {
			t.Errorf("%s: message should be nil. Actual: %s", name, *actual.message)
		}
	} else {
		if actual.message == nil {
			t.Errorf("%s: message should not be nil.", name)
		} else {
			if *expected.message != *actual.message {
				t.Errorf("%s: unexpected value for message. Expected: %s. Actual: %s", name, *expected.message, *actual.message)
			}
		}
	}
	if expected.startTime == nil {
		if actual.startTime != nil {
			t.Errorf("%s: startTime should be nil. Actual: %s", name, *actual.startTime)
		}
	} else {
		if actual.startTime == nil {
			t.Errorf("%s: startTime should not be nil.", name)
		} else {
			// if !(*expected.startTime).Equal(actual.startTime) {
			// 	t.Errorf("%s: unexpected value for startTime. Expected: %s. Actual: %s", name, *expected.startTime, *actual.startTime)
			// }
		}
	}
	if expected.completionTime == nil {
		if actual.completionTime != nil {
			t.Errorf("%s: completionTime should be nil. Actual: %s", name, *actual.completionTime)
		}
	} else {
		if actual.completionTime == nil {
			t.Errorf("%s: completionTime should not be nil.", name)
		} else {
			// if !(*expected.completionTime).Equal(actual.completionTime) {
			// 	t.Errorf("%s: unexpected value for completionTime. Expected: %v. Actual: %v", name, *expected.completionTime, *actual.completionTime)
			// }
		}
	}
	if expected.duration == nil {
		if actual.duration != nil {
			t.Errorf("%s: duration should be nil. Actual: %s", name, *actual.duration)
		}
	} else {
		if actual.duration == nil {
			t.Errorf("%s: duration should not be nil.", name)
		} else {
			if *expected.duration != *actual.duration {
				t.Errorf("%s: unexpected value for duration. Expected: %v. Actual: %v", name, *expected.duration, *actual.duration)
			}
		}
	}
	if expected.outputRef == nil {
		if actual.outputRef != nil {
			t.Errorf("%s: outputRef should be nil. Actual: %s", name, *actual.outputRef)
		}
	} else {
		if actual.outputRef == nil {
			t.Errorf("%s: outputRef should not be nil.", name)
		} else {
			if *expected.outputRef != *actual.outputRef {
				t.Errorf("%s: unexpected value for outputRef. Expected: %s. Actual: %s", name, *expected.outputRef, *actual.outputRef)
			}
		}
	}
}

func applyBuildPatchReaction(t *testing.T, build *buildapi.Build, buildPtr **buildapi.Build) func(action clientgotesting.Action) (bool, runtime.Object, error) {
	return func(action clientgotesting.Action) (bool, runtime.Object, error) {
		patchAction := action.(clientgotesting.PatchActionImpl)
		var err error
		(*buildPtr), err = validation.ApplyBuildPatch(build, patchAction.Patch)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
			return true, nil, nil
		}
		return true, *buildPtr, nil
	}
}

type updateBuilder struct {
	update *buildUpdate
}

func newUpdate() *updateBuilder {
	return &updateBuilder{update: &buildUpdate{}}
}

func (b *updateBuilder) phase(phase buildapi.BuildPhase) *updateBuilder {
	b.update.setPhase(phase)
	return b
}

func (b *updateBuilder) reason(reason buildapi.StatusReason) *updateBuilder {
	b.update.setReason(reason)
	return b
}

func (b *updateBuilder) message(message string) *updateBuilder {
	b.update.setMessage(message)
	return b
}

func (b *updateBuilder) startTime(startTime metav1.Time) *updateBuilder {
	b.update.setStartTime(startTime)
	return b
}

func (b *updateBuilder) completionTime(completionTime metav1.Time) *updateBuilder {
	b.update.setCompletionTime(completionTime)
	return b
}

func (b *updateBuilder) duration(duration time.Duration) *updateBuilder {
	b.update.setDuration(duration)
	return b
}

func (b *updateBuilder) outputRef(ref string) *updateBuilder {
	b.update.setOutputRef(ref)
	return b
}

func (b *updateBuilder) assemblyNameAnnotation(assemblyName string) *updateBuilder {
	b.update.setAssemblyNameAnnotation(assemblyName)
	return b
}

func (b *updateBuilder) logSnippet(message string) *updateBuilder {
	b.update.setLogSnippet(message)
	return b
}

type fakeRunPolicy struct {
	notRunnable      bool
	onCompleteCalled bool
}

func (f *fakeRunPolicy) IsRunnable(*buildapi.Build) (bool, error) {
	return !f.notRunnable, nil
}

func (f *fakeRunPolicy) OnComplete(*buildapi.Build) error {
	f.onCompleteCalled = true
	return nil
}

func (f *fakeRunPolicy) Handles(buildapi.BuildRunPolicy) bool {
	return true
}

func mockBuildAssembly(build *buildapi.Build) *v1.Assembly {
	assembly := &v1.Assembly{Status: &v1.AssemblyStatus{}, Spec: &v1.AssemblySpec{}}
	assembly.Name = buildapi.GetBuildAssemblyName(build)
	assembly.Namespace = build.Namespace
	assembly.Annotations = map[string]string{}
	assembly.Annotations[buildapi.BuildAnnotation] = build.Name
	return assembly
}

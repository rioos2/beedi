/*Copyright 2017 The Rioos Authors.*/

package docker


import (
	"reflect"
	"sort"
	"testing"
	"time"

	cadvisorapi "github.com/google/cadvisor/info/v1"
	"github.com/stretchr/testify/assert"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	riotypes "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
	"gitlab.com/rioos/beedi/pkg/credentialprovider"
	apitest "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/testing"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	containertest "gitlab.com/rioos/beedi/pkg/nodelet/runtime/testing"
)

var (
	fakeCreatedAt int64 = 1
)

func createTestRuntimeManager() (*apitest.FakeRuntimeService, *apitest.FakeImageService, *rioGenericRuntimeManager, error) {
	return customTestRuntimeManager(&credentialprovider.BasicDockerKeyring{})
}

func customTestRuntimeManager(keyring *credentialprovider.BasicDockerKeyring) (*apitest.FakeRuntimeService, *apitest.FakeImageService, *rioGenericRuntimeManager, error) {
	fakeRuntimeService := apitest.NewFakeRuntimeService()
	fakeImageService := apitest.NewFakeImageService()
	// Only an empty machineInfo is needed here, because in unit test all containers are besteffort,
	// data in machineInfo is not used. If burstable containers are used in unit test in the future,
	// we may want to set memory capacity.
	machineInfo := &cadvisorapi.MachineInfo{}
	osInterface := &containertest.FakeOS{}
	manager, err := NewFakeRioRuntimeManager(fakeRuntimeService, fakeImageService, machineInfo, osInterface, &containertest.FakeRuntimeHelper{}, keyring)
	return fakeRuntimeService, fakeImageService, manager, err
}

// sandboxTemplate is a sandbox template to create fake sandbox.
type sandboxTemplate struct {
	assembly       *v1.Assembly
	attempt   uint32
	createdAt int64
	state     runtimeapi.AssemblySandboxState
}

// containerTemplate is a container template to create fake container.
type containerTemplate struct {
	assembly            *v1.Assembly
	container      *v1.Container
	sandboxAttempt uint32
	attempt        int
	createdAt      int64
	state          runtimeapi.ContainerState
}

// makeAndSetFakeAssembly is a helper function to create and set one fake sandbox for a assembly and
// one fake container for each of its container.
func makeAndSetFakeAssembly(t *testing.T, m *rioGenericRuntimeManager, fakeRuntime *apitest.FakeRuntimeService,
	assembly *v1.Assembly) (*apitest.FakeAssemblySandbox, []*apitest.FakeContainer) {
	sandbox := makeFakeAssemblySandbox(t, m, sandboxTemplate{
		assembly:       assembly,
		createdAt: fakeCreatedAt,
		state:     runtimeapi.AssemblySandboxState_SANDBOX_READY,
	})

	var containers []*apitest.FakeContainer
	newTemplate := func(c *v1.Container) containerTemplate {
		return containerTemplate{
			assembly:       assembly,
			container: c,
			createdAt: fakeCreatedAt,
			state:     runtimeapi.ContainerState_CONTAINER_RUNNING,
		}
	}
	for i := range assembly.Spec.Containers {
		containers = append(containers, makeFakeContainer(t, m, newTemplate(&assembly.Spec.Containers[i])))
	}
	for i := range assembly.Spec.InitContainers {
		containers = append(containers, makeFakeContainer(t, m, newTemplate(&assembly.Spec.InitContainers[i])))
	}

	fakeRuntime.SetFakeSandboxes([]*apitest.FakeAssemblySandbox{sandbox})
	fakeRuntime.SetFakeContainers(containers)
	return sandbox, containers
}

// makeFakeAssemblySandbox creates a fake assembly sandbox based on a sandbox template.
func makeFakeAssemblySandbox(t *testing.T, m *rioGenericRuntimeManager, template sandboxTemplate) *apitest.FakeAssemblySandbox {
	config, err := m.generateAssemblySandboxConfig(template.assembly, template.attempt)
	assert.NoError(t, err, "generateAssemblySandboxConfig for sandbox template %+v", template)

	assemblySandboxID := apitest.BuildSandboxName(config.Metadata)
	return &apitest.FakeAssemblySandbox{
		AssemblySandboxStatus: runtimeapi.AssemblySandboxStatus{
			Id:        assemblySandboxID,
			Metadata:  config.Metadata,
			State:     template.state,
			CreatedAt: template.createdAt,
			Network: &runtimeapi.AssemblySandboxNetworkStatus{
				Ip: apitest.FakeAssemblySandboxIP,
			},
			Labels: config.Labels,
		},
	}
}

// makeFakeAssemblySandboxes creates a group of fake assembly sandboxes based on the sandbox templates.
// The function guarantees the order of the fake assembly sandboxes is the same with the templates.
func makeFakeAssemblySandboxes(t *testing.T, m *rioGenericRuntimeManager, templates []sandboxTemplate) []*apitest.FakeAssemblySandbox {
	var fakeAssemblySandboxes []*apitest.FakeAssemblySandbox
	for _, template := range templates {
		fakeAssemblySandboxes = append(fakeAssemblySandboxes, makeFakeAssemblySandbox(t, m, template))
	}
	return fakeAssemblySandboxes
}

// makeFakeContainer creates a fake container based on a container template.
func makeFakeContainer(t *testing.T, m *rioGenericRuntimeManager, template containerTemplate) *apitest.FakeContainer {
	sandboxConfig, err := m.generateAssemblySandboxConfig(template.assembly, template.sandboxAttempt)
	assert.NoError(t, err, "generateAssemblySandboxConfig for container template %+v", template)

	containerConfig, err := m.generateContainerConfig(template.container, template.assembly, template.attempt, "", template.container.Image)
	assert.NoError(t, err, "generateContainerConfig for container template %+v", template)

	assemblySandboxID := apitest.BuildSandboxName(sandboxConfig.Metadata)
	containerID := apitest.BuildContainerName(containerConfig.Metadata, assemblySandboxID)
	imageRef := containerConfig.Image.Image
	return &apitest.FakeContainer{
		ContainerStatus: runtimeapi.ContainerStatus{
			Id:          containerID,
			Metadata:    containerConfig.Metadata,
			Image:       containerConfig.Image,
			ImageRef:    imageRef,
			CreatedAt:   template.createdAt,
			State:       template.state,
			Labels:      containerConfig.Labels,
			Annotations: containerConfig.Annotations,
		},
		SandboxID: assemblySandboxID,
	}
}

// makeFakeContainers creates a group of fake containers based on the container templates.
// The function guarantees the order of the fake containers is the same with the templates.
func makeFakeContainers(t *testing.T, m *rioGenericRuntimeManager, templates []containerTemplate) []*apitest.FakeContainer {
	var fakeContainers []*apitest.FakeContainer
	for _, template := range templates {
		fakeContainers = append(fakeContainers, makeFakeContainer(t, m, template))
	}
	return fakeContainers
}

// makeTestContainer creates a test api container.
func makeTestContainer(name, image string) v1.Container {
	return v1.Container{
		Name:  name,
		Image: image,
	}
}

// makeTestAssembly creates a test api assembly.
func makeTestAssembly(assemblyName, assemblyNamespace, assemblyUID string, containers []v1.Container) *v1.Assembly {
	return &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       string(assemblyUID),
			Name:      assemblyName,
			Namespace: assemblyNamespace,
		},
		Spec: v1.AssemblySpec{
			Containers: containers,
		},
	}
}

// verifyAssemblys returns true if the two assembly slices are equal.
func verifyAssemblys(a, b []*riocontainer.Assembly) bool {
	if len(a) != len(b) {
		return false
	}

	// Sort the containers within a assembly.
	for i := range a {
		sort.Sort(containersByID(a[i].Containers))
	}
	for i := range b {
		sort.Sort(containersByID(b[i].Containers))
	}

	// Sort the assemblys by UID.
	sort.Sort(assemblysByID(a))
	sort.Sort(assemblysByID(b))

	return reflect.DeepEqual(a, b)
}

func verifyFakeContainerList(fakeRuntime *apitest.FakeRuntimeService, expected []string) ([]string, bool) {
	actual := []string{}
	for _, c := range fakeRuntime.Containers {
		actual = append(actual, c.Id)
	}
	sort.Sort(sort.StringSlice(actual))
	sort.Sort(sort.StringSlice(expected))

	return actual, reflect.DeepEqual(expected, actual)
}

func TestNewRioRuntimeManager(t *testing.T) {
	_, _, _, err := createTestRuntimeManager()
	assert.NoError(t, err)
}

func TestVersion(t *testing.T) {
	_, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	version, err := m.Version()
	assert.NoError(t, err)
	assert.Equal(t, rioRuntimeAPIVersion, version.String())
}

func TestContainerRuntimeType(t *testing.T) {
	_, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	runtimeType := m.Type()
	assert.Equal(t, apitest.FakeRuntimeName, runtimeType)
}

func TestGetAssemblyStatus(t *testing.T) {
	fakeRuntime, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	containers := []v1.Container{
		{
			Name:            "foo1",
			Image:           "busybox",
			ImagePullPolicy: v1.PullIfNotPresent,
		},
		{
			Name:            "foo2",
			Image:           "busybox",
			ImagePullPolicy: v1.PullIfNotPresent,
		},
	}
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Spec: v1.AssemblySpec{
			Containers: containers,
		},
	}

	// Set fake sandbox and faked containers to fakeRuntime.
	makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)

	assemblyStatus, err := m.GetAssemblyStatus(assembly.UID, assembly.Name, assembly.Namespace)
	assert.NoError(t, err)
	assert.Equal(t, assembly.UID, assemblyStatus.ID)
	assert.Equal(t, assembly.Name, assemblyStatus.Name)
	assert.Equal(t, assembly.Namespace, assemblyStatus.Namespace)
	assert.Equal(t, apitest.FakeAssemblySandboxIP, assemblyStatus.IP)
}

func TestGetAssemblys(t *testing.T) {
	fakeRuntime, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Spec: v1.AssemblySpec{
			Containers: []v1.Container{
				{
					Name:  "foo1",
					Image: "busybox",
				},
				{
					Name:  "foo2",
					Image: "busybox",
				},
			},
		},
	}

	// Set fake sandbox and fake containers to fakeRuntime.
	fakeSandbox, fakeContainers := makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)

	// Convert the fakeContainers to riocontainer.Container
	containers := make([]*riocontainer.Container, len(fakeContainers))
	for i := range containers {
		fakeContainer := fakeContainers[i]
		c, err := m.toRioContainer(&runtimeapi.Container{
			Id:          fakeContainer.Id,
			Metadata:    fakeContainer.Metadata,
			State:       fakeContainer.State,
			Image:       fakeContainer.Image,
			ImageRef:    fakeContainer.ImageRef,
			Labels:      fakeContainer.Labels,
			Annotations: fakeContainer.Annotations,
		})
		if err != nil {
			t.Fatalf("unexpected error %v", err)
		}
		containers[i] = c
	}
	// Convert fakeSandbox to riocontainer.Container
	sandbox, err := m.sandboxToRioContainer(&runtimeapi.AssemblySandbox{
		Id:          fakeSandbox.Id,
		Metadata:    fakeSandbox.Metadata,
		State:       fakeSandbox.State,
		CreatedAt:   fakeSandbox.CreatedAt,
		Labels:      fakeSandbox.Labels,
		Annotations: fakeSandbox.Annotations,
	})
	if err != nil {
		t.Fatalf("unexpected error %v", err)
	}

	expected := []*riocontainer.Assembly{
		{
			ID:         riostring("12345678"),
			Name:       "foo",
			Namespace:  "new",
			Containers: []*riocontainer.Container{containers[0], containers[1]},
			Sandboxes:  []*riocontainer.Container{sandbox},
		},
	}

	actual, err := m.GetAssemblys(false)
	assert.NoError(t, err)

	if !verifyAssemblys(expected, actual) {
		t.Errorf("expected %q, got %q", expected, actual)
	}
}

func TestGetAssemblyInstanceID(t *testing.T) {
	fakeRuntime, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Spec: v1.AssemblySpec{
			Containers: []v1.Container{
				{
					Name:  "foo1",
					Image: "busybox",
				},
				{
					Name:  "foo2",
					Image: "busybox",
				},
			},
		},
	}
	// Set fake sandbox and fake containers to fakeRuntime.
	fakeSandbox, _ := makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)

	// Convert fakeSandbox to riocontainer.Container
	sandbox, err := m.sandboxToRioContainer(&runtimeapi.AssemblySandbox{
		Id:        fakeSandbox.Id,
		Metadata:  fakeSandbox.Metadata,
		State:     fakeSandbox.State,
		CreatedAt: fakeSandbox.CreatedAt,
		Labels:    fakeSandbox.Labels,
	})
	assert.NoError(t, err)

	expectedAssembly := &riocontainer.Assembly{
		ID:         assembly.UID,
		Name:       assembly.Name,
		Namespace:  assembly.Namespace,
		Containers: []*riocontainer.Container{},
		Sandboxes:  []*riocontainer.Container{sandbox},
	}
	actual, err := m.GetAssemblyInstanceID(expectedAssembly)
	assert.Equal(t, fakeSandbox.Id, actual.ID)
}

func TestGetNetNS(t *testing.T) {
	fakeRuntime, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Spec: v1.AssemblySpec{
			Containers: []v1.Container{
				{
					Name:  "foo1",
					Image: "busybox",
				},
				{
					Name:  "foo2",
					Image: "busybox",
				},
			},
		},
	}

	// Set fake sandbox and fake containers to fakeRuntime.
	sandbox, _ := makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)

	actual, err := m.GetNetNS(riocontainer.InstanceID{ID: sandbox.Id})
	assert.Equal(t, "", actual)
	assert.Equal(t, "not supported", err.Error())
}

func TestKillAssembly(t *testing.T) {
	fakeRuntime, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Spec: v1.AssemblySpec{
			Containers: []v1.Container{
				{
					Name:  "foo1",
					Image: "busybox",
				},
				{
					Name:  "foo2",
					Image: "busybox",
				},
			},
		},
	}

	// Set fake sandbox and fake containers to fakeRuntime.
	fakeSandbox, fakeContainers := makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)

	// Convert the fakeContainers to riocontainer.Container
	containers := make([]*riocontainer.Container, len(fakeContainers))
	for i := range containers {
		fakeContainer := fakeContainers[i]
		c, err := m.toRioContainer(&runtimeapi.Container{
			Id:       fakeContainer.Id,
			Metadata: fakeContainer.Metadata,
			State:    fakeContainer.State,
			Image:    fakeContainer.Image,
			ImageRef: fakeContainer.ImageRef,
			Labels:   fakeContainer.Labels,
		})
		if err != nil {
			t.Fatalf("unexpected error %v", err)
		}
		containers[i] = c
	}
	runningAssembly := riocontainer.Assembly{
		ID:         assembly.UID,
		Name:       assembly.Name,
		Namespace:  assembly.Namespace,
		Containers: []*riocontainer.Container{containers[0], containers[1]},
		Sandboxes: []*riocontainer.Container{
			{
				ID: riocontainer.InstanceID{
					ID:   fakeSandbox.Id,
					Type: apitest.FakeRuntimeName,
				},
			},
		},
	}

	err = m.KillAssembly(assembly, runningAssembly, nil)
	assert.NoError(t, err)
	assert.Equal(t, 2, len(fakeRuntime.Containers))
	assert.Equal(t, 1, len(fakeRuntime.Sandboxes))
	for _, sandbox := range fakeRuntime.Sandboxes {
		assert.Equal(t, runtimeapi.AssemblySandboxState_SANDBOX_NOTREADY, sandbox.State)
	}
	for _, c := range fakeRuntime.Containers {
		assert.Equal(t, runtimeapi.ContainerState_CONTAINER_EXITED, c.State)
	}
}

func TestSyncAssembly(t *testing.T) {
	fakeRuntime, fakeImage, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	containers := []v1.Container{
		{
			Name:            "foo1",
			Image:           "busybox",
			ImagePullPolicy: v1.PullIfNotPresent,
		},
		{
			Name:            "foo2",
			Image:           "alpine",
			ImagePullPolicy: v1.PullIfNotPresent,
		},
	}
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Spec: v1.AssemblySpec{
			Containers: containers,
		},
	}

	backOff := flowcontrol.NewBackOff(time.Second, time.Minute)
	result := m.SyncAssembly(assembly, v1.AssemblyStatus{}, &riocontainer.AssemblyStatus{}, []v1.Secret{}, backOff)
	assert.NoError(t, result.Error())
	assert.Equal(t, 2, len(fakeRuntime.Containers))
	assert.Equal(t, 2, len(fakeImage.Images))
	assert.Equal(t, 1, len(fakeRuntime.Sandboxes))
	for _, sandbox := range fakeRuntime.Sandboxes {
		assert.Equal(t, runtimeapi.AssemblySandboxState_SANDBOX_READY, sandbox.State)
	}
	for _, c := range fakeRuntime.Containers {
		assert.Equal(t, runtimeapi.ContainerState_CONTAINER_RUNNING, c.State)
	}
}

func TestPruneInitContainers(t *testing.T) {
	fakeRuntime, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	init1 := makeTestContainer("init1", "busybox")
	init2 := makeTestContainer("init2", "busybox")
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Spec: v1.AssemblySpec{
			InitContainers: []v1.Container{init1, init2},
		},
	}

	templates := []containerTemplate{
		{assembly: assembly, container: &init1, attempt: 2, createdAt: 2, state: runtimeapi.ContainerState_CONTAINER_EXITED},
		{assembly: assembly, container: &init1, attempt: 1, createdAt: 1, state: runtimeapi.ContainerState_CONTAINER_EXITED},
		{assembly: assembly, container: &init2, attempt: 1, createdAt: 1, state: runtimeapi.ContainerState_CONTAINER_EXITED},
		{assembly: assembly, container: &init2, attempt: 0, createdAt: 0, state: runtimeapi.ContainerState_CONTAINER_EXITED},
		{assembly: assembly, container: &init1, attempt: 0, createdAt: 0, state: runtimeapi.ContainerState_CONTAINER_EXITED},
	}
	fakes := makeFakeContainers(t, m, templates)
	fakeRuntime.SetFakeContainers(fakes)
	assemblyStatus, err := m.GetAssemblyStatus(assembly.UID, assembly.Name, assembly.Namespace)
	assert.NoError(t, err)

	keep := map[riocontainer.InstanceID]int{}
	m.pruneInitContainersBeforeStart(assembly, assemblyStatus, keep)
	expectedContainers := []string{fakes[0].Id, fakes[2].Id}
	if actual, ok := verifyFakeContainerList(fakeRuntime, expectedContainers); !ok {
		t.Errorf("expected %q, got %q", expectedContainers, actual)
	}
}

func TestSyncAssemblyWithInitContainers(t *testing.T) {
	fakeRuntime, _, m, err := createTestRuntimeManager()
	assert.NoError(t, err)

	initContainers := []v1.Container{
		{
			Name:            "init1",
			Image:           "init",
			ImagePullPolicy: v1.PullIfNotPresent,
		},
	}
	containers := []v1.Container{
		{
			Name:            "foo1",
			Image:           "busybox",
			ImagePullPolicy: v1.PullIfNotPresent,
		},
		{
			Name:            "foo2",
			Image:           "alpine",
			ImagePullPolicy: v1.PullIfNotPresent,
		},
	}
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Spec: v1.AssemblySpec{
			Containers:     containers,
			InitContainers: initContainers,
		},
	}

	// buildInstanceID is an internal helper function to build container id from api assembly
	// and container with default attempt number 0.
	buildInstanceID := func(assembly *v1.Assembly, container v1.Container) string {
		uid := string(assembly.UID)
		sandboxID := apitest.BuildSandboxName(&runtimeapi.AssemblySandboxMetadata{
			Name:      assembly.Name,
			Uid:       uid,
			Namespace: assembly.Namespace,
		})
		return apitest.BuildContainerName(&runtimeapi.ContainerMetadata{Name: container.Name}, sandboxID)
	}

	backOff := flowcontrol.NewBackOff(time.Second, time.Minute)

	// 1. should only create the init container.
	assemblyStatus, err := m.GetAssemblyStatus(assembly.UID, assembly.Name, assembly.Namespace)
	assert.NoError(t, err)
	result := m.SyncAssembly(assembly, v1.AssemblyStatus{}, assemblyStatus, []v1.Secret{}, backOff)
	assert.NoError(t, result.Error())
	assert.Equal(t, 1, len(fakeRuntime.Containers))
	initInstanceID := buildInstanceID(assembly, initContainers[0])
	expectedContainers := []string{initInstanceID}
	if actual, ok := verifyFakeContainerList(fakeRuntime, expectedContainers); !ok {
		t.Errorf("expected %q, got %q", expectedContainers, actual)
	}

	// 2. should not create app container because init container is still running.
	assemblyStatus, err = m.GetAssemblyStatus(assembly.UID, assembly.Name, assembly.Namespace)
	assert.NoError(t, err)
	result = m.SyncAssembly(assembly, v1.AssemblyStatus{}, assemblyStatus, []v1.Secret{}, backOff)
	assert.NoError(t, result.Error())
	assert.Equal(t, 1, len(fakeRuntime.Containers))
	expectedContainers = []string{initInstanceID}
	if actual, ok := verifyFakeContainerList(fakeRuntime, expectedContainers); !ok {
		t.Errorf("expected %q, got %q", expectedContainers, actual)
	}

	// 3. should create all app containers because init container finished.
	fakeRuntime.StopContainer(initInstanceID, 0)
	assemblyStatus, err = m.GetAssemblyStatus(assembly.UID, assembly.Name, assembly.Namespace)
	assert.NoError(t, err)
	result = m.SyncAssembly(assembly, v1.AssemblyStatus{}, assemblyStatus, []v1.Secret{}, backOff)
	assert.NoError(t, result.Error())
	assert.Equal(t, 3, len(fakeRuntime.Containers))
	expectedContainers = []string{initInstanceID, buildInstanceID(assembly, containers[0]),
		buildInstanceID(assembly, containers[1])}
	if actual, ok := verifyFakeContainerList(fakeRuntime, expectedContainers); !ok {
		t.Errorf("expected %q, got %q", expectedContainers, actual)
	}
}

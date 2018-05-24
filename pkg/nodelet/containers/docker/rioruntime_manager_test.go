/*Copyright (c) 2018 Rio Advancement Inc.*/

package docker

import (
	"fmt"
	"reflect"
	"sort"
	"testing"

	cadvisorapi "github.com/google/cadvisor/info/v1"
	"github.com/stretchr/testify/assert"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/credentialprovider"
	apitest "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/testing"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/converters"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	containertest "gitlab.com/rioos/beedi/pkg/nodelet/runtime/testing"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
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
	assembly  *v1.Assembly
	attempt   uint32
	createdAt int64
	state     runtimeapi.PodSandboxState
}

// containerTemplate is a container template to create fake container.
type containerTemplate struct {
	assembly       *v1.Assembly
	container      *v1.Container
	sandboxAttempt uint32
	attempt        int
	createdAt      int64
	state          runtimeapi.ContainerState
}

func assemblyTestData() *v1.Assembly {
	assembly := &v1.Assembly{
		Id: "98765432101",
		ObjectMeta: metav1.ObjectMeta{
			UID:  "12345678",
			Name: "cool-base-76391.rioosbox.com",
		},
		Spec: &v1.AssemblySpec{
			AssemblyFactory: &v1.AssemblyFactory{
				ObjectMeta: metav1.ObjectMeta{
					UID:  "98574748596",
					Name: "cool-base-7639.rioosbox.com",
				},
				Replicas: 1,
				Secret: v1.Secret{
					Id: "98565674455445",
				},
				Spec: &v1.AssemblyFactorySpec{
					Plan: &v1.PlanFactory{
						ObjectMeta: metav1.ObjectMeta{
							Name: "alpine",
						},
						Version:  "latest",
						Category: "container",
					},
				},
				Resources: map[string]string{"compute_type": "cpu",
					"cpu":          "1",
					"memory":       "1 GiB",
					"private_ipv4": "true",
					"storage":      "3 GiB",
					"storage_type": "hdd"},
			},
			Endpoints: v1.Endpoints{
				Subsets: v1.EndpointSubset{
					Addresses: []v1.EndpointAddress{
						{
							IP: "192.168.192.168",
						},
					},
					EndpointPorts: []v1.EndpointPort{},
				},
			},
		},
		Status: &v1.AssemblyStatus{
			Phase: "pending",
		},
	}
	return assembly
}
func TestCreateContainer(t *testing.T) {
	fakeRuntime, fakeImage, m, err := createTestRuntimeManager()
	network := []riocontainer.Network{}
	config := &riocontainer.ContainerConfig{}
	assert.NoError(t, err)
	assembly := assemblyTestData()
	image := []string{"alpinee"}
	fakeImage.SetFakeImages(image)
	config = converters.NewContainer().ConvertAssemblyToContainer(assembly, network, assembly.Spec.AssemblyFactory.Spec.Plan.Name)
	result, err := m.CreateContainer(config)
	if err != nil {
		fmt.Printf("Failed to create container err : %v", err)
	}
	assert.NoError(t, err)
	assert.Equal(t, 1, len(fakeRuntime.Containers))
	assert.Equal(t, 1, len(fakeImage.Images))
	assert.Equal(t, 0, len(fakeRuntime.Sandboxes))
	fmt.Printf("Container Id %s \n", result)
	// for _, sandbox := range fakeRuntime.Sandboxes {
	// 	assert.Equal(t, runtimeapi.PodSandboxState_SANDBOX_READY, sandbox.State)
	// }
	for _, c := range fakeRuntime.Containers {
		assert.Equal(t, runtimeapi.ContainerState_CONTAINER_RUNNING, c.State)
	}
}

func TestCreateContainerWithInvalidImage(t *testing.T) {
	fakeRuntime, fakeImage, m, err := createTestRuntimeManager()
	network := []riocontainer.Network{}
	config := &riocontainer.ContainerConfig{}
	assert.NoError(t, err)
	assembly := assemblyTestData()
	config = converters.NewContainer().ConvertAssemblyToContainer(assembly, network, "alpine")
	result, err := m.CreateContainer(config)
	if err != nil {
		fmt.Printf("Failed to create container err : %v", err)
	}
	assert.NoError(t, err)
	assert.Equal(t, 1, len(fakeRuntime.Containers))
	assert.Equal(t, 0, len(fakeImage.Images))
	assert.Equal(t, 0, len(fakeRuntime.Sandboxes))
	fmt.Printf("Container Id %s \n", result)

	for _, c := range fakeRuntime.Containers {
		assert.Equal(t, runtimeapi.ContainerState_CONTAINER_RUNNING, c.State)
	}
}

func TestNewRioRuntimeManager(t *testing.T) {
	_, _, _, err := createTestRuntimeManager()
	assert.NoError(t, err)
}

// verifyAssemblys returns true if the two assembly slices are equal.
func verifyAssemblys(a, b *v1.Assembly) bool {
	if a.Id == b.Id {
		return true
	}
	return reflect.DeepEqual(a, b)
}

func TestGetAssemblyStatus(t *testing.T) {
	fakeRuntime, _, m, err := createTestRuntimeManager()
	var ipaddress string
	assert.NoError(t, err)

	assembly := assemblyTestData()
	// Set fake sandbox and faked containers to fakeRuntime.
	makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)
	assemblyStatus, err := m.GetAssemblyStatus(assembly.Id, assembly.Name, assembly.Namespace)
	assert.NoError(t, err)

	for _, address := range assembly.Spec.Endpoints.Subsets.Addresses {
		ipaddress = address.IP
	}
	assert.Equal(t, assembly.Id, assemblyStatus.ID)
	assert.Equal(t, assembly.Name, assemblyStatus.Name)
	assert.Equal(t, apitest.FakePodSandboxIP, ipaddress)
}

// func TestGetAssemblys(t *testing.T) {
// 	fakeRuntime, _, m, err := createTestRuntimeManager()
// 	assert.NoError(t, err)
//
// 	assembly := assemblyTestData()
// 	// Set fake sandbox and fake containers to fakeRuntime.
// 	fakeContainers := makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)
//
// 	// Convert the fakeContainers to riocontainer.Container
// 	containers := make([]*riocontainer.Instance, len(fakeContainers))
// 	for i := range containers {
// 		fakeContainer := fakeContainers[i]
// 		c, err := m.toRioContainer(&runtimeapi.Container{
// 			Id:          fakeContainer.Id,
// 			Metadata:    fakeContainer.Metadata,
// 			State:       fakeContainer.State,
// 			Image:       fakeContainer.Image,
// 			ImageRef:    fakeContainer.ImageRef,
// 			Labels:      fakeContainer.Labels,
// 			Annotations: fakeContainer.Annotations,
// 		})
// 		if err != nil {
// 			t.Fatalf("unexpected error %v", err)
// 		}
// 		containers[i] = c
// 	}
// 	// Convert fakeSandbox to riocontainer.Container
// 	// sandbox, err := m.sandboxToRioContainer(&runtimeapi.PodSandbox{
// 	// 	Id:          fakeSandbox.Id,
// 	// 	Metadata:    fakeSandbox.Metadata,
// 	// 	State:       fakeSandbox.State,
// 	// 	CreatedAt:   fakeSandbox.CreatedAt,
// 	// 	Labels:      fakeSandbox.Labels,
// 	// 	Annotations: fakeSandbox.Annotations,
// 	// })
// 	if err != nil {
// 		t.Fatalf("unexpected error %v", err)
// 	}
//
// 	expected := assemblyTestData()
//
// 	actual, err := m.GetAssemblys(false)
// 	assert.NoError(t, err)
//
// 	if !verifyAssemblys(expected, actual) {
// 		t.Errorf("expected %q, got %q", expected, actual)
// 	}
// }

// makeAndSetFakeAssembly is a helper function to create and set one fake sandbox for a assembly and
// one fake container for each of its container.
func makeAndSetFakeAssembly(t *testing.T, m *rioGenericRuntimeManager, fakeRuntime *apitest.FakeRuntimeService,
	assembly *v1.Assembly) []*apitest.FakeContainer {
	// sandbox := makeFakeAssemblySandbox(t, m, sandboxTemplate{
	// 	assembly:  assembly,
	// 	createdAt: fakeCreatedAt,
	// 	state:     runtimeapi.PodSandboxState_SANDBOX_READY,
	// })

	var containers []*apitest.FakeContainer
	// newTemplate := func(c *v1.Container) containerTemplate {
	// 	return containerTemplate{
	// 		assembly:  assembly,
	// 		container: c,
	// 		createdAt: fakeCreatedAt,
	// 		state:     runtimeapi.ContainerState_CONTAINER_RUNNING,
	// 	}
	// }
	// for i := range assembly.Spec.Containers {
	// 	containers = append(containers, makeFakeContainer(t, m, newTemplate(&assembly.Spec.Containers[i])))
	// }
	// for i := range assembly.Spec.InitContainers {
	// 	containers = append(containers, makeFakeContainer(t, m, newTemplate(&assembly.Spec.InitContainers[i])))
	// }

	// fakeRuntime.SetFakeSandboxes([]*apitest.FakePodSandbox{sandbox})
	// fakeRuntime.SetFakeContainers(containers)
	return containers
}

// func TestGetAssemblyInstanceID(t *testing.T) {
// 	fakeRuntime, _, m, err := createTestRuntimeManager()
// 	assert.NoError(t, err)
//
// 	assembly := assemblyTestData()
// 	// Set fake sandbox and fake containers to fakeRuntime.
// 	fakeSandbox := makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)
//
// 	// Convert fakeSandbox to riocontainer.Container
// 	sandbox, err := m.sandboxToRioContainer(&runtimeapi.PodSandbox{
// 		Id:        fakeSandbox.Id,
// 		Metadata:  fakeSandbox.Metadata,
// 		State:     fakeSandbox.State,
// 		CreatedAt: fakeSandbox.CreatedAt,
// 		Labels:    fakeSandbox.Labels,
// 	})
// 	assert.NoError(t, err)
//
// 	expectedAssembly := &riocontainer.Assembly{
// 		ID:         assembly.Id,
// 		Name:       assembly.Name,
// 		Containers: []*riocontainer.Instance{},
// 		Sandboxes:  []*riocontainer.Instance{sandbox},
// 	}
// 	actual, err := m.GetAssemblyInstanceID(expectedAssembly)
// 	assert.Equal(t, fakeSandbox.Id, actual.ID)
// }

// makeFakeAssemblySandbox creates a fake assembly sandbox based on a sandbox template.
// func makeFakeAssemblySandbox(t *testing.T, m *rioGenericRuntimeManager, template sandboxTemplate) *apitest.FakePodSandbox {
// 	config, err := m.generateSandboxConfig(template.assembly, template.attempt)
// 	assert.NoError(t, err, "generateSandboxConfig for sandbox template %+v", template)
//
// 	assemblySandboxID := apitest.BuildSandboxName(config.Metadata)
// 	return &apitest.FakePodSandbox{
// 		PodSandboxStatus: runtimeapi.PodSandboxStatus{
// 			Id:        assemblySandboxID,
// 			Metadata:  config.Metadata,
// 			State:     template.state,
// 			CreatedAt: template.createdAt,
// 			Network: &runtimeapi.PodSandboxNetworkStatus{
// 				Ip: apitest.FakePodSandboxIP,
// 			},
// 			Labels: config.Labels,
// 		},
// 	}
// }

// makeFakeAssemblySandboxes creates a group of fake assembly sandboxes based on the sandbox templates.
// The function guarantees the order of the fake assembly sandboxes is the same with the templates.
// func makeFakeAssemblySandboxes(t *testing.T, m *rioGenericRuntimeManager, templates []sandboxTemplate) []*apitest.FakePodSandbox {
// 	var fakeAssemblySandboxes []*apitest.FakePodSandbox
// 	for _, template := range templates {
// 		fakeAssemblySandboxes = append(fakeAssemblySandboxes, makeFakeAssemblySandbox(t, m, template))
// 	}
// 	return fakeAssemblySandboxes
// }

// makeFakeContainer creates a fake container based on a container template.
// func makeFakeContainer(t *testing.T, m *rioGenericRuntimeManager, template containerTemplate) *apitest.FakeContainer {
// sandboxConfig, err := m.generateSandboxConfig(template.assembly, template.sandboxAttempt)
// assert.NoError(t, err, "generateSandboxConfig for container template %+v", template)

// containerConfig, err := m.generateContainerConfig(template.Container, template.assembly, template.attempt, "", template.container.Image)
// assert.NoError(t, err, "generateContainerConfig for container template %+v", template)

// assemblySandboxID := apitest.BuildSandboxName(sandboxConfig.Metadata)
// containerID := apitest.BuildContainerName(containerConfig.Metadata, "")
// return &apitest.FakeContainer{
// 	ContainerStatus: runtimeapi.ContainerStatus{
// 		Id:          containerID,
// 		Metadata:    containerConfig.Metadata,
// 		Image:       containerConfig.Image,
// 		CreatedAt:   template.createdAt,
// 		State:       template.state,
// 		Labels:      containerConfig.Labels,
// 		Annotations: containerConfig.Annotations,
// 	},
// SandboxID: assemblySandboxID,
// 	}
// }

// makeFakeContainers creates a group of fake containers based on the container templates.
// The function guarantees the order of the fake containers is the same with the templates.
// func makeFakeContainers(t *testing.T, m *rioGenericRuntimeManager, templates []containerTemplate) []*apitest.FakeContainer {
// 	var fakeContainers []*apitest.FakeContainer
// 	for _, template := range templates {
// 		fakeContainers = append(fakeContainers, makeFakeContainer(t, m, template))
// 	}
// 	return fakeContainers
// }

// makeTestContainer creates a test api container.
// func makeTestContainer(name, image string) v1.Container {
// 	return v1.Container{
// 		Name:  name,
// 		Image: image,
// 	}
// }

// makeTestAssembly creates a test api assembly.
// func makeTestAssembly(assemblyName, assemblyNamespace, assemblyUID string, containers []v1.Container) *v1.Assembly {
// 	return &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{
// 			UID:       string(assemblyUID),
// 			Name:      assemblyName,
// 			Namespace: assemblyNamespace,
// 		},
// 		Spec: &v1.AssemblySpec{},
// 	}
// }

func verifyFakeContainerList(fakeRuntime *apitest.FakeRuntimeService, expected []string) ([]string, bool) {
	actual := []string{}
	for _, c := range fakeRuntime.Containers {
		actual = append(actual, c.Id)
	}
	sort.Sort(sort.StringSlice(actual))
	sort.Sort(sort.StringSlice(expected))

	return actual, reflect.DeepEqual(expected, actual)
}

// func TestVersion(t *testing.T) {
// 	_, _, m, err := createTestRuntimeManager()
// 	assert.NoError(t, err)
//
// 	version, err := m.Version()
// 	assert.NoError(t, err)
// 	assert.Equal(t, rioRuntimeAPIVersion, version.String())
// }

// func TestContainerRuntimeType(t *testing.T) {
// 	_, _, m, err := createTestRuntimeManager()
// 	assert.NoError(t, err)
//
// 	runtimeType := m.Type()
// 	assert.Equal(t, apitest.FakeRuntimeName, runtimeType)
// }

// func TestGetNetNS(t *testing.T) {
// 	fakeRuntime, _, m, err := createTestRuntimeManager()
// 	assert.NoError(t, err)
//
// assembly := &v1.Assembly{
// 	ObjectMeta: metav1.ObjectMeta{
// 		UID:       "12345678",
// 		Name:      "foo",
// 		Namespace: "new",
// 	},
// 	Spec: &v1.AssemblySpec{},
// }
//
// 	// Set fake sandbox and fake containers to fakeRuntime.
// 	sandbox, _ := makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)
//
// 	actual, err := m.GetNetNS(riocontainer.InstanceID{ID: sandbox.Id})
// 	assert.Equal(t, "", actual)
// 	assert.Equal(t, "not supported", err.Error())
// }

// func TestKillAssembly(t *testing.T) {
// 	fakeRuntime, _, m, err := createTestRuntimeManager()
// 	assert.NoError(t, err)
//
// 	assembly := &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{
// 			UID:       "12345678",
// 			Name:      "foo",
// 			Namespace: "new",
// 		},
// 		Spec: &v1.AssemblySpec{},
// 	}
//
// 	// Set fake sandbox and fake containers to fakeRuntime.
// 	fakeSandbox, fakeContainers := makeAndSetFakeAssembly(t, m, fakeRuntime, assembly)
//
// 	// Convert the fakeContainers to riocontainer.Container
// 	containers := make([]*riocontainer.Instance, len(fakeContainers))
// 	for i := range containers {
// 		fakeContainer := fakeContainers[i]
// 		c, err := m.toRioContainer(&runtimeapi.Container{
// 			Id:       fakeContainer.Id,
// 			Metadata: fakeContainer.Metadata,
// 			State:    fakeContainer.State,
// 			Image:    fakeContainer.Image,
// 			ImageRef: fakeContainer.ImageRef,
// 			Labels:   fakeContainer.Labels,
// 		})
// 		if err != nil {
// 			t.Fatalf("unexpected error %v", err)
// 		}
// 		containers[i] = c
// 	}
// 	runningAssembly := riocontainer.Assembly{
// 		ID:         assembly.Id,
// 		Name:       assembly.Name,
// 		Containers: []*riocontainer.Instance{containers[0], containers[1]},
// 		Sandboxes: []*riocontainer.Instance{
// 			{
// 				ID: riocontainer.InstanceID{
// 					ID:   fakeSandbox.Id,
// 					Type: apitest.FakeRuntimeName,
// 				},
// 			},
// 		},
// 	}
//
// 	err = m.KillAssembly(assembly, runningAssembly, nil)
// 	assert.NoError(t, err)
// 	assert.Equal(t, 2, len(fakeRuntime.Containers))
// 	assert.Equal(t, 1, len(fakeRuntime.Sandboxes))
// 	for _, sandbox := range fakeRuntime.Sandboxes {
// 		assert.Equal(t, runtimeapi.PodSandboxState_SANDBOX_NOTREADY, sandbox.State)
// 	}
// 	for _, c := range fakeRuntime.Containers {
// 		assert.Equal(t, runtimeapi.ContainerState_CONTAINER_EXITED, c.State)
// 	}
// }

// func TestPruneInitContainers(t *testing.T) {
// 	fakeRuntime, _, m, err := createTestRuntimeManager()
// 	assert.NoError(t, err)
//
// 	init1 := makeTestContainer("init1", "busybox")
// 	init2 := makeTestContainer("init2", "busybox")
// 	assembly := &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{
// 			UID:       "12345678",
// 			Name:      "foo",
// 		},
// 		Spec: &v1.AssemblySpec{},
// 	}
//
// 	templates := []containerTemplate{
// 		{assembly: assembly, container: &init1, attempt: 2, createdAt: 2, state: runtimeapi.ContainerState_CONTAINER_EXITED},
// 		{assembly: assembly, container: &init1, attempt: 1, createdAt: 1, state: runtimeapi.ContainerState_CONTAINER_EXITED},
// 		{assembly: assembly, container: &init2, attempt: 1, createdAt: 1, state: runtimeapi.ContainerState_CONTAINER_EXITED},
// 		{assembly: assembly, container: &init2, attempt: 0, createdAt: 0, state: runtimeapi.ContainerState_CONTAINER_EXITED},
// 		{assembly: assembly, container: &init1, attempt: 0, createdAt: 0, state: runtimeapi.ContainerState_CONTAINER_EXITED},
// 	}
// 	fakes := makeFakeContainers(t, m, templates)
// 	fakeRuntime.SetFakeContainers(fakes)
// 	assemblyStatus, err := m.GetAssemblyStatus(assembly.Id, assembly.Name, assembly.Namespace)
// 	assert.NoError(t, err)
//
// 	keep := map[riocontainer.InstanceID]int{}
// 	m.pruneInitContainersBeforeStart(assembly, assemblyStatus, keep)
// 	expectedContainers := []string{fakes[0].Id, fakes[2].Id}
// 	if actual, ok := verifyFakeContainerList(fakeRuntime, expectedContainers); !ok {
// 		t.Errorf("expected %q, got %q", expectedContainers, actual)
// 	}
// }

// func TestSyncAssemblyWithInitContainers(t *testing.T) {
// 	fakeRuntime, _, m, err := createTestRuntimeManager()
// 	assert.NoError(t, err)
//
// 	assembly := &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{
// 			UID:       "12345678",
// 			Name:      "foo",
// 			Namespace: "new",
// 		},
// 		Spec: &v1.AssemblySpec{},
// 	}
//
// 	// buildInstanceID is an internal helper function to build container id from api assembly
// 	// and container with default attempt number 0.
// 	buildInstanceID := func(assembly *v1.Assembly, container v1.Container) string {
// 		uid := string(assembly.Id)
// 		sandboxID := apitest.BuildSandboxName(&runtimeapi.AssemblySandboxMetadata{
// 			Name:      assembly.Name,
// 			Uid:       uid,
// 			Namespace: assembly.Namespace,
// 		})
// 		return apitest.BuildContainerName(&runtimeapi.ContainerMetadata{Name: container.Name}, sandboxID)
// 	}
//
// 	backOff := flowcontrol.NewBackOff(time.Second, time.Minute)
//
// 	// 1. should only create the init container.
// 	assemblyStatus, err := m.GetAssemblyStatus(assembly.Id, assembly.Name, assembly.Namespace)
// 	assert.NoError(t, err)
// 	result := m.SyncAssembly(assembly, v1.AssemblyStatus{}, assemblyStatus, []v1.Secret{}, backOff)
// 	assert.NoError(t, result.Error())
// 	assert.Equal(t, 1, len(fakeRuntime.Containers))
// 	initInstanceID := buildInstanceID(assembly, initContainers[0])
// 	expectedContainers := []string{initInstanceID}
// 	if actual, ok := verifyFakeContainerList(fakeRuntime, expectedContainers); !ok {
// 		t.Errorf("expected %q, got %q", expectedContainers, actual)
// 	}
//
// 	// 2. should not create app container because init container is still running.
// 	assemblyStatus, err = m.GetAssemblyStatus(assembly.Id, assembly.Name, assembly.Namespace)
// 	assert.NoError(t, err)
// 	result = m.SyncAssembly(assembly, v1.AssemblyStatus{}, assemblyStatus, []v1.Secret{}, backOff)
// 	assert.NoError(t, result.Error())
// 	assert.Equal(t, 1, len(fakeRuntime.Containers))
// 	expectedContainers = []string{initInstanceID}
// 	if actual, ok := verifyFakeContainerList(fakeRuntime, expectedContainers); !ok {
// 		t.Errorf("expected %q, got %q", expectedContainers, actual)
// 	}
//
// 	// 3. should create all app containers because init container finished.
// 	fakeRuntime.StopContainer(initInstanceID, 0)
// 	assemblyStatus, err = m.GetAssemblyStatus(assembly.Id, assembly.Name, assembly.Namespace)
// 	assert.NoError(t, err)
// 	result = m.SyncAssembly(assembly, v1.AssemblyStatus{}, assemblyStatus, []v1.Secret{}, backOff)
// 	assert.NoError(t, result.Error())
// 	assert.Equal(t, 3, len(fakeRuntime.Containers))
// 	expectedContainers = []string{initInstanceID, buildInstanceID(assembly, containers[0]),
// 		buildInstanceID(assembly, containers[1])}
// 	if actual, ok := verifyFakeContainerList(fakeRuntime, expectedContainers); !ok {
// 		t.Errorf("expected %q, got %q", expectedContainers, actual)
// 	}
// }

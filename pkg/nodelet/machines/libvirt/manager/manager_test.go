/* Copyright (c) 2017 RioCorp Inc. */

package manager

/*
import (
	//"encoding/json"
	//"github.com/jonboulle/clockwork"
	//"github.com/libvirt/libvirt-go-xml"
	//riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	//"google.golang.org/grpc"
	//"io/ioutil"
	//"os"
	//"path/filepath"
	//"strconv"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/gm"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"testing"
	"time"
	//"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	recfake "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt/fake"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
)

const (
	fakeImageName         = "fake/image1"
	fakeCNIConfig         = `{"noCniForNow":true}`
	fakeUuid              = "abb67e3c-71b3-4ddd-5505-8c4215d5c4eb"
	fakeMachineName       = "machine1"
	fakeMachineAttempt    = 42
	stopMachineTimeout    = 30 * time.Second
	libvirtUri            = "qemu:///system"
	pool                  = "virtimages"
	imageDownloadProtocol = "https"
	listen                = "/run/virtlet.sock"
	rawDevices            = "loop*"
	contextdir            = "/tmp/machinecontext"
)

type machineTester struct {
	t *testing.T
	//	clock   clockwork.FakeClock
	libvirt *Virtlet
}

func getFakeAssembly() *v1.Assembly {
	return &v1.Assembly{
		Id: "841897405975633920",
		TypeMeta: metav1.TypeMeta{
			Kind:       "Assembly",
			APIVersion: "v1",
		},
		ObjectMeta:  metav1.ObjectMeta{},
		Name:        "ubuntu",
		URI:         "/v1/assemblys",
		Description: "ubuntuinstallation",
		ParentId:    "841896865799610368",
		//Origin:      "841894479400034304",
		Tags:       []string{},
		NodeName:   "",
		Urls:       map[string]string{},
		Status:     &v1.AssemblyStatus{},
		Volumes:    []v1.AssemblyVolume{},
		InstanceId: "",
		Spec:       &v1.AssemblySpec{
		&v1.AssemblyFactory{
			Id:          "841896865799610368",
			Name:        "ubuntu",
			URI:         "/v1/assemblys/assembly_factorys",
			Description: "ubuntuinstallation",
			Tags:        []string{"ubuntu"},
			Namespace:      "841894479400034304",
			Replicas:    5,
			Properties: &v1.Properties{
				Domain:       "megambox.com",
				CloudSetting: "/clouds/one",
				Region:       "chennai",
				StorageType:  "ssd",
			},
			TypeMeta: metav1.TypeMeta{
				Kind:       "AssemblyFactory",
				APIVersion: "v1",
			},
			ObjectMeta: metav1.ObjectMeta{
				Name:        "841896865799610368",
				Namespace:   "",
				UID:         "",
				CreatedAt:   "",
				ClusterName: "",
				Labels:      {},
				Annotations: {},
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:               "",
						APIVersion:         "",
						Name:               "",
						UID:                "",
						BlockOwnerDeletion: false,
					},
				},
			},
			PlanUri: "/v3/plan/ubuntu",
			Plan:    {},
			ExternalManagementResource: []string{},
			ComponentCollection: map[string]string{
				"flavor":  "/url",
				"network": "/url",
			},
			Status: &v1.AssemblyFactoryStatus{
				Phase:   "pending",
				Message: "",
				Reason:  "",
				Conditions: []v1.AssemblyFactoryCondition{
					{
						Message:            "",
						Reason:             "",
						Status:             " ",
						LastTransitionTime: " ",
						LastProbeTime:      " ",
						ConditionType:      " ",
					},
				},
			},
			OperationSettings: &v1.OperationSettings{
				Nodeselector:  "",
				Priority:      " ",
				Nodename:      " ",
				Restartpolicy: " ",
			},
			CreatedAt: "2017-11-02T13:08:38.244942+00:00",
		},
		},
		Endpoints: v1.Endpoints{},
		CreatedAt: "2017-11-02T13:09:42.638585+00:00",
	}
}


func newVirtletTester(t *testing.T, rec *fake.TopLevelRecorder) *machineTester {
	fakeAranClient := &fake.Clientset{}
	ct := &machineTester{
		t:     t,
		clock: clockwork.NewFakeClockAt(time.Date(2017, 5, 30, 20, 19, 0, 0, time.UTC)),
	}

	var err error
	tmpDir, err = ioutil.TempDir("", "virtualization-test-")
	if err != nil {
		t.Fatalf("TempDir(): %v", err)
	}

	downloader := utils.NewFakeDownloader(tmpDir)
	rec = rec
	domainConn = fake.NewFakeDomainConnection(rec.Child("domain conn"))
	storageConn = fake.NewFakeStorageConnection(rec.Child("storage"))

	metadataStore, err = metadata.NewFakeMetadataStore()
	if err != nil {
		t.Fatalf("Failed to create fake bolt client: %v", err)
	}

	imageTool, err := NewImageTool(storageConn, downloader, "default")
	if err != nil {
		t.Fatalf("Failed to create ImageTool: %v", err)
	}

	volSrc := flexvolume.CombineVMVolumeSources(
		GetRootVolume,
		ScanFlexvolumes,
		// XXX: GetNocloudVolume must go last because it
		// doesn't produce correct name for cdrom devices
		GetNocloudVolume)
	virtTool, err = NewVirtualizationTool(domainConn, storageConn, imageTool, metadataStore, "volumes", "loop*", volSrc)
	if err != nil {
		t.Fatalf("failed to create VirtualizationTool: %v", err)
	}
	virtTool.SetClock(ct.clock)
	// avoid unneeded difs in the golden master data
	virtTool.SetForceKVM(true)
	nodeletRootDir = filepath.Join(ct.tmpDir, "nodelet-root")
	virtTool.SetNodeletRootDir(ct.nodeletRootDir)

	// TODO: move image metadata store & name conversion to ImageTool
	// (i.e. methods like RemoveImage should accept image name)
	imageVolumeName, err := ImageNameToVolumeName(fakeImageName)
	if err != nil {
		t.Fatalf("Error getting volume name for image %q: %v", fakeImageName, err)
	}

	if _, err := imageTool.PullRemoteImageToVolume(fakeImageName, imageVolumeName); err != nil {
		t.Fatalf("Error pulling image %q to volume %q: %v", fakeImageName, imageVolumeName, err)
	}

	virtlet := &Libvirt{
		server:                    grpc.NewServer(),
		libvirtImageTool:          imageTool,
		libvirtVirtualizationTool: virtTool,
	}

	ct.libvirt = virtlet

	return ct
}

func getFakeCreateRequest() *runtimeapi.CreateContainerRequest {
	assembly := getFakeAssembly()
	mem := assembly.Memory()
	quantity := resource.MustParse(mem)
	memoryLimit := quantity.Value()
	in := &runtimeapi.CreateContainerRequest{
		PodSandboxId: assembly.Id,
		Config: &runtimeapi.ContainerConfig{
			Image: &runtimeapi.ImageSpec{Image: fakeImageName},
			Metadata: &runtimeapi.ContainerMetadata{
				Name: assembly.Name + assembly.Domain(),
			},
			Labels: assembly.ObjectMeta.Labels,
			Linux: &runtimeapi.LinuxContainerConfig{
				Resources: &runtimeapi.LinuxContainerResources{
					MemoryLimitInBytes: memoryLimit,
					CpuShares:          assembly.CpuShares(),
					CpuPeriod:          int64(0),
					CpuQuota:           int64(0),
				},
			},
		},
		SandboxConfig: &runtimeapi.PodSandboxConfig{
			Metadata: &runtimeapi.PodSandboxMetadata{
				Name:      assembly.Name,
				Uid:       assembly.Id,
				Namespace: assembly.Namespace,
				Attempt:   2,
			},
		},
	}
	return in
}

func (ct *machineTester) machineStatus(machineId string) *runtimeapi.ContainerStatusResponse {
	status, err := ct.libvirt.MachineStatus(&runtimeapi.ContainerStatusRequest{ContainerId: machineId})
	if err != nil {
		ct.t.Errorf("MachineStatus(): %v", err)
	}
	return status
}

func (ct *machineTester) startMachine(machineId string) {
	if _, err := ct.libvirt.StartMachine(&runtimeapi.StartContainerRequest{ContainerId: machineId}); err != nil {
		ct.t.Fatalf("StartMachine failed for machine %q: %v", machineId, err)
	}
}

func (ct *machineTester) stopContainer(machineId string) {
	if _, err := ct.libvirt.StopMachine(&runtimeapi.StopContainerRequest{ContainerId: machineId}); err != nil {
		ct.t.Fatalf("StopMachine failed for machine %q: %v", machineId, err)
	}
}

func (ct *machineTester) removeContainer(machineId string) {
	if _, err := ct.libvirt.DeleteMachine(&runtimeapi.RemoveContainerRequest{ContainerId: machineId}); err != nil {
		ct.t.Fatalf("DeleteMachine failed for machine %q: %v", machineId, err)
	}
}

func (ct *machineTester) teardown() {
	os.RemoveAll(ct.tmpDir)
}

func TestMachineLifecycle(t *testing.T) {
	ct := newVirtletTester(t, recfake.NewToplevelRecorder())
	defer ct.teardown()

	in := getFakeCreateRequest()

	createRes, err := ct.libvirt.CreateMachine(in)
	if err != nil {
		ct.t.Fatalf("Createmachine Failed: %v", err)
	}
	ct.rec.Rec("machine is created", createRes)

	machineId := createRes.ContainerId

	//ct.clock.Advance(1 * time.Second)
	ct.startContainer(machineId)

	resStatus := ct.machineStatus(machineId)
	if resStatus.status.State != runtimeapi.ContainerState_CONTAINER_RUNNING {
		t.Errorf("Bad machine state: %v instead of %v", resStatus.status.State, runtimeapi.ContainerState_CONTAINER_RUNNING)
	}
	ct.rec.Rec("machine status after the machine is started", status)

	ct.stopMachine(machineId)

	resStatus = ct.machineStatus(machineId)
	if resStatus.status.State != runtimeapi.ContainerState_CONTAINER_EXITED {
		t.Errorf("Bad machine state: %v instead of %v", resStatus.status.State, runtimeapi.ContainerState_CONTAINER_EXITED)
	}

	ct.rec.Rec("machine status after the machine is stopped", status)

	ct.removeMachine(machineId)

	gm.Verify(t, ct.rec.Content())
}
*/

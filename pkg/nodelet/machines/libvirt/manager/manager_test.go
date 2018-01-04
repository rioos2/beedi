/* Copyright (c) 2017 RioCorp Inc. */

package manager


import (
	//"encoding/json"
	"github.com/jonboulle/clockwork"
	//"github.com/libvirt/libvirt-go-xml"
	//riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// "google.golang.org/grpc"
	"io/ioutil"
	"os"
	//"path/filepath"
	//"strconv"
  rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
  // fakeclientset "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt/fake"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/gm"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"testing"
	"time"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	recfake "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt/fake"
  "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/libvirttools"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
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
	rec *recfake.TopLevelRecorder
	t *testing.T
	clock   clockwork.FakeClock
	libvirt *Libvirt
  tmpDir  string
}

func getFakeAssembly() *v1.Assembly {
	return &v1.Assembly{
		Id: "841897405975633920",
		TypeMeta: metav1.TypeMeta{
			Kind:       "Assembly",
			APIVersion: "v1",
		},
		ObjectMeta:  metav1.ObjectMeta{
      Name:        "ubuntu1.megambox.com",
      Namespace:   "rioos_system",
      CreatedAt:   "",
      ClusterName: "chennai",
      Labels:      map[string]string{},
      Annotations: map[string]string{},
      OwnerReferences: []metav1.OwnerReference{
        {
          Kind:               "AssemblyFactory",
          APIVersion:         "v1",
          Name:               "ubuntu.megambox.com",
          UID:                "841896865799610368",
          BlockOwnerDeletion: nil,
        },
      },
    },
		Status:     &v1.AssemblyStatus{},
    Metadata: map[string]string{
      "origin": "rioos_system",
    },
		Spec:       &v1.AssemblySpec{
    Volumes: []v1.Volume{},
		AssemblyFactory: &v1.AssemblyFactory{
			Id:          "841896865799610368",
			Replicas:    5,
			Resources: map[string]string{
				"storage":  "10 GiB",
				"cpu": "1",
				"memory":     "1 GiB",
				"storage_type":  "ssd",
			},
			TypeMeta: metav1.TypeMeta{
				Kind:       "AssemblyFactory",
				APIVersion: "v1",
			},
			ObjectMeta: metav1.ObjectMeta{
        Name:        "ubuntu.megambox.com",
  			Namespace:      "rioos_system",
				CreatedAt:   "",
				ClusterName: "chennai",
				Labels:      map[string]string{},
				Annotations: map[string]string{},
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:               "",
						APIVersion:         "",
						Name:               "",
						UID:                "",
						BlockOwnerDeletion: nil,
					},
				},
			},
			PlanUri: "/v3/plan/ubuntu",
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
						Type:      " ",
					},
				},
			},
		},
    Endpoints: v1.Endpoints{},
		},
	}
}


func newVirtletTester(t *testing.T, rec *recfake.TopLevelRecorder) *machineTester {
	// fakeAranClient := &fakeclientset.Clientset{}
	ct := &machineTester{
		t:     t,
		clock: clockwork.NewFakeClockAt(time.Date(2017, 5, 30, 20, 19, 0, 0, time.UTC)),
		rec: recfake.NewToplevelRecorder(),
	}

	tmpDir, err := ioutil.TempDir("", "virtualization-test-")
	if err != nil {
		t.Fatalf("TempDir(): %v", err)
	}

	downloader := utils.NewFakeDownloader(tmpDir)

	domainConn := fake.NewFakeDomainConnection(rec.Child("domain conn"))
	storageConn := fake.NewFakeStorageConnection(rec.Child("storage"))

	imageTool, err := libvirttools.NewImageTool(storageConn, downloader, pool)
	if err != nil {
		t.Fatalf("Failed to create ImageTool: %v", err)
	}



	virtTool, err := libvirttools.NewVirtualizationTool(
    	domainConn,
    	storageConn,
    	imageTool,
    	"volumes", "loop*", "/tmp/test-nodelet")
	if err != nil {
		t.Fatalf("failed to create VirtualizationTool: %v", err)
	}
	// virtTool.SetClock(ct.clock)
	// // avoid unneeded difs in the golden master data
	// virtTool.SetForceKVM(true)
	// nodeletRootDir = filepath.Join(tmpDir, "nodelet-root")
	// virtTool.SetNodeletRootDir(ct.nodeletRootDir)

	// TODO: move image metadata store & name conversion to ImageTool
	// (i.e. methods like RemoveImage should accept image name)
	// imageVolumeName, err := ImageNameToVolumeName(fakeImageName)
	// if err != nil {
	// 	t.Fatalf("Error getting volume name for image %q: %v", fakeImageName, err)
	// }
  //
	// if _, err := imageTool.PullRemoteImageToVolume(fakeImageName, imageVolumeName); err != nil {
	// 	t.Fatalf("Error pulling image %q to volume %q: %v", fakeImageName, imageVolumeName, err)
	// }

	virtlet := &Libvirt{
		// server:                    grpc.NewServer(),
		libvirtImageTool:          imageTool,
		libvirtVirtualizationTool: virtTool,
	}

	ct.libvirt = virtlet

	return ct
}

func getFakeMachineConfig() *rioruntime.MachineConfig {
	assembly := getFakeAssembly()
	in := &rioruntime.MachineConfig{
    Object: rioruntime.Object{
      DomainUUID: "8564-asdfs-werwe-xvxsd-sdfs",
      DomainName: assembly.Name,
    },
	  InstanceID: rioruntime.InstanceID{ID: "test-id"},
	}
	return in
}

func (ct *machineTester) machineStatus(machineId string) *runtimeapi.ContainerStatusResponse {
	status, err := ct.libvirt.MachineStatus(rioruntime.InstanceID{ID: machineId})
	if err != nil {
		ct.t.Errorf("MachineStatus(): %v", err)
	}
	return status
}

func (ct *machineTester) startMachine(machineId string) {
	if  err := ct.libvirt.Start(rioruntime.InstanceID{ID: machineId}); err != nil {
		ct.t.Fatalf("StartMachine failed for machine %q: %v", machineId, err)
	}
}

func (ct *machineTester) stopMachine(machineId string) {
	if  err := ct.libvirt.Stop(rioruntime.InstanceID{ID: machineId}); err != nil {
		ct.t.Fatalf("StopMachine failed for machine %q: %v", machineId, err)
	}
}

func (ct *machineTester) removeMachine(machineId string) {
	if err := ct.libvirt.DeleteMachine(&rioruntime.MachineConfig{InstanceID: rioruntime.InstanceID{ID: machineId}}); err != nil {
		ct.t.Fatalf("DeleteMachine failed for machine %q: %v", machineId, err)
	}
}

func (ct *machineTester) teardown() {
	os.RemoveAll(ct.tmpDir)
}

func TestMachineLifecycle(t *testing.T) {
	ct := newVirtletTester(t, recfake.NewToplevelRecorder())
	defer ct.teardown()

	in := getFakeMachineConfig()
	machineId, err := ct.libvirt.CreateMachine(in)
	if err != nil {
		ct.t.Fatalf("Createmachine Failed: %v", err)
	}
	ct.rec.Rec("machine is created", machineId)

	//ct.clock.Advance(1 * time.Second)
	ct.startMachine(machineId)

	resStatus := ct.machineStatus(machineId)
	if resStatus.Status.State != runtimeapi.ContainerState_CONTAINER_RUNNING {
		t.Errorf("Bad machine state: %v instead of %v", resStatus.Status.State, runtimeapi.ContainerState_CONTAINER_RUNNING)
	}
	ct.rec.Rec("machine status after the machine is started", resStatus)

	ct.stopMachine(machineId)

	resStatus = ct.machineStatus(machineId)
	if resStatus.Status.State != runtimeapi.ContainerState_CONTAINER_EXITED {
		t.Errorf("Bad machine state: %v instead of %v", resStatus.Status.State, runtimeapi.ContainerState_CONTAINER_EXITED)
	}

	ct.rec.Rec("machine status after the machine is stopped", resStatus)

	ct.removeMachine(machineId)

	gm.Verify(t, ct.rec.Content())
}

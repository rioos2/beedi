/* Copyright (c) 2017 RioCorp Inc. */

package manager

/*
import (
	"encoding/json"
	"io/ioutil"
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"

	"github.com/jonboulle/clockwork"
	"github.com/libvirt/libvirt-go-xml"
	rioapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"

	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/flexvolume"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/metadata"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt/fake"
	"gitlab.com/rioos/pkg/nodelt/machines/libvirt/tests/criapi"
	"gitlab.com/rioos/pkg/nodelt/machines/libvirt/tests/gm"
)

const (
	fakeImageName        = "fake/image1"
	fakeCNIConfig        = `{"noCniForNow":true}`
	fakeUuid             = "abb67e3c-71b3-4ddd-5505-8c4215d5c4eb"
	fakeMachineName      = "machine1"
	fakeMachineAttempt   = 42
	stopMachineTimeout   = 30 * time.Second
)


func newVirtletTester(t *testing.T, rec *fake.TopLevelRecorder) *machineTester {
	ct := &machineTester{
		t:     t,
		clock: clockwork.NewFakeClockAt(time.Date(2017, 5, 30, 20, 19, 0, 0, time.UTC)),
	}

	var err error
	ct.tmpDir, err = ioutil.TempDir("", "virtualization-test-")
	if err != nil {
		t.Fatalf("TempDir(): %v", err)
	}

	downloader := utils.NewFakeDownloader(ct.tmpDir)
	ct.rec = rec
	ct.domainConn = fake.NewFakeDomainConnection(ct.rec.Child("domain conn"))
	ct.storageConn = fake.NewFakeStorageConnection(ct.rec.Child("storage"))

	ct.metadataStore, err = metadata.NewFakeMetadataStore()
	if err != nil {
		t.Fatalf("Failed to create fake bolt client: %v", err)
	}

	imageTool, err := NewImageTool(ct.storageConn, downloader, "default")
	if err != nil {
		t.Fatalf("Failed to create ImageTool: %v", err)
	}

	volSrc := CombineVMVolumeSources(
		GetRootVolume,
		ScanFlexvolumes,
		// XXX: GetNocloudVolume must go last because it
		// doesn't produce correct name for cdrom devices
		GetNocloudVolume)
	ct.virtTool, err = NewVirtualizationTool(ct.domainConn, ct.storageConn, imageTool, ct.metadataStore, "volumes", "loop*", volSrc)
	if err != nil {
		t.Fatalf("failed to create VirtualizationTool: %v", err)
	}
	ct.virtTool.SetClock(ct.clock)
	// avoid unneeded difs in the golden master data
	ct.virtTool.SetForceKVM(true)
	ct.nodeletRootDir = filepath.Join(ct.tmpDir, "nodelet-root")
	ct.virtTool.SetNodeletRootDir(ct.nodeletRootDir)

	// TODO: move image metadata store & name conversion to ImageTool
	// (i.e. methods like RemoveImage should accept image name)
	imageVolumeName, err := ImageNameToVolumeName(fakeImageName)
	if err != nil {
		t.Fatalf("Error getting volume name for image %q: %v", fakeImageName, err)
	}

	if _, err := imageTool.PullRemoteImageToVolume(fakeImageName, imageVolumeName); err != nil {
		t.Fatalf("Error pulling image %q to volume %q: %v", fakeImageName, imageVolumeName, err)
	}

	return ct
}

func (ct *containerTester) setPodSandbox(config *rioapi.PodSandboxConfig) {
	psi, _ := metadata.NewPodSandboxInfo(config, fakeCNIConfig, rioapi.PodSandboxState_SANDBOX_READY, ct.clock)
	sandbox := ct.metadataStore.PodSandbox(config.Metadata.Uid)
	err := sandbox.Save(
		func(c *metadata.PodSandboxInfo) (*metadata.PodSandboxInfo, error) {
			return psi, nil
		},
	)
	if err != nil {
		ct.t.Fatalf("Failed to store pod sandbox: %v", err)
	}
}

func (ct *containerTester) teardown() {
	os.RemoveAll(ct.tmpDir)
}

func (ct *containerTester) createContainer(sandbox *rioapi.PodSandboxConfig, mounts []*rioapi.Mount) string {
	req := &rioapi.CreateContainerRequest{
		PodSandboxId: sandbox.Metadata.Uid,
		Config: &rioapi.ContainerConfig{
			Metadata: &rioapi.ContainerMetadata{
				Name:    fakeContainerName,
				Attempt: fakeContainerAttempt,
			},
			Image: &rioapi.ImageSpec{
				Image: fakeImageName,
			},
			Mounts:      mounts,
			Annotations: map[string]string{"foo": "bar"},
		},
		SandboxConfig: sandbox,
	}
	vmConfig, err := GetVMConfig(req)
	if err != nil {
		ct.t.Fatalf("GetVMConfig(): %v", err)
	}
	containerId, err := ct.virtTool.CreateContainer(vmConfig, "/tmp/fakenetns")
	if err != nil {
		ct.t.Fatalf("CreateContainer: %v", err)
	}
	return containerId
}

func (ct *containerTester) listContainers(filter *rioapi.ContainerFilter) []*rioapi.Container {
	containers, err := ct.virtTool.ListContainers(nil)
	if err != nil {
		ct.t.Fatalf("ListContainers() failed: %v", err)
	}
	return containers
}

func (ct *containerTester) containerStatus(containerId string) *rioapi.ContainerStatus {
	status, err := ct.virtTool.ContainerStatus(containerId)
	if err != nil {
		ct.t.Errorf("ContainerStatus(): %v", err)
	}
	return status
}

func (ct *containerTester) startContainer(containerId string) {
	if err := ct.virtTool.StartContainer(containerId); err != nil {
		ct.t.Fatalf("StartContainer failed for container %q: %v", containerId, err)
	}
}

func (ct *containerTester) stopContainer(containerId string) {
	if err := ct.virtTool.StopContainer(containerId, stopContainerTimeout); err != nil {
		ct.t.Fatalf("StopContainer failed for container %q: %v", containerId, err)
	}
}

func (ct *containerTester) removeContainer(containerId string) {
	if err := ct.virtTool.RemoveContainer(containerId); err != nil {
		ct.t.Fatalf("RemoveContainer failed for container %q: %v", containerId, err)
	}
}

func (ct *containerTester) verifyContainerRootfsExists(container *rioapi.Container) bool {
	storagePool, err := ct.storageConn.LookupStoragePoolByName("volumes")
	if err != nil {
		ct.t.Fatal("Expected to found 'volumes' storage pool but failed with: %v", err)
	}
	// TODO: this is third place where rootfs volume name is calculated
	// so there should be a func which will do it in consistent way there,
	// in virtlet_root_volumesource.go and in virtualization.go
	_, err = storagePool.LookupVolumeByName("virtlet_root_" + container.PodSandboxId)
	return err == nil
}

func TestContainerLifecycle(t *testing.T) {
	ct := newContainerTester(t, fake.NewToplevelRecorder())
	defer ct.teardown()

	sandbox := criapi.GetSandboxes(1)[0]
	ct.setPodSandbox(sandbox)

	containers := ct.listContainers(nil)
	if len(containers) != 0 {
		t.Errorf("Unexpected containers when no containers are started: %#v", containers)
	}

	containerId := ct.createContainer(sandbox, nil)

	containers = ct.listContainers(nil)
	if len(containers) != 1 {
		t.Errorf("Expected single container to be started, but got: %#v", containers)
	}
	container := containers[0]
	if container.Id != containerId {
		t.Errorf("Bad container id in response: %q instead of %q", containers[0].Id, containerId)
	}
	if container.State != rioapi.ContainerState_CONTAINER_CREATED {
		t.Errorf("Bad container state: %v instead of %v", containers[0].State, rioapi.ContainerState_CONTAINER_CREATED)
	}
	if container.Metadata.Name != fakeContainerName {
		t.Errorf("Bad container name: %q instead of %q", containers[0].Metadata.Name, fakeContainerName)
	}
	if container.Metadata.Attempt != fakeContainerAttempt {
		t.Errorf("Bad container attempt: %d instead of %d", containers[0].Metadata.Attempt, fakeContainerAttempt)
	}
	if container.Labels[riotypes.RioosContainerNameLabel] != fakeContainerName {
		t.Errorf("Bad container name label: %q instead of %q", containers[0].Labels[riotypes.RioosContainerNameLabel], fakeContainerName)
	}
	if container.Annotations["foo"] != "bar" {
		t.Errorf("Bad container annotation value: %q instead of %q", containers[0].Annotations["foo"], "bar")
	}
	ct.rec.Rec("container list after the container is created", containers)

	ct.clock.Advance(1 * time.Second)
	ct.startContainer(containerId)

	status := ct.containerStatus(containerId)
	if status.State != rioapi.ContainerState_CONTAINER_RUNNING {
		t.Errorf("Bad container state: %v instead of %v", status.State, rioapi.ContainerState_CONTAINER_RUNNING)
	}
	ct.rec.Rec("container status after the container is started", status)

	ct.stopContainer(containerId)

	status = ct.containerStatus(containerId)
	if status.State != rioapi.ContainerState_CONTAINER_EXITED {
		t.Errorf("Bad container state: %v instead of %v", status.State, rioapi.ContainerState_CONTAINER_EXITED)
	}
	if status.Metadata.Name != fakeContainerName {
		t.Errorf("Bad container name: %q instead of %q", status.Metadata.Name, fakeContainerName)
	}
	if status.Metadata.Attempt != fakeContainerAttempt {
		t.Errorf("Bad container attempt: %d instead of %d", status.Metadata.Attempt, fakeContainerAttempt)
	}
	if status.Labels[riotypes.RioosContainerNameLabel] != fakeContainerName {
		t.Errorf("Bad container name label: %q instead of %q", containers[0].Labels[riotypes.RioosContainerNameLabel], fakeContainerName)
	}
	if status.Annotations["foo"] != "bar" {
		t.Errorf("Bad container annotation value: %q instead of %q", status.Annotations["foo"], "bar")
	}
	ct.rec.Rec("container status after the container is stopped", status)

	ct.removeContainer(containerId)

	containers = ct.listContainers(nil)
	if len(containers) != 0 {
		t.Errorf("Unexpected containers when no containers are started: %#v", containers)
	}

	if ct.verifyContainerRootfsExists(container) {
		t.Errorf("Rootfs volume was not deleted for the container: %#v", container)
	}

	gm.Verify(t, ct.rec.Content())
}

func TestDomainForcedShutdown(t *testing.T) {
	ct := newContainerTester(t, fake.NewToplevelRecorder())
	defer ct.teardown()

	sandbox := criapi.GetSandboxes(1)[0]
	ct.setPodSandbox(sandbox)

	containerId := ct.createContainer(sandbox, nil)
	ct.clock.Advance(1 * time.Second)
	ct.startContainer(containerId)

	ct.domainConn.SetIgnoreShutdown(true)
	go func() {
		// record a couple of ignored shutdown attempts before container destruction
		ct.clock.BlockUntil(1)
		ct.clock.Advance(6 * time.Second)
		ct.clock.BlockUntil(1)
		ct.clock.Advance(6 * time.Second)
		ct.clock.BlockUntil(1)
		ct.clock.Advance(30 * time.Second)
	}()

	ct.rec.Rec("invoking StopContainer()", nil)
	ct.stopContainer(containerId)
	status := ct.containerStatus(containerId)
	if status.State != rioapi.ContainerState_CONTAINER_EXITED {
		t.Errorf("Bad container state: %v instead of %v", status.State, rioapi.ContainerState_CONTAINER_EXITED)
	}
	ct.rec.Rec("container status after the container is stopped", status)

	ct.rec.Rec("invoking RemoveContainer()", nil)
	ct.removeContainer(containerId)
	gm.Verify(t, ct.rec.Content())
}

func TestDomainResourceConstraints(t *testing.T) {
	cpuQuota := 25000
	cpuPeriod := 100000
	cpuShares := 100
	memoryLimit := 1234567
	cpuCount := 2

	rec := fake.NewToplevelRecorder()
	rec.AddFilter("DefineDomain")
	ct := newContainerTester(t, rec)
	defer ct.teardown()
	sandbox := criapi.GetSandboxes(1)[0]
	sandbox.Annotations = map[string]string{
		"VirtletVCPUCount": strconv.Itoa(cpuCount),
	}
	ct.setPodSandbox(sandbox)
	req := &rioapi.CreateContainerRequest{
		PodSandboxId: sandbox.Metadata.Uid,
		Config: &rioapi.ContainerConfig{
			Metadata: &rioapi.ContainerMetadata{
				Name:    fakeContainerName,
				Attempt: fakeContainerAttempt,
			},
			Image: &rioapi.ImageSpec{
				Image: fakeImageName,
			},
			Linux: &rioapi.LinuxContainerConfig{
				Resources: &rioapi.LinuxContainerResources{
					CpuQuota:           int64(cpuQuota),
					CpuPeriod:          int64(cpuPeriod),
					CpuShares:          int64(cpuShares),
					MemoryLimitInBytes: int64(memoryLimit),
				},
			},
		},
		SandboxConfig: sandbox,
	}
	vmConfig, err := GetVMConfig(req)
	if err != nil {
		t.Fatalf("GetVMConfig(): %v", err)
	}
	_, err = ct.virtTool.CreateContainer(vmConfig, "/tmp/fakenetns")
	if err != nil {
		t.Fatalf("CreateContainer: %v", err)
	}

	domain := rec.Content()[0].Data.(*libvirtxml.Domain)

	if domain.VCPU == nil {
		t.Error("vCPU is not set")
	} else if domain.VCPU.Value != cpuCount {
		t.Errorf("unexpected vCPU count value: expected %v, got %v", cpuCount, domain.VCPU.Value)
	}

	if domain.CPUTune == nil {
		t.Error("CPUTune is not set")
	} else {
		expectedQuota := int64(cpuQuota / cpuCount)
		if domain.CPUTune.Quota == nil {
			t.Error("CPU quota is not set")
		} else if domain.CPUTune.Quota.Value != expectedQuota {
			t.Errorf("unexpected CPU quota value: expected %v, got %v", expectedQuota, domain.CPUTune.Quota.Value)
		}

		if domain.CPUTune.Shares == nil {
			t.Error("CPU shares is not set")
		} else if domain.CPUTune.Shares.Value != uint(cpuShares) {
			t.Errorf("unexpected CPU shares value: expected %v, got %v", cpuShares, domain.CPUTune.Shares.Value)
		}

		if domain.CPUTune.Period == nil {
			t.Error("CPU period is not set")
		} else if domain.CPUTune.Period.Value != uint64(cpuPeriod) {
			t.Errorf("unexpected CPU period value: expected %v, got %v", cpuShares, domain.CPUTune.Period.Value)
		}
	}

	if domain.Memory == nil {
		t.Error("Memory is not set")
	} else if domain.Memory.Value != uint(memoryLimit) || domain.Memory.Unit != "b" {
		t.Errorf("unexpected memory limitvalue: expected %vb, got %v%s", memoryLimit, domain.Memory.Value, domain.Memory.Unit)
	}
}

*/
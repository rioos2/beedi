/* Copyright (c) 2018 Rio Advancement Inc. */

package libvirttools

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/golang/glog"
	"github.com/jonboulle/clockwork"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	rioapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	flexvolume "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/libvirttools/flexvolume"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
)

const (
	defaultMemory     = 1024
	defaultMemoryUnit = "MiB"
	defaultDomainType = "kvm"
	defaultEmulator   = "/usr/bin/kvm"
	noKvmDomainType   = "qemu"
	noKvmEmulator     = "/usr/bin/qemu-system-x86_64"

	domainStartCheckInterval      = 250 * time.Millisecond
	domainStartTimeout            = 10 * time.Second
	domainShutdownRetryInterval   = 5 * time.Second
	domainRebootRetryInterval     = 5 * time.Second
	domainShutdownOnRemoveTimeout = 60 * time.Second
	domainDestroyCheckInterval    = 500 * time.Millisecond
	domainDestroyTimeout          = 5 * time.Second

	defaultNodeletRootDir = "/var/lib/nodelet/assemblys"
	vmLogLocationPty      = "pty"
)

// VMVolumeSource is a function that provides `VMVolume`s for VMs
type domainFunc func(config *rioruntime.MachineConfig, libvirt *libvirtxml.Domain) error

// form network struct based on bridge type
type netInterfaceFunc func(net rioruntime.Network, uuid string) libvirtxml.DomainInterface

type domainSettings struct {
	useKvm            bool
	domainName        string
	domainUUID        string
	memory            int
	memoryUnit        string
	vcpuNum           int
	cpuShares         uint
	cpuPeriod         uint64
	cpuQuota          int64
	rootDiskFilepath  string
	netFdKey          string
	cniConfig         string
	vmLogLocation     string
	domainFuncs       []domainFunc
	netInterfaceFuncs map[string]netInterfaceFunc
}

func (ds *domainSettings) init() {
	ds.domainFuncs = []domainFunc{
		ds.setupGraphics,
		ds.setupInputsVideo,
		ds.setupInterfaces,
		ds.setupControllers,
		ds.setupOtherParams,
	}
	ds.netInterfaceFuncs = map[string]netInterfaceFunc{
		"linux":       ds.setupLinuxNetInterface,
		"openvswitch": ds.setupOVSNetInterface,
	}
}

func (ds *domainSettings) createDomain(config *rioruntime.MachineConfig) *libvirtxml.Domain {
	libDom := ds.defaultDomain()
	for _, f := range ds.domainFuncs {
		_ = f(config, libDom)
	}

	return libDom
}

func canUseKvm() bool {
	if os.Getenv("VIRTLET_DISABLE_KVM") != "" {
		glog.V(0).Infof("VIRTLET_DISABLE_KVM env var not empty, using plain qemu")
		return false
	}
	return true
}

type VirtualizationTool struct {
	domainConn   virt.VirtDomainConnection
	volumePool   virt.VirtStoragePool
	imageManager flexvolume.ImageManager
	// metadataStore  metadata.MetadataStore
	clock      clockwork.Clock
	forceKVM   bool
	contextDir string
	flexvolume *flexvolume.FlexVolume
}

// var _ flexvolume.VolumeOwner = &VirtualizationTool{}

func NewVirtualizationTool(
	domainConn virt.VirtDomainConnection,
	storageConn virt.VirtStorageConnection,
	imageManager flexvolume.ImageManager,
	volumePoolName, rawDevices, contextDir string) (*VirtualizationTool, error) {

	flexVolume, err := flexvolume.NewFlexVolume(domainConn, storageConn, imageManager, volumePoolName, rawDevices)
	if err != nil {
		return nil, err
	}

	return &VirtualizationTool{
		domainConn: domainConn,
		clock:      clockwork.NewRealClock(),
		// FIXME: nodelet's --root-dir may be something other than /var/lib/nodelet
		// Need to remove it from daemonset mounts (both dev and non-dev)
		// Use 'nsenter -t 1 -m -- tar ...' or something to grab the path
		// from root namespace
		contextDir: contextDir,
		flexvolume: flexVolume,
	}, nil
}

func (v *VirtualizationTool) SetForceKVM(forceKVM bool) {
	v.forceKVM = forceKVM
}

func (v *VirtualizationTool) SetClock(clock clockwork.Clock) {
	v.clock = clock
}

func (v *VirtualizationTool) SetNodeletRootDir(nodeletRootDir string) {
	// v.nodeletRootDir = nodeletRootDir
}

func vmLogLocation() string {
	logLocation := os.Getenv("VIRTLET_VM_LOG_LOCATION")
	if logLocation == "" {
		return vmLogLocationPty
	}
	return logLocation
}

func (v *VirtualizationTool) RemoveLibvirtSandboxLog(sandboxId string) error {
	logLocation := vmLogLocation()
	if logLocation == vmLogLocationPty {
		return nil
	}
	return os.RemoveAll(filepath.Join(logLocation, sandboxId))
}

func (v *VirtualizationTool) CreateMachine(config *rioruntime.MachineConfig, netFdKey string) (string, error) {
	// if err := config.LoadAnnotations(); err != nil {
	// 	return "", err
	// }
	if config.ParsedAnnotations == nil {
		config.ParsedAnnotations = &rioruntime.VirtletAnnotations{}
	}

	settings := domainSettings{
		domainUUID: config.DomainUUID,
		// Note: using only first 13 characters because libvirt has an issue with handling
		// long path names for qemu monitor socket
		domainName:    config.DomainName,
		netFdKey:      netFdKey,
		vmLogLocation: vmLogLocation(),
	}
	settings.init()
	// cloneName := "virtlet_root_" + settings.domainUUID
	settings.vcpuNum = config.ParsedAnnotations.VCPUCount
	settings.memory = int(config.MemoryLimitInKBytes)
	settings.cpuShares = uint(config.CpuShares)
	settings.cpuPeriod = uint64(config.CpuPeriod)
	if settings.vcpuNum == 0 {
		settings.cpuQuota = config.CpuQuota
	} else {
		settings.cpuQuota = config.CpuQuota / int64(settings.vcpuNum)
	}
	// Specified cpu bandwidth limits for domains actually are set equal per each vCPU by libvirt
	// Thus, to limit overall VM's cpu threads consumption by set value in pod definition need to perform division

	settings.memoryUnit = "KiB"
	if settings.memory == 0 {
		settings.memory = defaultMemory
		settings.memoryUnit = defaultMemoryUnit
	}

	settings.useKvm = v.forceKVM || canUseKvm()
	domainConf := settings.createDomain(config)

	if err := v.flexvolume.SetupVolumes(config, domainConf); err != nil {
		return "", err
	}

	ok := false
	defer func() {
		if ok {
			return
		}
		if err := v.removeDomain(settings.domainUUID, config, rioapi.ContainerState_CONTAINER_UNKNOWN, true); err != nil {
			glog.Warningf("Failed to remove domain %q: %v", settings.domainUUID, err)
		}
	}()

	machineAttempt := config.Attempt
	if err := v.addSerialDevicesToDomain(config.Id, config.DomainName, machineAttempt, domainConf, settings); err != nil {
		return "", err
	}

	glog.V(4).Infof("domain state response domainConf:  %#v, ", domainConf)
	// bridge := "virbr0"
	// vncPort := 5902
	// ram := "10240"
	// cpu := "1"
	if _, err := v.domainConn.DefineDomain(domainConf); err != nil {
		glog.V(4).Infof("domain define , err %v ", err)
		return "", err
	}

	domain, err := v.domainConn.LookupDomainByUUIDString(settings.domainUUID)
	if err == nil {
		// FIXME: do we really need this?
		// (this causes an GetInfo() call on the domain in case of libvirt)
		res, err := domain.State()
		glog.V(4).Infof("domain state response %#v, err %v ", res, err)
	}

	if err = domain.Create(); err != nil {
		return settings.domainUUID, fmt.Errorf("failed to create domain %q: %v", settings.domainUUID, err)
	}

	// if err == nil {
	// 	// FIXME: store rioruntime.MachineConfig + VMStatus (to be added)
	// 	err = v.metadataStore.Container(settings.domainUUID).Save(
	// 		func(_ *metadata.ContainerInfo) (*metadata.ContainerInfo, error) {
	// 			return &metadata.ContainerInfo{
	// 				SandboxID:           config.PodSandboxId,
	// 				Name:                config.Name,
	// 				CreatedAt:           v.clock.Now().UnixNano(),
	// 				Image:               config.Image,
	// 				RootImageVolumeName: cloneName,
	// 				Labels:              labels,
	// 				Annotations:         config.ContainerAnnotations,
	// 				Attempt:             config.Attempt,
	// 				State:               rioapi.ContainerState_CONTAINER_CREATED,
	// 			}, nil
	// 		})
	// }
	if err != nil {
		return "", err
	}
	ok = true
	return settings.domainUUID, nil
}

func (v *VirtualizationTool) startMachine(vmId string) error {
	domain, err := v.domainConn.LookupDomainByUUIDString(vmId)
	if err != nil {
		return fmt.Errorf("failed to look up domain %q: %v", vmId, err)
	}

	state, err := domain.State()
	if err != nil {
		return fmt.Errorf("failed to get state of the domain %q: %v", vmId, err)
	}
	if state != virt.DOMAIN_SHUTOFF {
		return fmt.Errorf("domain %q: bad state %v upon StartContainer()", vmId, state)
	}
	if err = domain.Create(); err != nil {
		return fmt.Errorf("failed to create domain %q: %v", vmId, err)
	}
	// // XXX: maybe we don't really have to wait here but I couldn't
	// // find it in libvirt docs.
	// if err = utils.WaitLoop(func() (bool, error) {
	// 	state, err := domain.State()
	// 	if err != nil {
	// 		return false, fmt.Errorf("failed to get state of the domain %q: %v", machineId, err)
	// 	}
	// 	switch state {
	// 	case virt.DOMAIN_RUNNING:
	// 		return true, nil
	// 	case virt.DOMAIN_SHUTDOWN:
	// 		return false, fmt.Errorf("unexpected shutdown for new domain %q", machineId)
	// 	case virt.DOMAIN_CRASHED:
	// 		return false, fmt.Errorf("domain %q crashed on start", machineId)
	// 	default:
	// 		return false, nil
	// 	}
	// }, domainStartCheckInterval, domainStartTimeout, v.clock); err != nil {
	// 	return err
	// }
	// return v.metadataStore.Container(machineId).Save(
	// 	func(c *metadata.ContainerInfo) (*metadata.ContainerInfo, error) {
	// 		c.State = rioapi.ContainerState_CONTAINER_RUNNING
	// 		c.StartedAt = v.clock.Now().UnixNano()
	// 		return c, nil
	// 	})

	return nil
}

func (v *VirtualizationTool) StartMachine(vmId string) error {
	if err := v.startMachine(vmId); err != nil {
		// FIXME: we do this here because nodelet may attempt new `CreateMachine()`
		// calls for this VM after failed `StartContainer()` without first removing it.
		// Better solution is perhaps moving domain setup logic to `StartContainer()`
		// and cleaning it all up upon failure, but for now we just remove the VM
		// so the next `CreateMachine()` call succeeds.
		// if rmErr := v.RemoveMachine(vmId); rmErr != nil {
		// 	return fmt.Errorf("machine start error: %v \n+ machine removal error: %v", err, rmErr)
		// }

		return err
	}

	return nil
}

func (v *VirtualizationTool) RebootMachine(machineId string, timeout time.Duration) error {
	domain, err := v.domainConn.LookupDomainByUUIDString(machineId)
	if err != nil {
		return err
	}

	// We try to shut down the VM gracefully first. This may take several attempts
	// because shutdown requests may be ignored e.g. when the VM boots.
	// If this fails, we just destroy the domain (i.e. power off the VM).
	err = utils.WaitLoop(func() (bool, error) {
		_, err := v.domainConn.LookupDomainByUUIDString(machineId)
		if err == virt.ErrDomainNotFound {
			return true, nil
		}
		if err != nil {
			return false, fmt.Errorf("failed to look up the domain %q: %v", machineId, err)
		}

		// domain.Reboot() may return libvirt.DOMAIN_REBOOT_DEFAULT
		// 'invalid operation' error if domain is already
		// shut down. But checking the state beforehand will not make the situation
		// any simpler because we'll still have a race, thus we need multiple attempts
		domainRebootErr := domain.Reboot()

		state, err := domain.State()
		if err != nil {
			return false, fmt.Errorf("failed to get state of the domain %q: %v", machineId, err)
		}

		if state == virt.DOMAIN_RUNNING {
			return true, nil
		}

		if domainRebootErr != nil {
			// The domain is not in 'DOMAIN_RUNNING' state and domain.Reboot() failed,
			// so we need to return the error that happened during Reboot()
			return false, fmt.Errorf("failed to reboot domain %q: %v", machineId, err)
		}

		return false, nil
	}, domainRebootRetryInterval, timeout, v.clock)

	return err
}

func (v *VirtualizationTool) StopMachine(machineId string, timeout time.Duration) error {
	domain, err := v.domainConn.LookupDomainByUUIDString(machineId)
	if err != nil {
		return err
	}

	// We try to shut down the VM gracefully first. This may take several attempts
	// because shutdown requests may be ignored e.g. when the VM boots.
	// If this fails, we just destroy the domain (i.e. power off the VM).
	err = utils.WaitLoop(func() (bool, error) {
		_, err := v.domainConn.LookupDomainByUUIDString(machineId)
		if err == virt.ErrDomainNotFound {
			return true, nil
		}
		if err != nil {
			return false, fmt.Errorf("failed to look up the domain %q: %v", machineId, err)
		}

		// domain.Shutdown() may return 'invalid operation' error if domain is already
		// shut down. But checking the state beforehand will not make the situation
		// any simpler because we'll still have a race, thus we need multiple attempts
		domainShutdownErr := domain.Shutdown()
		state, err := domain.State()
		if err != nil {
			return false, fmt.Errorf("failed to get state of the domain %q: %v", machineId, err)
		}

		if state == virt.DOMAIN_SHUTOFF {
			return true, nil
		}

		if domainShutdownErr != nil {
			// The domain is not in 'DOMAIN_SHUTOFF' state and domain.Shutdown() failed,
			// so we need to return the error that happened during Shutdown()
			return false, fmt.Errorf("failed to shut down domain %q: %v", machineId, err)
		}

		return false, nil
	}, domainShutdownRetryInterval, timeout, v.clock)

	// if err != nil {
	// 	glog.Warningf("Failed to shut down VM %q: %v -- trying to destroy the domain", machineId, err)
	// 	// if the domain is destroyed successfully we return no error
	// 	if err = domain.Destroy(); err != nil {
	// 		return fmt.Errorf("failed to destroy the domain: %v", err)
	// 	}
	// }
	//
	// if err == nil {
	// 	// Note: volume cleanup is done right after domain has been stopped
	// 	// due to by the time the ContainerRemove request all flexvolume
	// 	// data is already removed by nodelet's VolumeManager
	// 	return v.cleanupVolumes(config)
	// }

	return err
}

func (v *VirtualizationTool) getVMConfigFromMetadata(machineId string) (*rioruntime.MachineConfig, rioapi.ContainerState, error) {
	// machineInfo, err := v.metadataStore.Container(machineId).Retrieve()
	// if err != nil {
	// 	glog.Errorf("Error when retrieving domain %q info from metadata store: %v", machineId, err)
	// 	return nil, rioapi.ContainerState_CONTAINER_UNKNOWN, err
	// }
	// if machineInfo == nil {
	// 	// the vm is already removed
	// 	return nil, rioapi.ContainerState_CONTAINER_UNKNOWN, nil
	// }

	annotations := map[string]string{}
	// if machineInfo.SandboxID != "" {
	// 	sandbox, err := v.metadataStore.PodSandbox(machineInfo.SandboxID).Retrieve()
	// 	if err != nil {
	// 		glog.Errorf("Error when retrieving sandbox %q info from metadata store: %v", machineInfo.SandboxID, err)
	// 		return nil, rioapi.ContainerState_CONTAINER_UNKNOWN, nil
	// 	}
	// 	annotations = sandbox.Annotations
	// }

	// TODO: here we're using incomplete rioruntime.MachineConfig to tear down the volumes
	// What actually needs to be done is storing rioruntime.MachineConfig and VMStatus (to be added)
	config := &rioruntime.MachineConfig{
		// PodSandboxId:         machineInfo.SandboxID,
		// Name:                 machineInfo.Name,
		// Image:                machineInfo.Image,
		Object: rioruntime.Object{
			DomainUUID:  machineId,
			Annotations: annotations,
		},

		// Labels:      machineInfo.Labels,
	}

	// if err := config.LoadAnnotations(); err != nil {
	// 	glog.Errorf("Error when parsing annotations for domain %q : %v", machineId, err)
	// 	return nil, machineInfo.State, err
	// }
	cs := rioapi.ContainerState_CONTAINER_CREATED
	return config, cs, nil
}

// func (v *VirtualizationTool) cleanupVolumes(machineId string) error {
// 	config, _, err := v.getVMConfigFromMetadata(machineId)
//
// 	if err != nil {
// 		return err
// 	}
//
// 	if config == nil {
// 		glog.Warningf("No info found for domain %q in metadata store. Volume cleanup skipped.", machineId)
// 		return nil
// 	}
//
// 	if err := v.teardownVolumes(config); err != nil {
// 		glog.Errorf("Volume teardown failed for domain %q: %v", machineId, err)
// 		return err
//
// 	}
//
// 	return nil
// }

func (v *VirtualizationTool) removeDomain(machineId string, config *rioruntime.MachineConfig, state rioapi.ContainerState, disallowVolumesTeardownFailure bool) error {
	// Give a chance to gracefully stop domain
	// TODO: handle errors - there could be e.g. lost connection error
	domain, err := v.domainConn.LookupDomainByUUIDString(machineId)
	if err != nil && err != virt.ErrDomainNotFound {
		return err
	}

	if domain != nil {
		states, err := domain.State()
		if err != nil {
			fmt.Printf("failed to get state of the domain %q: %v", machineId, err)
			// return false, fmt.Errorf("failed to get state of the domain %q: %v", machineId, err)
		}
		if states == virt.DOMAIN_RUNNING {
			if err := domain.Destroy(); err != nil {
				return fmt.Errorf("failed to destroy the domain: %v", err)
			}
		}

		if err := domain.Undefine(); err != nil {
			return fmt.Errorf("error undefining the domain %q: %v", machineId, err)
		}

		// Wait until domain is really removed or timeout after 5 sec.
		if err := utils.WaitLoop(func() (bool, error) {
			if _, err := v.domainConn.LookupDomainByUUIDString(machineId); err == virt.ErrDomainNotFound {
				return true, nil
			} else if err != nil {
				// Unexpected error occured
				return false, fmt.Errorf("error looking up domain %q: %v", machineId, err)
			}
			return false, nil
		}, domainDestroyCheckInterval, domainDestroyTimeout, v.clock); err != nil {
			return err
		}
		return nil
	}

	// if err := v.teardownVolumes(config); err != nil {
	// 	if disallowVolumesTeardownFailure {
	// 		return err
	// 	} else {
	// 		glog.Warningf("Error during volumes teardown for machine %s: %v", machineId, err)
	// 	}
	// }

	return nil
}
func (v *VirtualizationTool) ResizeMachine(in *rioruntime.MachineConfig) error {
	var eRROR error
	machineUUID := in.InstanceID.ID
	newCPU := uint(in.CpuShares)
	newMem := uint64(in.MemoryLimitInKBytes)
	// diskSize := in.PrimaryDiskSize

	domain, err := v.domainConn.LookupDomainByUUIDString(machineUUID)
	if err != nil && err != virt.ErrDomainNotFound {
		return err
	}
	info, err := domain.GetInfo()
	if err != nil {
		return err
	}
	currentMemory := info.Memory
	currentCPU := info.NrVirtCpu
	if currentMemory != newMem {
		if err := v.setMemory(domain, newMem); err != nil {
			eRROR = fmt.Errorf("error memeory resize virtualmachine: %v", err)
		}
	}

	if currentCPU != newCPU {
		if err := v.setCPU(domain, newCPU); err != nil {
			eRROR = fmt.Errorf("%v , error resize cpu : %v", err)
		}
	}

	return eRROR
}

func (v *VirtualizationTool) setMemory(doamin virt.VirtDomain, new uint64) error {
	return doamin.SetMemory(new)
}

func (v *VirtualizationTool) setCPU(doamin virt.VirtDomain, new uint) error {
	return doamin.SetVcpus(new)
}

// RemoveContainer tries to gracefully stop domain, then forcibly removes it
// even if it's still running
// it waits up to 5 sec for doing the job by libvirt
func (v *VirtualizationTool) RemoveMachine(machineId string) error {
	config, state, err := v.getVMConfigFromMetadata(machineId)

	if err != nil {
		return err
	}

	if config == nil {
		glog.Warningf("No info found for domain %q in metadata store. Domain cleanup skipped", machineId)
		return nil
	}

	if err := v.removeDomain(machineId, config, state, state == rioapi.ContainerState_CONTAINER_CREATED ||
		state == rioapi.ContainerState_CONTAINER_RUNNING); err != nil {
		return err
	}

	return nil
}

func virtToRioState(domainState virt.DomainState, lastState rioapi.ContainerState) rioapi.ContainerState {
	var machineState rioapi.ContainerState

	switch domainState {
	case virt.DOMAIN_SHUTDOWN:
		// the domain is being shut down, but is still running
		fallthrough
	case virt.DOMAIN_RUNNING:
		machineState = rioapi.ContainerState_CONTAINER_RUNNING
	case virt.DOMAIN_PAUSED:
		if lastState == rioapi.ContainerState_CONTAINER_CREATED {
			machineState = rioapi.ContainerState_CONTAINER_CREATED
		} else {
			machineState = rioapi.ContainerState_CONTAINER_EXITED
		}
	case virt.DOMAIN_SHUTOFF:
		if lastState == rioapi.ContainerState_CONTAINER_CREATED {
			machineState = rioapi.ContainerState_CONTAINER_CREATED
		} else {
			machineState = rioapi.ContainerState_CONTAINER_EXITED
		}
	case virt.DOMAIN_CRASHED:
		machineState = rioapi.ContainerState_CONTAINER_EXITED
	case virt.DOMAIN_PMSUSPENDED:
		machineState = rioapi.ContainerState_CONTAINER_EXITED
	default:
		machineState = rioapi.ContainerState_CONTAINER_UNKNOWN
	}

	return machineState
}

// func (v *VirtualizationTool) getContainerInfo(domain virt.VirtDomain, machineId string) (*metadata.ContainerInfo, error) {
// 	// machineInfo, err := v.metadataStore.Container(machineId).Retrieve()
// 	// if err != nil {
// 	// 	return nil, err
// 	// }
// 	// if machineInfo == nil {
// 	// 	return nil, nil
// 	// }
// 	//
// 	// state, err := domain.State()
// 	// if err != nil {
// 	// 	return nil, err
// 	// }
// 	//
// 	// machineState := virtToRioState(state, machineInfo.State)
// 	// if machineInfo.State != machineState {
// 	// 	if err := v.metadataStore.Container(machineId).Save(
// 	// 		func(c *metadata.ContainerInfo) (*metadata.ContainerInfo, error) {
// 	// 			c.State = machineState
// 	// 			return c, nil
// 	// 		},
// 	// 	); err != nil {
// 	// 		return nil, err
// 	// 	}
// 	// 	machineInfo.State = machineState
// 	// }
// 	// return machineInfo, nil
// 	return nil, nil
// }

func filterContainer(machine *rioapi.Container, filter *rioapi.ContainerFilter) bool {
	if filter != nil {
		if filter.Id != "" && machine.Id != filter.Id {
			return false
		}

		if filter.PodSandboxId != "" && machine.PodSandboxId != filter.PodSandboxId {
			return false
		}

		if filter.State != nil && machine.State != filter.GetState().State {
			return false
		}
		filterSelector := filter.GetLabelSelector()
		if filterSelector != nil {
			sel := fields.SelectorFromSet(filterSelector)
			if !sel.Matches(fields.Set(machine.GetLabels())) {
				return false
			}
		}
	}
	return true
}

func (v *VirtualizationTool) getContainer(domain virt.VirtDomain) (*rioapi.Container, error) {
	machineId, err := domain.UUIDString()
	if err != nil {
		return nil, err
	}

	// machineInfo, err := v.getContainerInfo(domain, machineId)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// if machineInfo == nil {
	// 	return nil, nil
	// }

	podSandboxId := "" //machineInfo.SandboxID

	metadata := &rioapi.ContainerMetadata{
		// Name:    machineInfo.Name,
		// Attempt: machineInfo.Attempt,
	}

	image := &rioapi.ImageSpec{Image: "machineInfo.Image"}

	machine := &rioapi.Container{
		Id:           machineId,
		PodSandboxId: podSandboxId,
		Metadata:     metadata,
		Image:        image,
		// ImageRef:     machineInfo.Image,
		// State:        machineInfo.State,
		// CreatedAt:    machineInfo.CreatedAt,
		// Labels:       machineInfo.Labels,
		// Annotations:  machineInfo.Annotations,
	}
	return machine, nil
}

func (v *VirtualizationTool) ListContainers(filter *rioapi.ContainerFilter) ([]*rioapi.Container, error) {
	machines := make([]*rioapi.Container, 0)

	if filter != nil {
		if filter.Id != "" {
			// Verify if there is machine metadata
			// machineInfo, err := v.metadataStore.Container(filter.Id).Retrieve()
			// if err != nil {
			// 	return nil, err
			// }
			// if machineInfo == nil {
			// 	// There's no such machine - looks like it's already removed, so return an empty list
			// 	return machines, nil
			// }

			// Query libvirt for domain found in metadata store
			// TODO: Distinguish lack of domain from other errors
			domain, err := v.domainConn.LookupDomainByUUIDString(filter.Id)
			if err != nil {
				// There's no such domain - looks like it's already removed, so return an empty list
				return machines, nil
			}
			machine, err := v.getContainer(domain)
			if err != nil {
				return nil, err
			}

			if filter.PodSandboxId != "" && machine.PodSandboxId != filter.PodSandboxId {
				return machines, nil
			}
			if filterContainer(machine, filter) {
				machines = append(machines, machine)
			}
			return machines, nil
		} else if filter.PodSandboxId != "" {
			// domainContainers, err := v.metadataStore.ListPodContainers(filter.PodSandboxId)
			// if err != nil {
			// 	// There's no such sandbox - looks like it's already removed, so return an empty list
			// 	return machines, nil
			// }
			// for _, machineMeta := range domainContainers {
			// 	// TODO: Distinguish lack of domain from other errors
			// 	domain, err := v.domainConn.LookupDomainByUUIDString(machineMeta.GetID())
			// 	if err != nil {
			// 		// There's no such domain - looks like it's already removed, so return an empty list
			// 		return machines, nil
			// 	}
			//
			// 	// Verify if there is machine metadata
			// 	machineInfo, err := machineMeta.Retrieve()
			// 	if err != nil {
			// 		return nil, err
			// 	}
			// 	if machineInfo == nil {
			// 		// There's no such machine - looks like it's already removed, but still is mentioned in sandbox
			// 		return nil, fmt.Errorf("machine metadata not found, but it's still mentioned in sandbox %s", filter.PodSandboxId)
			// 	}
			//
			// 	machine, err := v.getContainer(domain)
			// 	if err != nil {
			// 		return nil, err
			// 	}
			// 	if filterContainer(machine, filter) {
			// 		machines = append(machines, machine)
			// 	}
			// }
			return machines, nil
		}
	}

	// Get list of all defined domains from libvirt and check each machine against remained filter settings
	domains, err := v.domainConn.ListDomains()
	if err != nil {
		return nil, err
	}
	for _, domain := range domains {
		machine, err := v.getContainer(domain)
		if err != nil {
			return nil, err
		}

		if machine == nil {
			machineId, err := domain.UUIDString()
			if err != nil {
				return nil, err
			}
			glog.V(0).Infof("Failed to find info in bolt for domain with id: %s, so just ignoring as not handled by virtlet.", machineId)
			continue
		}

		if filterContainer(machine, filter) {
			machines = append(machines, machine)
		}
	}

	return machines, nil
}

func (v *VirtualizationTool) ContainerStatus(machineId string) (*rioapi.ContainerStatus, error) {
	_, err := v.domainConn.LookupDomainByUUIDString(machineId)
	if err != nil {
		return nil, err
	}

	// machineInfo, err := v.getContainerInfo(domain, machineId)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// if machineInfo == nil {
	// 	return nil, fmt.Errorf("missing machineInfo for machineId: %s", machineId)
	// }

	image := &rioapi.ImageSpec{Image: "machineInfo.Image"}

	return &rioapi.ContainerStatus{
		Id:       machineId,
		Metadata: &rioapi.ContainerMetadata{
			// Name:    machineInfo.Name,
			// Attempt: machineInfo.Attempt,
		},
		Image: image,
		// ImageRef:    machineInfo.Image,
		// State:       machineInfo.State,
		// CreatedAt:   machineInfo.CreatedAt,
		// StartedAt:   machineInfo.StartedAt,
		// Labels:      machineInfo.Labels,
		// Annotations: machineInfo.Annotations,
	}, nil
}

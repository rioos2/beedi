/* Copyright (c) 2017 RioCorp Inc. */

package manager

import (
	"encoding/json"
	"errors"
	"fmt"
	"gitlab.com/rioos/beedi/pkg/api"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"net"
	"os"
	"syscall"
	"time"
	// cnitypes "github.com/containernetworking/cni/pkg/types"
	"github.com/davecgh/go-spew/spew"
	"github.com/golang/glog"
	// "github.com/jonboulle/clockwork"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	// "gitlab.com/rioos/beedi/pkg/nodelet/machine/cni"
	"gitlab.com/rioos/beedi/pkg/nodelet/machine/libvirttools"
	// "gitlab.com/rioos/beedi/pkg/nodelet/machine/metadata"
	// "gitlab.com/rioos/beedi/pkg/nodelet/machine/tapmanager"
	"gitlab.com/rioos/beedi/pkg/nodelet/machine/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machine/virt"
	// "gitlab.com/rioos/beedi/pkg/registry/core/rangeallocation"
	// "gitlab.com/rioos/beedi/pkg/registry/core/service/allocator"
	// "gitlab.com/rioos/beedi/pkg/registry/core/service/ipallocator"
	dcv1 "k8s.io/api/datacenter/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/flowcontrol"
	// riovirt "gitlab.com/rioos/beedi/pkg/nodelet/machine/manager"
)

const (
	runtimeAPIVersion       = "0.1.0"
	runtimeName             = "virtlet"
	runtimeVersion          = "0.1.0"
	defaultDownloadProtocol = "https"
)

type VirtletManager struct {
	server *grpc.Server
	// libvirt
	libvirtImageTool          *libvirttools.ImageTool
	libvirtVirtualizationTool *libvirttools.VirtualizationTool
	// metadata
	// metadataStore metadata.MetadataStore
	// fdManager     tapmanager.FDManager
	apiclient clientset.Interface
}

type MockRangeRegistry struct {
	getCalled bool
	item      *api.RangeAllocation
	err       error

	updateCalled bool
	updated      *api.RangeAllocation
	updateErr    error
}


func (r *MockRangeRegistry) Get() (*api.RangeAllocation, error) {
	r.getCalled = true
	return r.item, r.err
}

func (r *MockRangeRegistry) CreateOrUpdate(alloc *api.RangeAllocation) error {
	r.updateCalled = true
	r.updated = alloc
	return r.updateErr
}


type VirtletRuntime interface {
	// Status returns the status of the runtime. An error is returned if the Status
	// function itself fails, nil otherwise.
	//  // GetAssemblys returns a list of Instances grouped by assemblys. The boolean parameter
	// specifies whether the runtime returns all Instances including those already
	// exited and dead Instances (used for garbage collection).
	// GetAssemblys(all bool) ([]*Assembly, error)
	// Syncs the running assembly into the desired assembly.
	SyncAssembly(assembly *v1.Assembly /*apiAssemblyStatus v1.AssemblyStatus, assemblyStatus *AssemblyStatus,*/, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) AssemblySyncResult
	// // KillAssembly kills all the Instances of a assembly. Assembly may be nil, running assembly must not be.
	// // TODO(random-liu): Return AssemblySyncResult in KillAssembly.
	// // gracePeriodOverride if specified allows the caller to override the assembly default grace period.
	// // only hard kill paths are allowed to specify a gracePeriodOverride in the nodelet in order to not corrupt user data.
	// // it is useful when doing SIGKILL for hard eviction scenarios, or max grace period during soft eviction scenarios.
	// KillAssembly(assembly *v1.Assembly, runningAssembly Assembly, gracePeriodOverride *int64) error
	// // GetAssemblyStatus retrieves the status of the assembly, including the
	// // information of all Instances in the assembly that are visble in Runtime.
	// GetAssemblyStatus(uid types.UID, name, namespace string) (*AssemblyStatus, error)
	// // Returns the Instance ID that represents the Assembly, as passed to network
	// // plugins. For example, if the runtime uses an infra Instance, returns
	// // the infra Instance's InstanceID.
	// // TODO: Change InstanceID to a Assembly ID, see GetNetNS()
	// GetAssemblyInstanceID(*Assembly) (InstanceID, error)

	Serve(addr string) error
}

// AssemblyStatus represents the status of the assembly and its Instances.
// v1.AssemblyStatus can be derived from examining AssemblyStatus and v1.Assembly.
type AssemblyStatus struct {
	// ID of the assembly.
	ID types.UID
	// Name of the assembly.
	Name string
	// Namspace of the assembly.
	Namespace string
	// IP of the assembly.
	IP string
	// Status of Instances in the assembly.
	// InstanceStatuses []*InstanceStatus
	// Status of the assembly sandbox.
	// // Only for rioruntime now, other runtime may keep it nil.
	// SandboxStatuses []*runtimeapi.AssemblySandboxStatus
}

func NewVirtletManager(libvirtUri, poolName, downloadProtocol, rawDevices string, apiclient clientset.Interface) (VirtletRuntime, error) {
	if downloadProtocol == "" {
		downloadProtocol = defaultDownloadProtocol
	}
	downloader := utils.NewDownloader(downloadProtocol)

	conn, err := libvirttools.NewConnection(libvirtUri)
	if err != nil {
		return nil, err
	}

	libvirtImageTool, err := libvirttools.NewImageTool(conn, downloader, poolName)
	if err != nil {
		return nil, err
	}

	// metadataStore, err := metadata.NewMetadataStore(metadataPath)
	// if err != nil {
	// 	return nil, err
	// }

	// TODO: there should be easy-to-use VirtualizationTool (or at least VMVolumeSource) provider
	volSrc := libvirttools.CombineVMVolumeSources(
		libvirttools.GetRootVolume,
		libvirttools.ScanFlexvolumes,
		// XXX: GetNocloudVolume must go last because it
		// doesn't produce correct name for cdrom devices
		libvirttools.GetNocloudVolume)
	// TODO: pool name should be passed like for imageTool
	libvirtVirtualizationTool, err := libvirttools.NewVirtualizationTool(conn, conn, libvirtImageTool, "volumes", rawDevices, volSrc)
	if err != nil {
		return nil, err
	}

	if errors := libvirtVirtualizationTool.GarbageCollect(); errors != nil {
		glog.Warning("During garbage collecting encountered above errors:")
		for _, err := range errors {
			glog.Warningf("* %q", err)
		}
	}

	virtletManager := &VirtletManager{
		server:                    grpc.NewServer(),
		libvirtImageTool:          libvirtImageTool,
		libvirtVirtualizationTool: libvirtVirtualizationTool,
		// //metadataStore:             metadataStore,
		// fdManager:                 fdManager,
		apiclient: apiclient,
	}

	runtimeapi.RegisterRuntimeServiceServer(virtletManager.server, virtletManager)
	runtimeapi.RegisterImageServiceServer(virtletManager.server, virtletManager)

	return virtletManager, nil
}

func (v *VirtletManager) Serve(addr string) error {
	if err := syscall.Unlink(addr); err != nil && !os.IsNotExist(err) {
		return err
	}
	ln, err := net.Listen("unix", addr)
	if err != nil {
		return err
	}
	defer ln.Close()
	go func() {
		if err := v.server.Serve(ln); err != nil {
			glog.Errorf("failed to start grpc serve: %v", err)
			// os.Exit(1)
			return
		}
	}()

	return nil
}

func (v *VirtletManager) Stop() {
	v.server.Stop()
}

func (v *VirtletManager) Version(ctx context.Context, in *runtimeapi.VersionRequest) (*runtimeapi.VersionResponse, error) {
	vRuntimeAPIVersion := runtimeAPIVersion
	vRuntimeName := runtimeName
	vRuntimeVersion := runtimeVersion
	return &runtimeapi.VersionResponse{
		Version:           vRuntimeAPIVersion,
		RuntimeName:       vRuntimeName,
		RuntimeVersion:    vRuntimeVersion,
		RuntimeApiVersion: vRuntimeVersion,
	}, nil
}

//
// Sandboxes
//

func (v *VirtletManager) RunPodSandbox(ctx context.Context, in *runtimeapi.RunPodSandboxRequest) (*runtimeapi.RunPodSandboxResponse, error) {
	config := in.GetConfig()
	if config == nil {
		glog.Errorf("No pod sandbox config passed to RunPodSandbox")
		return nil, errors.New("no pod sandbox config passed to RunPodSandbox")
	}
	podName := "<no metadata>"
	if config.Metadata != nil {
		podName = config.Metadata.Name
	}
	if err := validatePodSandboxConfig(config); err != nil {
		glog.Errorf("Invalid pod config while creating pod sandbox for pod %s: %v", podName, err)
		return nil, err
	}
	podId := config.Metadata.Uid
	podNs := config.Metadata.Namespace

	glog.V(2).Infof("RunPodSandbox called for pod %s (%s) %s", podNs, podName, podId)
	glog.V(3).Infof("RunPodSandbox: %s", spew.Sdump(in))
	glog.V(2).Infof("Sandbox config annotations: %v", config.GetAnnotations())

	if err := validatePodSandboxConfig(config); err != nil {
		glog.Errorf("Invalid pod config while creating pod sandbox for pod %s (%s): %v", podName, podId, err)
		return nil, err
	}

	// state := runtimeapi.PodSandboxState_SANDBOX_READY
	// pnd := &tapmanager.PodNetworkDesc{
	// 	PodId:   podId,
	// 	PodNs:   podNs,
	// 	PodName: podName,
	// }
	// Mimic nodelet's method of handling nameservers.
	// As of k8s 1.5.2, nodelet doesn't use any nameserver information from CNI.
	// (TODO: recheck this for 1.6)
	// CNI is used just to configure the network namespace and CNI DNS
	// info is ignored. Instead of this, DnsConfig from PodSandboxConfig
	// is used to configure container's resolv.conf.
	if config.DnsConfig != nil {
		// pnd.DNS = &cnitypes.DNS{
		// 	Nameservers: config.DnsConfig.Servers,
		// 	Search:      config.DnsConfig.Searches,
		// 	Options:     config.DnsConfig.Options,
		// }
	}
	// netConfigBytes, err := v.fdManager.AddFD(podId, pnd)
	// if err != nil {
	// 	// this will cause nodelet to delete the pod sandbox and then retry
	// 	// its creation
	// 	state = runtimeapi.PodSandboxState_SANDBOX_NOTREADY
	// 	glog.Errorf("Error when adding pod %s (%s) to CNI network: %v", podName, podId, err)
	// }

	// psi, err := metadata.NewPodSandboxInfo(config, netConfigBytes, state, clockwork.NewRealClock())
	// if err != nil {
	// 	glog.Errorf("Error serializing bod %q (%q) sandbox configuration: %v", podName, podId, err)
	// 	return nil, err
	// }

	// sandbox := v.metadataStore.PodSandbox(config.Metadata.Uid)
	// if storeErr := sandbox.Save(
	// 	func(c *metadata.PodSandboxInfo) (*metadata.PodSandboxInfo, error) {
	// 		return psi, nil
	// 	},
	// ); storeErr != nil {
	// 	glog.Errorf("Error when creating pod sandbox for pod %s (%s): %v", podName, podId, storeErr)
	// 	return nil, storeErr
	// }

	// If we don't return PodSandboxId upon RunPodSandbox, nodelet will not retry
	// RunPodSandbox for this pod after CNI failure
	return &runtimeapi.RunPodSandboxResponse{
		PodSandboxId: podId,
	}, nil //err
}

func validatePodSandboxConfig(config *runtimeapi.PodSandboxConfig) error {
	metadata := config.GetMetadata()
	if metadata == nil {
		return fmt.Errorf("sandbox config is missing Metadata attribute: %s", spew.Sdump(config))
	}

	return nil
}
func (m *VirtletManager) getPrimaryVolume(vols []v1.AssemblyVolume) string {
	for _, vol := range vols {
		if vol.Id == 0 {
      return vol.VolumeTarget
		}
	}
	return ""
}

func (m *VirtletManager) SyncAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (result AssemblySyncResult) {

	// var serviceClusterIPRegistry rangeallocation.RangeRegistry
	// serviceClusterIPRange := new(net.IPNet)
	// if serviceClusterIPRange.IP == nil {
	// 	glog.V(4).Infof("service clusterIPRange is missing")
	// 	return result
	// }
	// ServiceClusterIPAllocator := ipallocator.NewAllocatorCIDRRange(serviceClusterIPRange, func(max int, rangeSpec string) allocator.Interface {
	// 	mock := &MockRangeRegistry{
	// 		item: &api.RangeAllocation{Range: "192.168.1.0/24"},
	// 	}
	// 	serviceClusterIPRegistry = mock
	// 	mem := allocator.NewAllocationMap(max, rangeSpec)
	// 	return mem
	// })
	// newNetworkAllocatable := NewNetworkAllocatable(time.Duration, serviceClusterIPRange, serviceClusterIPRegistry)

	region := assembly.Region()
	dc, errorr := m.getDatacenter(region)
	fmt.Println("    ",dc, errorr)
	// var ip net.IP
	// for i := 0; i < len(dc.Networks); i++ {
	// 	network := m.apiclient.NetworkingV1().Network().Get("0", metav1.GetOptions{})
	// 	//
	// 	if assembly.IPType == network.NetworkType {
	// 		ip, err := newNetworkAllocatable.Allocate(ip)
	// 		//TODO if got ip here then should append ip related data on assembly lables.
	// 		//else flip the status of assembly "ip not available"
	// 	}
	// }

	glog.V(4).Infof("sync assembly (%s) Virtlet ", assembly.Name)
	// randCount := rand.Intn(100)
	srcImage := m.getPrimaryVolume(assembly.Volumes)
	if srcImage != "" {
		glog.V(4).Infof("primary disk not available for assembly (%s)", assembly.Name)
	}
	in := &runtimeapi.CreateContainerRequest{
		PodSandboxId: assembly.Id,
		Config: &runtimeapi.ContainerConfig{
			Image: &runtimeapi.ImageSpec{Image: srcImage, ContextISO: "testgrpc"},
			Metadata: &runtimeapi.ContainerMetadata{
				Name: assembly.Name + assembly.Domain(),
			},
			Labels: assembly.ObjectMeta.Labels,
			Linux: &runtimeapi.LinuxContainerConfig{
				Resources: &runtimeapi.LinuxContainerResources{
					MemoryLimitInBytes: int64(10737418),
					CpuShares:          int64(1),
					CpuPeriod:          int64(1),
					CpuQuota:           int64(1),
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

	//
	// if linuxCfg := in.Config.Linux; linuxCfg != nil && linuxCfg.Resources != nil {
	// 	res := linuxCfg.Resources
	// 	r.MemoryLimitInBytes = res.MemoryLimitInBytes
	// 	r.CpuShares = res.CpuShares
	// 	r.CpuPeriod = res.CpuPeriod
	// 	r.CpuQuota = res.CpuQuota
	// }
	//
	// for _, entry := range in.Config.Envs {
	// 	r.Environment = append(r.Environment, &VMKeyValue{Key: entry.Key, Value: entry.Value})
	// }
	//
	// for _, mount := range in.Config.Mounts {
	// 	r.Mounts = append(r.Mounts, &VMMount{
	// 		ContainerPath: mount.ContainerPath,
	// 		HostPath:      mount.HostPath,
	// 	})
	// }

	var vmId string
	if assembly.Status.Phase == v1.AssemblySucceeded { // AssemblyLaunchable
		glog.V(4).Infof("i am going to create asssembly virtualmachine: %s", assembly.Name)
		glog.V(4).Infof("Creating machine in assembly %v", assembly.Name)
		createRes, err := m.CreateContainer(context.Background(), in)
		if err != nil {
			glog.V(4).Infof("Creating machine %v in assembly failed (%v) ", assembly.Name, err)
			return
		}
		vmId = createRes.ContainerId
	} else {
		glog.V(4).Infof("skip assembly machine %v for assembly state (%v) ", assembly.Name, assembly.Status.Phase)
		return
	}
	//  vmId = "test-ubuntu-vk"
	glog.V(4).Infof("*******Creating machine *succcess******response*****ContainerId*********** %v", vmId)

	_, err := m.StartContainer(context.Background(), &runtimeapi.StartContainerRequest{ContainerId: vmId})
	if err != nil {
		glog.V(4).Infof("starting machine %v in assembly failed (%v) vm id (%v) ", assembly.Name, vmId, err)
		return
	}
	glog.V(4).Infof("*******Creating machine started *succcess************ %v", vmId)
	assembly.Status.Phase = v1.AssemblyRunning
	data, err := json.Marshal(assembly)
	if err != nil {
		glog.V(4).Infof("*******asssembly Marshal error************ %v", err)
	}
	assembly.IP = "192.168.1.8"
	glog.V(4).Infof("*******asssembly Marshal json************ %v", string(data))
	_, err = m.apiclient.Core().Assemblys().Update(assembly)
	if err != nil {
		glog.V(4).Infof("*******&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&&************ %v", err)
		glog.V(4).Infof("updating assembly record %s in assembly failed (%v) ", assembly.Name, err)
		return
	}
	return
}

func (v *VirtletManager) getDatacenter(id string) (*dcv1.Datacenter, error) {
	dc, err := v.apiclient.DatacenterV1().Datacenters().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return dc, nil
}

func (v *VirtletManager) StopPodSandbox(ctx context.Context, in *runtimeapi.StopPodSandboxRequest) (*runtimeapi.StopPodSandboxResponse, error) {
	glog.V(2).Infof("StopPodSandbox called for pod %s", in.PodSandboxId)
	glog.V(3).Infof("StopPodSandbox: %s", spew.Sdump(in))

	response := &runtimeapi.StopPodSandboxResponse{}
	return response, nil
}

func (v *VirtletManager) RemovePodSandbox(ctx context.Context, in *runtimeapi.RemovePodSandboxRequest) (*runtimeapi.RemovePodSandboxResponse, error) {
	podSandboxId := in.PodSandboxId
	glog.V(2).Infof("RemovePodSandbox called for pod %s", podSandboxId)
	glog.V(3).Infof("RemovePodSandbox: %s", spew.Sdump(in))

	// if err := v.metadataStore.PodSandbox(podSandboxId).Save(
	// 	func(c *metadata.PodSandboxInfo) (*metadata.PodSandboxInfo, error) {
	// 		return nil, nil
	// 	},
	// ); err != nil {
	// 	glog.Errorf("Error when removing pod sandbox %q: %v", podSandboxId, err)
	// 	return nil, err
	// }

	if err := v.libvirtVirtualizationTool.RemoveLibvirtSandboxLog(podSandboxId); err != nil {
		glog.Errorf("Error when removing vm log for pod sandbox %s: %v", podSandboxId, err)
		return nil, err
	}

	response := &runtimeapi.RemovePodSandboxResponse{}
	glog.V(3).Infof("RemovePodSandbox response: %s", spew.Sdump(response))
	return response, nil
}

func (v *VirtletManager) PodSandboxStatus(ctx context.Context, in *runtimeapi.PodSandboxStatusRequest) (*runtimeapi.PodSandboxStatusResponse, error) {
	glog.V(3).Infof("PodSandboxStatusStatus: %s (%s)", in.PodSandboxId, spew.Sdump(in))
	// podSandboxId := in.PodSandboxId

	// sandbox := v.metadataStore.PodSandbox(podSandboxId)
	// sandboxInfo, err := sandbox.Retrieve()
	// if err != nil {
	// 	glog.Errorf("Error when getting pod sandbox '%s': %v", podSandboxId, err)
	// 	return nil, err
	// }
	// status := sandboxInfo.AsPodSandboxStatus()

	// netResult, err := cni.BytesToResult([]byte(sandboxInfo.CNIConfig))
	// if err != nil {
	// 	glog.Errorf("Error when unmarshaling pod network configuration for sandbox '%s': %v", podSandboxId, err)
	// 	return nil, err
	// }
	//
	// ip := cni.GetPodIP(netResult)
	// if ip != "" {
	// 	status.Network = &runtimeapi.PodSandboxNetworkStatus{Ip: ip}
	// }

	response := &runtimeapi.PodSandboxStatusResponse{Status: &runtimeapi.PodSandboxStatus{}}
	glog.V(3).Infof("PodSandboxStatus response: %s", spew.Sdump(response))
	return response, nil
}

func (v *VirtletManager) ListPodSandbox(ctx context.Context, in *runtimeapi.ListPodSandboxRequest) (*runtimeapi.ListPodSandboxResponse, error) {
	// filter := in.GetFilter()
	// glog.V(3).Infof("Listing sandboxes with filter: %s", spew.Sdump(filter))
	// sandboxes, err := v.metadataStore.ListPodSandboxes(filter)
	// if err != nil {
	// 	glog.Errorf("Error when listing (with filter: %s) pod sandboxes: %v", spew.Sdump(filter), err)
	// 	return nil, err
	// }
	var podSandboxList []*runtimeapi.PodSandbox
	// for _, sandbox := range sandboxes {
	// 	sandboxInfo, err := sandbox.Retrieve()
	// 	if err != nil {
	// 		glog.Errorf("Error retrieving pod sandbox %q", sandbox.GetID())
	// 	}
	// 	if sandboxInfo != nil {
	// 		podSandboxList = append(podSandboxList, sandboxInfo.AsPodSandbox())
	// 	}
	// }
	response := &runtimeapi.ListPodSandboxResponse{Items: podSandboxList}
	glog.V(3).Infof("ListPodSandbox response: %s", spew.Sdump(response))
	return response, nil
}

//
// Containers
//

func (v *VirtletManager) CreateContainer(ctx context.Context, in *runtimeapi.CreateContainerRequest) (*runtimeapi.CreateContainerResponse, error) {
	config := in.GetConfig()
	// podSandboxId := in.PodSandboxId
	name := config.GetMetadata().Name

	// glog.V(2).Infof("CreateContainer called for name: %s", name)
	// glog.V(3).Infof("CreateContainer: %s", spew.Sdump(in))
	// glog.V(3).Infof("CreateContainer config: %s", spew.Sdump(config))
	//
	// // Was a container already started in this sandbox?
	// // NOTE: there is no distinction between lack of key and other types of
	// // errors when accessing boltdb. This will be changed when we switch to
	// // storing whole marshaled sandbox metadata as json.
	// remainingContainers, err := v.metadataStore.ListPodContainers(podSandboxId)
	// if err != nil {
	// 	glog.V(3).Infof("Error retrieving pod %q containers", podSandboxId)
	// } else {
	// 	for _, container := range remainingContainers {
	// 		glog.V(3).Infof("CreateContainer: there's already a container in the sandbox (id: %s), cleaning it up", container.GetID())
	// 		if err := v.libvirtVirtualizationTool.RemoveContainer(container.GetID()); err != nil {
	// 			glog.Errorf("Error cleaning up the old container with id %s: %v", container.GetID(), err)
	// 			return nil, err
	// 		}
	// 	}
	// }
	//
	// sandboxInfo, err := v.metadataStore.PodSandbox(podSandboxId).Retrieve()
	// if err != nil {
	// 	glog.Errorf("Error when retrieving pod network configuration for sandbox '%s': %v", podSandboxId, err)
	// 	return nil, err
	// }
	//
	// fdKey := podSandboxId
	vmConfig, err := libvirttools.GetVMConfig(in)
	if err != nil {
		glog.Errorf("Error getting vm config for container %s: %v", name, err)
		return nil, err
	}
	// if len(sandboxInfo.CNIConfig) == 0 {
	// 	fdKey = ""
	// }

	uuid, err := v.libvirtVirtualizationTool.CreateContainer(vmConfig, "fdKey")
	if err != nil {
		glog.Errorf("Error creating container %s: %v", name, err)
		return nil, err
	}

	response := &runtimeapi.CreateContainerResponse{ContainerId: uuid}
	glog.V(3).Infof("CreateContainer response: %s", spew.Sdump(response))
	return response, nil
}

func (v *VirtletManager) StartContainer(ctx context.Context, in *runtimeapi.StartContainerRequest) (*runtimeapi.StartContainerResponse, error) {
	glog.V(2).Infof("StartContainer called for containerID: %s", in.ContainerId)
	glog.V(3).Infof("StartContainer: %s", spew.Sdump(in))

	if err := v.libvirtVirtualizationTool.StartContainer(in.ContainerId); err != nil {
		glog.Errorf("Error when starting container %s: %v", in.ContainerId, err)
		return nil, err
	}
	response := &runtimeapi.StartContainerResponse{}
	return response, nil
}

func (v *VirtletManager) StopContainer(ctx context.Context, in *runtimeapi.StopContainerRequest) (*runtimeapi.StopContainerResponse, error) {
	glog.V(2).Infof("StopContainer called for containerID: %s", in.ContainerId)
	glog.V(3).Infof("StopContainer: %s", spew.Sdump(in))

	if err := v.libvirtVirtualizationTool.StopContainer(in.ContainerId, time.Duration(in.Timeout)*time.Second); err != nil {
		glog.Errorf("Error when stopping container %s: %v", in.ContainerId, err)
		return nil, err
	}
	response := &runtimeapi.StopContainerResponse{}
	glog.V(2).Info("Sending stop response for containerID: %s", in.ContainerId)
	return response, nil
}

func (v *VirtletManager) RemoveContainer(ctx context.Context, in *runtimeapi.RemoveContainerRequest) (*runtimeapi.RemoveContainerResponse, error) {
	glog.V(2).Infof("RemoveContainer called for containerID: %s", in.ContainerId)
	glog.V(3).Infof("RemoveContainer: %s", spew.Sdump(in))

	if err := v.libvirtVirtualizationTool.RemoveContainer(in.ContainerId); err != nil {
		glog.Errorf("Error when removing container '%s': %v", in.ContainerId, err)
		return nil, err
	}

	response := &runtimeapi.RemoveContainerResponse{}
	return response, nil
}

func (v *VirtletManager) ListContainers(ctx context.Context, in *runtimeapi.ListContainersRequest) (*runtimeapi.ListContainersResponse, error) {
	filter := in.GetFilter()
	glog.V(3).Infof("Listing containers with filter: %s", spew.Sdump(filter))
	glog.V(3).Infof("ListContainers: %s", spew.Sdump(in))
	containers, err := v.libvirtVirtualizationTool.ListContainers(filter)
	if err != nil {
		glog.Errorf("Error when listing containers with filter %s: %v", spew.Sdump(filter), err)
		return nil, err
	}
	response := &runtimeapi.ListContainersResponse{Containers: containers}
	glog.V(3).Infof("ListContainers response:\n%s\n", spew.Sdump(response))
	return response, nil
}

func (v *VirtletManager) ContainerStatus(ctx context.Context, in *runtimeapi.ContainerStatusRequest) (*runtimeapi.ContainerStatusResponse, error) {
	glog.V(3).Infof("ContainerStatus: %s", spew.Sdump(in))
	status, err := v.libvirtVirtualizationTool.ContainerStatus(in.ContainerId)
	if err != nil {
		glog.Errorf("Error when getting container '%s' status: %v", in.ContainerId, err)
		return nil, err
	}

	response := &runtimeapi.ContainerStatusResponse{Status: status}
	glog.V(3).Infof("ContainerStatus response: %s", spew.Sdump(response))
	return response, nil
}

func (v *VirtletManager) ExecSync(context.Context, *runtimeapi.ExecSyncRequest) (*runtimeapi.ExecSyncResponse, error) {
	glog.Errorf("ExecSync() not implemented")
	return nil, errors.New("not implemented")
}

func (v *VirtletManager) Exec(context.Context, *runtimeapi.ExecRequest) (*runtimeapi.ExecResponse, error) {
	glog.Errorf("Exec() not implemented")
	return nil, errors.New("not implemented")
}

func (v *VirtletManager) Attach(context.Context, *runtimeapi.AttachRequest) (*runtimeapi.AttachResponse, error) {
	glog.Errorf("Attach() not implemented")
	return nil, errors.New("not implemented")
}

func (v *VirtletManager) PortForward(context.Context, *runtimeapi.PortForwardRequest) (*runtimeapi.PortForwardResponse, error) {
	glog.Errorf("PortForward() not implemented")
	return nil, errors.New("not implemented")
}

func (v *VirtletManager) UpdateRuntimeConfig(context.Context, *runtimeapi.UpdateRuntimeConfigRequest) (*runtimeapi.UpdateRuntimeConfigResponse, error) {
	// we don't need to do anything here for now
	return &runtimeapi.UpdateRuntimeConfigResponse{}, nil
}

func (v *VirtletManager) Status(context.Context, *runtimeapi.StatusRequest) (*runtimeapi.StatusResponse, error) {
	ready := true
	runtimeReadyStr := runtimeapi.RuntimeReady
	networkReadyStr := runtimeapi.NetworkReady
	return &runtimeapi.StatusResponse{
		Status: &runtimeapi.RuntimeStatus{
			Conditions: []*runtimeapi.RuntimeCondition{
				{
					Type:   runtimeReadyStr,
					Status: ready,
				},
				{
					Type:   networkReadyStr,
					Status: ready,
				},
			},
		},
	}, nil
}

func (v *VirtletManager) ContainerStats(ctx context.Context, in *runtimeapi.ContainerStatsRequest) (*runtimeapi.ContainerStatsResponse, error) {
	glog.V(2).Infof("ContainerStats: %s", spew.Sdump(in))
	return nil, errors.New("ContainerStats() not implemented")
}

func (v *VirtletManager) ListContainerStats(ctx context.Context, in *runtimeapi.ListContainerStatsRequest) (*runtimeapi.ListContainerStatsResponse, error) {
	glog.V(2).Infof("ListContainerStats: %s", spew.Sdump(in))
	return nil, errors.New("ListContainerStats() not implemented")
}

//
// Images
//

func (v *VirtletManager) imageFromVolume(virtVolume virt.VirtStorageVolume) (*runtimeapi.Image, error) {
	// imageName, err := v.metadataStore.GetImageName(virtVolume.Name())
	// if err != nil {
	// 	glog.Errorf("Error when checking for existing image with volume %q: %v", virtVolume.Name(), err)
	// 	return nil, err
	// }
	//
	// if imageName == "" {
	// 	// the image doesn't exist
	// 	return nil, nil
	// }

	size, err := virtVolume.Size()
	if err != nil {
		return nil, err
	}

	return &runtimeapi.Image{
		//	Id:       imageName,
		//	RepoTags: []string{imageName},
		Size_: size,
	}, nil
}

func (v *VirtletManager) ListImages(ctx context.Context, in *runtimeapi.ListImagesRequest) (*runtimeapi.ListImagesResponse, error) {
	virtVolumes, err := v.libvirtImageTool.ListVolumes()
	if err != nil {
		glog.Errorf("Error when listing images: %v", err)
		return nil, err
	}

	images := make([]*runtimeapi.Image, 0, len(virtVolumes))
	for _, virtVolume := range virtVolumes {
		image, err := v.imageFromVolume(virtVolume)
		if err != nil {
			glog.Errorf("ListImages: error when getting image info for volume %q: %v", virtVolume.Name(), err)
			return nil, err
		}
		// skip images that aren't in virtlet db
		if image == nil {
			continue
		}
		if filter := in.GetFilter(); filter != nil {
			if filter.GetImage() != nil && filter.GetImage().Image != image.RepoTags[0] {
				continue
			}
		}
		images = append(images, image)
	}

	response := &runtimeapi.ListImagesResponse{Images: images}
	glog.V(3).Infof("ListImages response: %s", spew.Sdump(response))
	return response, err
}

func (v *VirtletManager) ImageStatus(ctx context.Context, in *runtimeapi.ImageStatusRequest) (*runtimeapi.ImageStatusResponse, error) {
	imageName := in.GetImage().Image
	volumeName, err := libvirttools.ImageNameToVolumeName(imageName)
	if err != nil {
		glog.Errorf("ImageStatus: error getting volume name for image %q: %v", imageName, err)
		return nil, err
	}

	// FIXME: avoid this check by verifying ImageAsVolumeInfo() result instead
	// (need to be able to distinguish between different libvirt errors for this)
	// This query is also done in imageFromVolumeInfo() so images
	// that have volumes but aren't in virtlet db will not be retuned
	// anyway.
	// existingImageName, err := v.metadataStore.GetImageName(volumeName)
	// if err != nil {
	// 	glog.Errorf("Error when checking for existing image with volume %q: %v", volumeName, err)
	// 	return nil, err
	// }
	//
	// if existingImageName == "" {
	// 	glog.V(3).Infof("ImageStatus: image %q not found in db, returning empty response", imageName)
	// 	return &runtimeapi.ImageStatusResponse{}, nil
	// }

	volume, err := v.libvirtImageTool.ImageAsVolume(volumeName)
	if err != nil {
		glog.Errorf("Error when getting info for image %q (volume %q): %v", imageName, volumeName, err)
		return nil, err
	}

	image, err := v.imageFromVolume(volume)
	if err != nil {
		glog.Errorf("ImageStatus: error getting image info for %q (volume %q): %v", imageName, volumeName, err)
		return nil, err
	}

	// Note that after the change described in FIXME comment above
	// the image can be nil here if it's not in virtlet db, but that's ok
	response := &runtimeapi.ImageStatusResponse{Image: image}
	glog.V(3).Infof("ImageStatus response: %s", spew.Sdump(response))
	return response, err
}

func (v *VirtletManager) PullImage(ctx context.Context, in *runtimeapi.PullImageRequest) (*runtimeapi.PullImageResponse, error) {
	imageName := in.GetImage().Image
	glog.V(2).Infof("PullImage called for: %s", imageName)

	volumeName, err := libvirttools.ImageNameToVolumeName(imageName)
	if err != nil {
		glog.Errorf("PullImage: error getting volume name for image %q: %v", imageName, err)
		return nil, err
	}

	if _, err = v.libvirtImageTool.PullRemoteImageToVolume(imageName, volumeName); err != nil {
		glog.Errorf("Error when pulling image %q: %v", imageName, err)
		return nil, err
	}

	// err = v.metadataStore.SetImageName(volumeName, imageName)
	// if err != nil {
	// 	glog.Errorf("Error when setting image name %q for volume %q: %v", imageName, volumeName, err)
	// 	return nil, err
	// }

	response := &runtimeapi.PullImageResponse{ImageRef: imageName}
	return response, nil
}

func (v *VirtletManager) RemoveImage(ctx context.Context, in *runtimeapi.RemoveImageRequest) (*runtimeapi.RemoveImageResponse, error) {
	imageName := in.GetImage().Image
	glog.V(2).Infof("RemoveImage called for: %s", imageName)

	volumeName, err := libvirttools.ImageNameToVolumeName(imageName)
	if err != nil {
		glog.Errorf("RemoveImage: error getting volume name for image %q: %v", imageName, err)
		return nil, err
	}

	if err = v.libvirtImageTool.RemoveImage(volumeName); err != nil {
		glog.Errorf("Error when removing image %q with path %q: %v", imageName, volumeName, err)
		return nil, err
	}

	// if err = v.metadataStore.RemoveImage(volumeName); err != nil {
	// 	glog.Errorf("Error removing image %q from bolt: %v", imageName, volumeName, err)
	// 	return nil, err
	// }

	response := &runtimeapi.RemoveImageResponse{}
	return response, nil
}

func (v *VirtletManager) ImageFsInfo(ctx context.Context, in *runtimeapi.ImageFsInfoRequest) (*runtimeapi.ImageFsInfoResponse, error) {
	glog.V(2).Infof("ImageFsInfo: %s", spew.Sdump(in))
	return nil, errors.New("ImageFsInfo() not implemented")
}

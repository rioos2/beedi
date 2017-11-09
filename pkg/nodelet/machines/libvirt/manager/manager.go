/* Copyright (c) 2017 RioCorp Inc. */

package machines

import (
	"errors"
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	//"net"
	//"os"
	//"syscall"
	"time"
	// cnitypes "github.com/containernetworking/cni/pkg/types"
	"github.com/davecgh/go-spew/spew"
	"github.com/golang/glog"
	// "github.com/jonboulle/clockwork"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	// "gitlab.com/rioos/beedi/pkg/nodelet/machine/cni"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/libvirttools"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	//rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	//"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

const (
	runtimeAPIVersion       = "0.1.0"
	runtimeName             = "virtlet"
	runtimeVersion          = "0.1.0"
	defaultDownloadProtocol = "https"
	defaultVncProtocal      = "http"
)

type Virtlet struct {
	server *grpc.Server
	libvirtImageTool          *libvirttools.ImageTool
	libvirtVirtualizationTool *libvirttools.VirtualizationTool
	apiclient clientset.Interface
	portMgr   *portAllocator
}

func NewVirtlet(libvirtUri, poolName, downloadProtocol, rawDevices, hostIP, contextDir string, apiclient clientset.Interface) (Virtlet, error) {

	if downloadProtocol == "" {
		downloadProtocol = defaultDownloadProtocol
	}
	downloader := utils.NewDownloader(downloadProtocol)

	if hostIP == "" {
		ipAddr, _ := utilnet.ChooseHostInterface()
		hostIP = ipAddr.String()
	}

	conn, err := libvirttools.NewConnection(libvirtUri)
	if err != nil {
		return nil, err
	}

	libvirtImageTool, err := libvirttools.NewImageTool(conn, downloader, poolName)
	if err != nil {
		return nil, err
	}	

	// TODO: there should be easy-to-use VirtualizationTool (or at least VMVolumeSource) provider
	volSrc := libvirttools.CombineVMVolumeSources(
		// libvirttools.GetRootVolume,
		libvirttools.ScanFlexvolumes,
		// XXX: GetNocloudVolume must go last because it
		// doesn't produce correct name for cdrom devices
		// libvirttools.GetNocloudVolume
	)
	// TODO: pool name should be passed like for imageTool
	libvirtVirtualizationTool, err := libvirttools.NewVirtualizationTool(conn, conn, libvirtImageTool, "volumes", rawDevices, contextDir, volSrc)
	if err != nil {
		return nil, err
	}

	if errors := libvirtVirtualizationTool.GarbageCollect(); errors != nil {
		glog.Warning("During garbage collecting encountered above errors:")
		for _, err := range errors {
			glog.Warningf("* %q", err)
		}
	}

	virtlet := &Virtlet{
		server:                    grpc.NewServer(),
		libvirtImageTool:          libvirtImageTool,
		libvirtVirtualizationTool: libvirtVirtualizationTool,
		portMgr:                   NewPortAllocator(utilnet.PortRange{Base: 5900, Size: 20}, apiclient, hostIP, defaultVncProtocal),
		apiclient: apiclient,
	}
	
	return &virtlet, nil
}

func (v *Virtlet) Version(ctx context.Context, in *runtimeapi.VersionRequest) (*runtimeapi.VersionResponse, error) {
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

func (v *Virtlet) RunPodSandbox(ctx context.Context, in *runtimeapi.RunPodSandboxRequest) (*runtimeapi.RunPodSandboxResponse, error) {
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

func (m *Virtlet) getPrimaryVolume(vols []v1.AssemblyVolume) string {
	for _, vol := range vols {
		if vol.Id == "disk-0" {
			return vol.VolumeTarget
		}
	}
	return ""
}

func (v *Virtlet) StopPodSandbox(ctx context.Context, in *runtimeapi.StopPodSandboxRequest) (*runtimeapi.StopPodSandboxResponse, error) {
	glog.V(2).Infof("StopPodSandbox called for pod %s", in.PodSandboxId)
	glog.V(3).Infof("StopPodSandbox: %s", spew.Sdump(in))

	response := &runtimeapi.StopPodSandboxResponse{}
	return response, nil
}

func (v *Virtlet) RemovePodSandbox(ctx context.Context, in *runtimeapi.RemovePodSandboxRequest) (*runtimeapi.RemovePodSandboxResponse, error) {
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

func (v *Virtlet) PodSandboxStatus(ctx context.Context, in *runtimeapi.PodSandboxStatusRequest) (*runtimeapi.PodSandboxStatusResponse, error) {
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

func (v *Virtlet) ListPodSandbox(ctx context.Context, in *runtimeapi.ListPodSandboxRequest) (*runtimeapi.ListPodSandboxResponse, error) {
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

func (v *Virtlet) CreateMachine(ctx context.Context, in *runtimeapi.CreateContainerRequest) (*runtimeapi.CreateContainerResponse, error) {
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
		glog.Errorf("Error getting vm config for machine %s: %v", name, err)
		return nil, err
	}
	// if len(sandboxInfo.CNIConfig) == 0 {
	// 	fdKey = ""
	// }

	uuid, err := v.libvirtVirtualizationTool.CreateContainer(vmConfig, "fdKey")
	if err != nil {
		glog.Errorf("Error creating machine %s: %v", name, err)
		return nil, err
	}

	response := &runtimeapi.CreateContainerResponse{ContainerId: uuid}
	glog.V(3).Infof("Create Machine response: %s", spew.Sdump(response))
	return response, nil
}

func (v *Virtlet) StartMachine(ctx context.Context, in *runtimeapi.StartContainerRequest) (*runtimeapi.StartContainerResponse, error) {
	glog.V(2).Infof("Start machine called for machineID: %s", in.ContainerId)
	glog.V(3).Infof("Start Machine: %s", spew.Sdump(in))

	if err := v.libvirtVirtualizationTool.StartContainer(in.ContainerId); err != nil {
		glog.Errorf("Error when starting machine %s: %v", in.ContainerId, err)
		return nil, err
	}
	response := &runtimeapi.StartContainerResponse{}
	return response, nil
}

func (v *Virtlet) StopMachine(ctx context.Context, in *runtimeapi.StopContainerRequest) (*runtimeapi.StopContainerResponse, error) {
	glog.V(2).Infof("StopMachine called for Machine ID: %s", in.ContainerId)
	glog.V(3).Infof("StopMachine: %s", spew.Sdump(in))

	if err := v.libvirtVirtualizationTool.StopContainer(in.ContainerId, time.Duration(in.Timeout)*time.Second); err != nil {
		glog.Errorf("Error when stopping machine %s: %v", in.ContainerId, err)
		return nil, err
	}
	response := &runtimeapi.StopContainerResponse{}
	glog.V(2).Info("Sending stop response for machineID: %s", in.ContainerId)
	return response, nil
}

func (v *Virtlet) DeleteMachine(ctx context.Context, in *runtimeapi.RemoveContainerRequest) (*runtimeapi.RemoveContainerResponse, error) {
	glog.V(2).Infof("Delete machine called for machineID: %s", in.ContainerId)
	glog.V(3).Infof("Delete machine: %s", spew.Sdump(in))

	if err := v.libvirtVirtualizationTool.RemoveContainer(in.ContainerId); err != nil {
		glog.Errorf("Error when removing machine '%s': %v", in.ContainerId, err)
		return nil, err
	}

	response := &runtimeapi.RemoveContainerResponse{}
	return response, nil
}

func (v *Virtlet) ListMachines(ctx context.Context, in *runtimeapi.ListContainersRequest) (*runtimeapi.ListContainersResponse, error) {
	filter := in.GetFilter()
	glog.V(3).Infof("Listing machines with filter: %s", spew.Sdump(filter))
	glog.V(3).Infof("ListMachines: %s", spew.Sdump(in))
	containers, err := v.libvirtVirtualizationTool.ListContainers(filter)
	if err != nil {
		glog.Errorf("Error when listing machines with filter %s: %v", spew.Sdump(filter), err)
		return nil, err
	}
	response := &runtimeapi.ListContainersResponse{Containers: containers}
	glog.V(3).Infof("ListMachines response:\n%s\n", spew.Sdump(response))
	return response, nil
}

func (v *Virtlet) MachineStatus(ctx context.Context, in *runtimeapi.ContainerStatusRequest) (*runtimeapi.ContainerStatusResponse, error) {
	glog.V(3).Infof("MachineStatus: %s", spew.Sdump(in))
	status, err := v.libvirtVirtualizationTool.ContainerStatus(in.ContainerId)
	if err != nil {
		glog.Errorf("Error when getting machine '%s' status: %v", in.ContainerId, err)
		return nil, err
	}

	response := &runtimeapi.ContainerStatusResponse{Status: status}
	glog.V(3).Infof("MachineStatus response: %s", spew.Sdump(response))
	return response, nil
}

func (v *Virtlet) ForceDeleteMachine(ctx context.Context) error {
	glog.V(3).Infof("Machine ForceDelete not implemented")
	return nil
}

func (v *Virtlet) ForceStopMachine(ctx context.Context) error {
	glog.V(3).Infof("Machine ForceStop not implemented")
	return nil
}

func (v *Virtlet) CreateBackup(ctx context.Context) error {
	glog.V(3).Infof("CreateBackup was not implemented")
	return nil
}

func (v *Virtlet) DeleteBackup(ctx context.Context) error {
	glog.V(3).Infof("DeleteBackup was not implemented")
	return nil
}

func (v *Virtlet) CreateSnapshot(ctx context.Context) error {
	glog.V(3).Infof("CreateSnapshot was not implemented")
	return nil
}

func (v *Virtlet) DeleteSnapshot(ctx context.Context) error {
	glog.V(3).Infof("DeleteSnapshot was not implemented")
	return nil
}

func (v *Virtlet) RevertSnapshot(ctx context.Context) error {
	glog.V(3).Infof("RevertSnapshot was not implemented")
	return nil
}

func (v *Virtlet) AttachNetwork(ctx context.Context) error {
	glog.V(3).Infof("AttachNetwork was not implemented")
	return nil
}

func (v *Virtlet) DetachNetwork(ctx context.Context) error {
	glog.V(3).Infof("DetachNetwork was not implemented")
	return nil
}

func (v *Virtlet) AttchDisk(ctx context.Context) error {
	glog.V(3).Infof("AttchDisk was not implemented")
	return nil
}

func (v *Virtlet) DetachDisk(ctx context.Context) error {
	glog.V(3).Infof("DetachDisk was not implemented")
	return nil
}

func (v *Virtlet) Status(context.Context, *runtimeapi.StatusRequest) (*runtimeapi.StatusResponse, error) {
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

//
// Images
//

func (v *Virtlet) imageFromVolume(virtVolume virt.VirtStorageVolume) (*runtimeapi.Image, error) {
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

func (v *Virtlet) ListImages(ctx context.Context, in *runtimeapi.ListImagesRequest) (*runtimeapi.ListImagesResponse, error) {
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

func (v *Virtlet) ImageStatus(ctx context.Context, in *runtimeapi.ImageStatusRequest) (*runtimeapi.ImageStatusResponse, error) {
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

func (v *Virtlet) PullImage(ctx context.Context, in *runtimeapi.PullImageRequest) (*runtimeapi.PullImageResponse, error) {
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

func (v *Virtlet) RemoveImage(ctx context.Context, in *runtimeapi.RemoveImageRequest) (*runtimeapi.RemoveImageResponse, error) {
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

func (v *Virtlet) ImageFsInfo(ctx context.Context, in *runtimeapi.ImageFsInfoRequest) (*runtimeapi.ImageFsInfoResponse, error) {
	glog.V(2).Infof("ImageFsInfo: %s", spew.Sdump(in))
	return nil, errors.New("ImageFsInfo() not implemented")
}

/* Copyright (c) 2017 RioCorp Inc. */

package manager

import (
	"errors"
	"fmt"
	"github.com/davecgh/go-spew/spew"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/libvirttools"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
		"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
	// "golang.org/x/net/context"
	"google.golang.org/grpc"
	"net"
	"os"
	"syscall"
	// "time"
)

const (
	runtimeAPIVersion       = "0.1.0"
	runtimeName             = "virtlet"
	runtimeVersion          = "0.1.0"
	defaultDownloadProtocol = "https"
	defaultVncProtocal      = "http"
)

type Libvirt struct {
	server                    *grpc.Server
	libvirtImageTool          *libvirttools.ImageTool
	libvirtVirtualizationTool *libvirttools.VirtualizationTool
}

var _ rioruntime.Machines = &Libvirt{}
var _ rioruntime.Runtime = &Libvirt{}

//
// Create new virtlet object with libvirt dependencies & aran api client
//
func NewLibvirt(
	libvirtUri, poolName, downloadProtocol, rawDevices, hostIP, contextDir string,
	apiclient clientset.Interface) (*Libvirt, error) {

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

	virtlet := &Libvirt{
		server:                    grpc.NewServer(),
		libvirtImageTool:          libvirtImageTool,
		libvirtVirtualizationTool: libvirtVirtualizationTool,
	}

	return virtlet, nil
}

func (v *Libvirt) grpcServer() *grpc.Server {
	return v.server
}

func (v *Libvirt) Serve(addr string) error {
	if err := syscall.Unlink(addr); err != nil && !os.IsNotExist(err) {
		return err
	}
	ln, err := net.Listen("unix", addr)
	if err != nil {
		return err
	}
	// defer ln.Close()
	go func() {
		if err := v.grpcServer().Serve(ln); err != nil {
			glog.Errorf("failed to start grpc serve: %v", err)
			os.Exit(1)
			return
		}
	}()

	return nil
}

func (v *Libvirt) Stop() {
	v.server.Stop()
}

// func (v *Libvirt) Version(ctx context.Context, in *runtimeapi.VersionRequest) (*runtimeapi.VersionResponse, error) {
// 	vRuntimeAPIVersion := runtimeAPIVersion
// 	vRuntimeName := runtimeName
// 	vRuntimeVersion := runtimeVersion
// 	return &runtimeapi.VersionResponse{
// 		Version:           vRuntimeAPIVersion,
// 		RuntimeName:       vRuntimeName,
// 		RuntimeVersion:    vRuntimeVersion,
// 		RuntimeApiVersion: vRuntimeVersion,
// 	}, nil
// }

func (m *Libvirt) getPrimaryVolume(vols []v1.AssemblyVolume) string {
	for _, vol := range vols {
		if vol.Id == 0 {
			return vol.VolumeTarget
		}
	}
	return ""
}

//
// Create a new virtual machine
//
func (v *Libvirt) CreateMachine(conf *rioruntime.MachineConfig) (string, error) {

// func (v *Libvirt) CreateMachine(in *runtimeapi.CreateContainerRequest) (*runtimeapi.CreateContainerResponse, error) {
	// config := in.GetConfig()
	name := conf.Name
  in := &runtimeapi.CreateContainerRequest{}
	vmConfig, err := libvirttools.GetVMConfig(in)
	if err != nil {
		glog.Errorf("Error getting vm config for machine %s: %v", name, err)
		return "nil", err
	}

	uuid, err := v.libvirtVirtualizationTool.CreateContainer(vmConfig, "fdKey")
	if err != nil {
		glog.Errorf("Error creating machine %s: %v", name, err)
		return "nil", err
	}

	response := &runtimeapi.CreateContainerResponse{ContainerId: uuid}
	glog.V(3).Infof("Create Machine response: %s", spew.Sdump(response))
	return "response", nil
}


func (v *Libvirt)  DeleteMachine(vmid *rioruntime.MachineConfig) error {
	return nil
}
func (v *Libvirt) StartMachine(vmid string) error {
	return nil
}
func (v *Libvirt)  StopMachine(vmid string) error {
	return nil
}
// //
// // Start a virtual machine
// //
// func (v *Libvirt) StartMachine(in *runtimeapi.StartContainerRequest) (*runtimeapi.StartContainerResponse, error) {
// 	glog.V(2).Infof("Start machine called for machineID: %s", in.ContainerId)
// 	glog.V(3).Infof("Start Machine: %s", spew.Sdump(in))
//
// 	if err := v.libvirtVirtualizationTool.StartContainer(in.ContainerId); err != nil {
// 		glog.Errorf("Error when starting machine %s: %v", in.ContainerId, err)
// 		return nil, err
// 	}
// 	response := &runtimeapi.StartContainerResponse{}
// 	return response, nil
// }
//
// //
// // Stop a virtual machine
// //
// func (v *Libvirt) StopMachine(in *runtimeapi.StopContainerRequest) (*runtimeapi.StopContainerResponse, error) {
// 	glog.V(2).Infof("StopMachine called for Machine ID: %s", in.ContainerId)
// 	glog.V(3).Infof("StopMachine: %s", spew.Sdump(in))
//
// 	if err := v.libvirtVirtualizationTool.StopContainer(in.ContainerId, time.Duration(in.Timeout)*time.Second); err != nil {
// 		glog.Errorf("Error when stopping machine %s: %v", in.ContainerId, err)
// 		return nil, err
// 	}
// 	response := &runtimeapi.StopContainerResponse{}
// 	glog.V(2).Info("Sending stop response for machineID: %s", in.ContainerId)
// 	return response, nil
// }
//
// //
// // Delete a virtual machine
// //
// func (v *Libvirt) DeleteMachine(in *runtimeapi.RemoveContainerRequest) (*runtimeapi.RemoveContainerResponse, error) {
// 	glog.V(2).Infof("Delete machine called for machineID: %s", in.ContainerId)
// 	glog.V(3).Infof("Delete machine: %s", spew.Sdump(in))
//
// 	if err := v.libvirtVirtualizationTool.RemoveContainer(in.ContainerId); err != nil {
// 		glog.Errorf("Error when removing machine '%s': %v", in.ContainerId, err)
// 		return nil, err
// 	}
//
// 	response := &runtimeapi.RemoveContainerResponse{}
// 	return response, nil
// }
//
// //
// // List all virtual machines
// //
// func (v *Libvirt) ListMachines(in *runtimeapi.ListContainersRequest) (*runtimeapi.ListContainersResponse, error) {
// 	filter := in.GetFilter()
// 	glog.V(3).Infof("Listing machines with filter: %s", spew.Sdump(filter))
// 	glog.V(3).Infof("ListMachines: %s", spew.Sdump(in))
// 	containers, err := v.libvirtVirtualizationTool.ListContainers(filter)
// 	if err != nil {
// 		glog.Errorf("Error when listing machines with filter %s: %v", spew.Sdump(filter), err)
// 		return nil, err
// 	}
// 	response := &runtimeapi.ListContainersResponse{Containers: containers}
// 	glog.V(3).Infof("ListMachines response:\n%s\n", spew.Sdump(response))
// 	return response, nil
// }
//
// //
// // Get a particular virtual machine status
// //
// func (v *Libvirt) MachineStatus(in *runtimeapi.ContainerStatusRequest) (*runtimeapi.ContainerStatusResponse, error) {
// 	glog.V(3).Infof("MachineStatus: %s", spew.Sdump(in))
// 	status, err := v.libvirtVirtualizationTool.ContainerStatus(in.ContainerId)
// 	if err != nil {
// 		glog.Errorf("Error when getting machine '%s' status: %v", in.ContainerId, err)
// 		return nil, err
// 	}
//
// 	response := &runtimeapi.ContainerStatusResponse{Status: status}
// 	glog.V(3).Infof("MachineStatus response: %s", spew.Sdump(response))
// 	return response, nil
// }

//
// delete virtual machine
//
func (v *Libvirt) ForceDeleteMachine() error {
	glog.V(3).Infof("Machine ForceDelete not implemented")
	return nil
}

func (v *Libvirt) ForceStopMachine() error {
	glog.V(3).Infof("Machine ForceStop not implemented")
	return nil
}

func (v *Libvirt) CreateBackup() error {
	glog.V(3).Infof("CreateBackup was not implemented")
	return nil
}

func (v *Libvirt) DeleteBackup() error {
	glog.V(3).Infof("DeleteBackup was not implemented")
	return nil
}

func (v *Libvirt) CreateSnapshot() error {
	glog.V(3).Infof("CreateSnapshot was not implemented")
	return nil
}

func (v *Libvirt) DeleteSnapshot() error {
	glog.V(3).Infof("DeleteSnapshot was not implemented")
	return nil
}

func (v *Libvirt) RevertSnapshot() error {
	glog.V(3).Infof("RevertSnapshot was not implemented")
	return nil
}

func (v *Libvirt) AttachNetwork() error {
	glog.V(3).Infof("AttachNetwork was not implemented")
	return nil
}

func (v *Libvirt) DettachNetwork() error {
	glog.V(3).Infof("DetachNetwork was not implemented")
	return nil
}

func (v *Libvirt) AttachDisk() error {
	glog.V(3).Infof("AttchDisk was not implemented")
	return nil
}

func (v *Libvirt) DetachDisk() error {
	glog.V(3).Infof("DetachDisk was not implemented")
	return nil
}

func (v *Libvirt) DeployAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff)  {
}

func (v *Libvirt) PullImage(image rioruntime.ImageSpec, pullSecrets []v1.Secret) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}
// GetImageRef gets the reference (digest or ID) of the image which has already been in
// the local storage. It returns ("", nil) if the image isn't in the local storage.
func (v *Libvirt) GetImageRef(image rioruntime.ImageSpec) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}
// Gets all images currently on the machine.
func (v *Libvirt) ListImages() ([]rioruntime.Image, error) {
	return nil, fmt.Errorf("not yet implemented")
}
// Removes the specified image.
func (v *Libvirt) RemoveImage(image rioruntime.ImageSpec) error {
	return fmt.Errorf("not yet implemented")
}
// Returns Image statistics.
func (v *Libvirt) ImageStats() (*rioruntime.ImageStats, error) {
  return nil, fmt.Errorf("not yet implemented")
}


func (v *Libvirt) DeployService(service *v1.Service, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {

}

// func (v *Libvirt) Status(*runtimeapi.StatusRequest) (*runtimeapi.StatusResponse, error) {
// 	ready := true
// 	runtimeReadyStr := runtimeapi.RuntimeReady
// 	networkReadyStr := runtimeapi.NetworkReady
// 	return &runtimeapi.StatusResponse{
// 		Status: &runtimeapi.RuntimeStatus{
// 			Conditions: []*runtimeapi.RuntimeCondition{
// 				{
// 					Type:   runtimeReadyStr,
// 					Status: ready,
// 				},
// 				{
// 					Type:   networkReadyStr,
// 					Status: ready,
// 				},
// 			},
// 		},
// 	}, nil
// }

//
// Images
//

func (v *Libvirt) imageFromVolume(virtVolume virt.VirtStorageVolume) (*runtimeapi.Image, error) {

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

// func (v *Libvirt) ListImages(in *runtimeapi.ListImagesRequest) (*runtimeapi.ListImagesResponse, error) {
// 	virtVolumes, err := v.libvirtImageTool.ListVolumes()
// 	if err != nil {
// 		glog.Errorf("Error when listing images: %v", err)
// 		return nil, err
// 	}
//
// 	images := make([]*runtimeapi.Image, 0, len(virtVolumes))
// 	for _, virtVolume := range virtVolumes {
// 		image, err := v.imageFromVolume(virtVolume)
// 		if err != nil {
// 			glog.Errorf("ListImages: error when getting image info for volume %q: %v", virtVolume.Name(), err)
// 			return nil, err
// 		}
// 		// skip images that aren't in virtlet db
// 		if image == nil {
// 			continue
// 		}
// 		if filter := in.GetFilter(); filter != nil {
// 			if filter.GetImage() != nil && filter.GetImage().Image != image.RepoTags[0] {
// 				continue
// 			}
// 		}
// 		images = append(images, image)
// 	}
//
// 	response := &runtimeapi.ListImagesResponse{Images: images}
// 	glog.V(3).Infof("ListImages response: %s", spew.Sdump(response))
// 	return response, err
// }
//
// func (v *Libvirt) ImageStatus(in *runtimeapi.ImageStatusRequest) (*runtimeapi.ImageStatusResponse, error) {
// 	imageName := in.GetImage().Image
// 	volumeName, err := libvirttools.ImageNameToVolumeName(imageName)
// 	if err != nil {
// 		glog.Errorf("ImageStatus: error getting volume name for image %q: %v", imageName, err)
// 		return nil, err
// 	}
//
// 	volume, err := v.libvirtImageTool.ImageAsVolume(volumeName)
// 	if err != nil {
// 		glog.Errorf("Error when getting info for image %q (volume %q): %v", imageName, volumeName, err)
// 		return nil, err
// 	}
//
// 	image, err := v.imageFromVolume(volume)
// 	if err != nil {
// 		glog.Errorf("ImageStatus: error getting image info for %q (volume %q): %v", imageName, volumeName, err)
// 		return nil, err
// 	}
//
// 	// Note that after the change described in FIXME comment above
// 	// the image can be nil here if it's not in virtlet db, but that's ok
// 	response := &runtimeapi.ImageStatusResponse{Image: image}
// 	glog.V(3).Infof("ImageStatus response: %s", spew.Sdump(response))
// 	return response, err
// }
//
// func (v *Libvirt) PullImage(in *runtimeapi.PullImageRequest) (*runtimeapi.PullImageResponse, error) {
// 	imageName := in.GetImage().Image
// 	glog.V(2).Infof("PullImage called for: %s", imageName)
//
// 	volumeName, err := libvirttools.ImageNameToVolumeName(imageName)
// 	if err != nil {
// 		glog.Errorf("PullImage: error getting volume name for image %q: %v", imageName, err)
// 		return nil, err
// 	}
//
// 	if _, err = v.libvirtImageTool.PullRemoteImageToVolume(imageName, volumeName); err != nil {
// 		glog.Errorf("Error when pulling image %q: %v", imageName, err)
// 		return nil, err
// 	}
//
// 	response := &runtimeapi.PullImageResponse{ImageRef: imageName}
// 	return response, nil
// }
//
// func (v *Libvirt) RemoveImage(in *runtimeapi.RemoveImageRequest) (*runtimeapi.RemoveImageResponse, error) {
// 	imageName := in.GetImage().Image
// 	glog.V(2).Infof("RemoveImage called for: %s", imageName)
//
// 	volumeName, err := libvirttools.ImageNameToVolumeName(imageName)
// 	if err != nil {
// 		glog.Errorf("RemoveImage: error getting volume name for image %q: %v", imageName, err)
// 		return nil, err
// 	}
//
// 	if err = v.libvirtImageTool.RemoveImage(volumeName); err != nil {
// 		glog.Errorf("Error when removing image %q with path %q: %v", imageName, volumeName, err)
// 		return nil, err
// 	}
//
// 	response := &runtimeapi.RemoveImageResponse{}
// 	return response, nil
// }

func (v *Libvirt) ImageFsInfo(in *runtimeapi.ImageFsInfoRequest) (*runtimeapi.ImageFsInfoResponse, error) {
	glog.V(2).Infof("ImageFsInfo: %s", spew.Sdump(in))
	return nil, errors.New("ImageFsInfo() not implemented")
}

func (v *Libvirt) Type() string {
	return ""
}

func (v *Libvirt) APIVersion() (rioruntime.Version, error) {
	return nil, nil
}

func (v *Libvirt) Status() (*rioruntime.RuntimeStatus, error) {
	return nil, nil
}

func (v *Libvirt) Version() (rioruntime.Version, error) {
	return nil, nil
}

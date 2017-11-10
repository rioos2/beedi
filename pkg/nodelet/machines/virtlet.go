/* Copyright (c) 2017 RioCorp Inc. */

package machines

import (
	"errors"
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	"net"
	"os"
	"syscall"
	"time"
	// cnitypes "github.com/containernetworking/cni/pkg/types"
	"github.com/davecgh/go-spew/spew"
	"github.com/golang/glog"
	// "github.com/jonboulle/clockwork"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters/machines"

  libvirtmanager "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/mananger"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/interface"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

const (
	runtimeAPIVersion       = "0.1.0"
	runtimeName             = "virtlet"
	runtimeVersion          = "0.1.0"
	defaultDownloadProtocol = "https"
	defaultVncProtocal      = "http"
)

type VirtletManager struct {
  runtimes   map[rioruntime.VirtServer]Machines
  aranClient clientset.Interface
  portMgr   *portAllocator
	volumePluginMgr vol.VolumePluginMgr
}

func NewMachineVirtletMananger(
  aranClient clientset.Interface,
  libvirtUri, poolName, downloadProtocol, rawDevices, hostIP, contextDir string,
	volumePlugins []vol.VolumePlugin,
) (rioruntime.Runtime, error) {


  server, err := libvirtmanager.NewVirtletRuntimeManager(libvirtUri, pool, imageDownloadProtocol, nodeip, rawDevices, options.MachineContextDirectory, aranClient)
  if err != nil {
    glog.Errorf("Initializing server failed: %v", err)
    return nil, err
  }
  glog.V(1).Infof("Starting server on socket %s", listen)
  if err = v.server.Serve(listen); err != nil {
    glog.Errorf("Serving failed: %v", err)
    // os.Exit(1)
    return err
  }
	virt := &VirtletManager{
    aranClient: aranClient,
    portMgr: NewPortAllocator(utilnet.PortRange{Base: 5900, Size: 20}, aranClient, hostIP, defaultVncProtocal),
  }

	if err := virt.volumePluginMgr.InitPlugins(volumePlugins, virt); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for virtlet: %v", err)
	}

  return virt
}


func (v *Libvirt) DeployAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (*runtimeapi.CreateContainerResponse, error) {

	glog.V(4).Infof("start virtlet mananger machine deploy : %v", assembly.Name)


 machine := converter.New().ConvertAssemblyToMachine()

if err := AddVirtualNetworkInAssembly(assembly, v.aranClient); err != nil {
  //handle error
  glog.V(4).Infof("cannot add network to assembly (%s) Virtlet : %v", assembly.Name, err)
}

if err := r.manager.portMgr.AddVNCPortInAssembly(assembly); err != nil {
  //handle error
  glog.V(4).Infof("cannot add new vnc port to assembly (%s) Virtlet : %v", assembly.Name, err)
}

glog.V(4).Infof("sync assembly (%s) Virtlet ", assembly.Name)
glog.V(4).Infof("sync assembly volumes Virtlet ", assembly.Volumes)
volumes, err := v.createVolumes(assembly)

if srcImage == "" {
  glog.V(4).Infof("primary disk not available for assembly (%s)", assembly.Name)
}

	return response, nil
}

func (v *Libvirt) createPrimaryVolume(assembly *v1.Assembly) ([]rioruntime.Volume,  error) {

}

func (v *Libvirt) init() {
  if v.tasks == nil {
    v.tasks = make(map[string][]*action.Action, 0)
  }
// virtlet storage tasks
  v.tasks[storage.CLONE_IMAGE] = []*action.Action{&MakeNewConnector, &CloneSourceImage,	&UpdateAssemblyVolume, &UpdateAssemblylCondition}

  // v.tasks[storage.DELETE_VOLUME] = []*action.Action{&MakeNewDeleter, &StorageVolumeRemove,	&UpdateAssemblyVolume, &RemoveApiVolume}

}

//
// Start a virtual machine
//
func (v *Libvirt) Start(in string)  error {

	return response, nil
}

//
// Stop a virtual machine
//
func (v *Libvirt) Stop(in string) (*runtimeapi.StopContainerResponse, error) {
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

//
// Delete a virtual machine
//
func (v *Libvirt) DeleteMachine(in *runtimeapi.RemoveContainerRequest) (*runtimeapi.RemoveContainerResponse, error) {
	glog.V(2).Infof("Delete machine called for machineID: %s", in.ContainerId)
	glog.V(3).Infof("Delete machine: %s", spew.Sdump(in))

	if err := v.libvirtVirtualizationTool.RemoveContainer(in.ContainerId); err != nil {
		glog.Errorf("Error when removing machine '%s': %v", in.ContainerId, err)
		return nil, err
	}

	response := &runtimeapi.RemoveContainerResponse{}
	return response, nil
}

//
// List all virtual machines
//
func (v *Libvirt) ListMachines(in *runtimeapi.ListContainersRequest) (*runtimeapi.ListContainersResponse, error) {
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

//
// Get a particular virtual machine status
//
func (v *Libvirt) MachineStatus(in *runtimeapi.ContainerStatusRequest) (*runtimeapi.ContainerStatusResponse, error) {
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

func (v *Libvirt) DetachNetwork() error {
	glog.V(3).Infof("DetachNetwork was not implemented")
	return nil
}

func (v *Libvirt) AttchDisk() error {
	glog.V(3).Infof("AttchDisk was not implemented")
	return nil
}

func (v *Libvirt) DetachDisk() error {
	glog.V(3).Infof("DetachDisk was not implemented")
	return nil
}


func (v *VirtalManager) PullImage(image ImageSpec, pullSecrets []v1.Secret) (string, error) {
	return "", nil
}

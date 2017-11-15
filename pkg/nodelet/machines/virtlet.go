/* Copyright (c) 2017 RioCorp Inc. */

package machines

import (
	"fmt"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	acs "gitlab.com/rioos/beedi/pkg/nodelet/actions"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"

	libvirtmanager "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/manager"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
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
	runtimes        map[rioruntime.VirtServer]rioruntime.Machines
	aranClient      clientset.Interface
	storageTasks    map[string][]*action.Action
	portMgr         *portAllocator
	volumePluginMgr vol.VolumePluginMgr
}

func NewMachineVirtletMananger(
	aranClient clientset.Interface,
	libvirtUri, poolName, downloadProtocol, rawDevices, hostIP, contextDir string,
	volumePlugins []vol.VolumePlugin,
) (rioruntime.Runtime, error) {

	server, err := libvirtmanager.NewLibvirt(libvirtUri, poolName, downloadProtocol, hostIP, rawDevices, contextDir, aranClient)
	if err != nil {
		glog.Errorf("Initializing server failed: %v", err)
		return nil, err
	}
	listen := ""
	glog.V(1).Infof("Starting server on socket %s", listen)
	if err = server.Serve(listen); err != nil {
		glog.Errorf("Serving failed: %v", err)
		// os.Exit(1)
		return nil, err
	}
	virt := &VirtletManager{
		aranClient: aranClient,
		portMgr:    NewPortAllocator(utilnet.PortRange{Base: 5900, Size: 20}, aranClient, hostIP, defaultVncProtocal),
		runtimes:   map[rioruntime.VirtServer]rioruntime.Machines{rioruntime.Libvirt: server},
	}

	if err := virt.volumePluginMgr.InitPlugins(volumePlugins, virt); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for virtlet: %v", err)
	}

	return virt, nil
}

func (v *VirtletManager) DeployAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {

	glog.V(4).Infof("start virtlet mananger machine deploy : %v", assembly.Name)

	machineConfig := converter.NewMachine().ConvertAssemblyToMachine(assembly)

	if err := AddVirtualNetworkInAssembly(assembly, v.aranClient); err != nil {
		//handle error
		glog.V(4).Infof("cannot add network to assembly (%s) Virtlet : %v", assembly.Name, err)
	}

	if err := v.portMgr.AddVNCPortInAssembly(assembly); err != nil {
		//handle error
		glog.V(4).Infof("cannot add new vnc port to assembly (%s) Virtlet : %v", assembly.Name, err)
	}

	glog.V(4).Infof("sync assembly (%s) Virtlet ", assembly.Name)
	glog.V(4).Infof("sync assembly volumes Virtlet ", assembly.Volumes)
	volumes, err := v.createPrimaryVolume(assembly)
	if err != nil {
		// return err
	}
	cond := &v1.AssemblyCondition{
		ConditionType:      v1.AssemblyStorageReady,
		Message:            "storage created successfully",
		Status:             v1.ConditionTrue,
		Reason:             "",
		LastTransitionTime: metav1.Now().String(),
		LastProbeTime:      metav1.Now().String(),
	}
	if err := v.updateAssemblyStatus(assembly, cond); err != nil {
		glog.V(4).Infof("failed to update assembly %s condition %v ", assembly.Name, v1.AssemblyStorageReady)
	}

	if len(volumes) == 0 {
		glog.V(4).Infof("primary disk not available for assembly (%s)", assembly.Name)
		return
		// fmt.Errorf("cloud not create assembly with empty volume")
	}

	machineConfig.Volumes = volumes
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		// return err
	}
	vmid, err := machine.CreateMachine(machineConfig)
	if err != nil {
		assembly.Status.Phase = v1.AssemblyFailed
		assembly.Status.Reason = err.Error()
		// return err
	} else {
		assembly.InstanceId = vmid
		assembly.Status.Phase = v1.AssemblySucceeded
		assembly.Status.Reason = "assembly created successfully"
		// update vmid assembly instance_id field
		if err := v.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("failed to update assembly %s internalID %s : %v", assembly.Name, vmid , err)
		}
	}

	if err := v.updateAssemblyStatus(assembly, nil); err != nil {
		glog.V(4).Infof("failed to update assembly %s status %v : %v", assembly.Name, v1.AssemblySucceeded, err)
	}
}


func (v *VirtletManager) DeployService(service *v1.Service, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {
<<<<<<< HEAD
	glog.V(4).Infof("start mananger for container deploy : %v", service.Name)

	containerConfig := containerconverter.New().ConvertServiceToContainer(service)

	cond := &v1.ServiceCondition{
		ConditionType:      v1.ServiceInitializing,
		Message:            "Service initializing",
		Status:             v1.ConditionTrue,
		Reason:             "",
		LastTransitionTime: metav1.Now().String(),
		LastProbeTime:      metav1.Now().String(),
	}
	cid, err := container.CreateContainer(containerConfig)
	if err := v.updateServiceStatus(service, cond); err != nil {
		glog.V(4).Infof("failed to update service %s condition %v ", service.Name, v1.ServiceInitializing)
	}
	container, err := v.findContainerProvision("docker")
	if err != nil {
		service.Status.Phase = v1.ServiceFailed
		service.Status.Reason = err.Error()
		glog.V(4).Infof("failed to update service %s internalID %s : %v", service.Name, cid , err)
	} else {
		service.InstanceId = cid
		service.Status.Phase = v1.ServiceSucceeded
		service.Status.Reason = "Service created successfully"
		if err := v.updateService(service); err != nil {
			glog.V(4).Infof("failed to update service %s internalID %s : %v", service.Name, cid , err)
		}
	}

	if err := v.updateServiceStatus(service, nil); err != nil {
		glog.V(4).Infof("failed to update service %s status %v : %v", service.Name, v1.ServiceSucceeded, err)
	}
=======
	// glog.V(4).Infof("start mananger for container deploy : %v", service.Name)
	//
	// containerConfig := converter.NewMachine().ConvertServiceToMachine(service)
	//
	// cond := &v1.ServiceCondition{
	// 	ConditionType:      v1.ServiceInitializing,
	// 	Message:            "Service initializing",
	// 	Status:             v1.ConditionTrue,
	// 	Reason:             "",
	// 	LastTransitionTime: metav1.Now().String(),
	// 	LastProbeTime:      metav1.Now().String(),
	// }
	// cid, err := container.CreateMachine(containerConfig)
	// if err := v.updateServiceStatus(service, cond); err != nil {
	// 	glog.V(4).Infof("failed to update service %s condition %v ", service.Name, v1.ServiceInitializing)
	// }
	// container, err := v.findContainerProvision("docker")
	// if err != nil {
	// 	service.Status.Phase = v1.ServiceFailed
	// 	service.Status.Reason = err.Error()
	// 	glog.V(4).Infof("failed to update service %s internalID %s : %v", service.Name, cid , err)
	// } else {
	// 	service.InstanceId = cid
	// 	service.Status.Phase = v1.ServiceSucceeded
	// 	service.Status.Reason = "Service created successfully"
	// 	if err := v.updateService(service); err != nil {
	// 		glog.V(4).Infof("failed to update service %s internalID %s : %v", service.Name, cid , err)
	// 	}
	// }
	//
	// if err := v.updateServiceStatus(service, nil); err != nil {
	// 	glog.V(4).Infof("failed to update service %s status %v : %v", service.Name, v1.ServiceSucceeded, err)
	// }
>>>>>>> origin/master
}


func (v *VirtletManager) updateService(service *v1.Service) error {
	_, err := v.aranClient.CoreV1().Services().Update(service)
	return err
}


func (v *VirtletManager) updateServiceStatus(service *v1.Service, cond *v1.ServiceCondition) error {
	if cond != nil {
		service.RemoveOldCondition(cond.ConditionType)
		service.Status.Conditions = append(service.Status.Conditions, *cond)
	}
	_, err := v.aranClient.CoreV1().Services().UpdateStatus(service)
	return err
}


// TODO: have to choose server based on some algorithm
func (v *VirtletManager) getServer() string {
	// now temporary fix use default libvirt
   return "libvirt"
}


func (v *VirtletManager) findMachineProvision(engine string) (rioruntime.Machines, error) {
	if prov, found := v.runtimes[rioruntime.VirtServer(engine)]; found {
		return prov, nil
	}
	return nil, fmt.Errorf("could not found the machine provisioner (%s) ", engine)
}

func (v *VirtletManager) createPrimaryVolume(assembly *v1.Assembly) ([]*rioruntime.Volume, error) {
	task := acs.CLONE_IMAGE
	volumes := make([]*rioruntime.Volume, 0)
	region := assembly.Region()
	dc, err := v.getDatacenter(region)
	if err != nil {
		return volumes, err
	}
	storageId := dc.Storage
	storage, err := v.getStorage(storageId)
	if err != nil {
		return volumes, err
	}

	stgPool, err := v.filerStoragePools(storageId, assembly.Storage())
	if err != nil {
		return volumes, err
	}

	if !v.isStorageConnectorReady(storage) {
		return volumes, fmt.Errorf("storage connector not ready : %s", storage.Status.Message)
	}

	plugin, err := v.findProvisionablePlugin(storage.Type)
	if err != nil {
		return volumes, err
	}

	actions, err := v.getTask(task)
	if err != nil {
		return volumes, err
	}

	pipeline := action.NewPipeline(actions...)
	args := acs.RunActionsArgs{
		Storage:     storage,
		StoragePool: stgPool,
		Provisioner: plugin,
		Assembly:    assembly,
	}

	err = pipeline.Execute(args)
	if err != nil {
		glog.V(4).Infof("--- create storage pool pipeline (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err)
		return volumes, err
	}
	storageType := plugin.GetPluginName()
	for _, volume := range assembly.Volumes {
		vlm := &rioruntime.Volume{
			VolumeType:  volume.VolumeType,
			StorageType: storageType,
			VolumePath:  volume.VolumeTarget,
			SizeInMB:    volume.SizeInMB,
			VolumeId:    volume.Id,
		}
		volumes = append(volumes, vlm)
	}

	glog.V(4).Infof("--- create storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)
	return volumes, nil
}

func (v *VirtletManager) updateAssembly(assembly *v1.Assembly) error {
	_, err := v.aranClient.CoreV1().Assemblys().Update(assembly)
	return err
}

func (v *VirtletManager) updateAssemblyStatus(assembly *v1.Assembly, cond *v1.AssemblyCondition) error {
	if cond != nil {
		assembly.RemoveOldCondition(cond.ConditionType)
		assembly.Status.Conditions = append(assembly.Status.Conditions, *cond)
	}
	_, err := v.aranClient.CoreV1().Assemblys().UpdateStatus(assembly)
	return err
}

func (v *VirtletManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	stype := stgtype.String()
	plugin, err := v.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil {
		if !strings.HasPrefix(stype, "riocorp.io/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("storage type doesn't have prefix riocorp.io/")
		}
		return nil, err
	}
	return plugin, nil
}

func (v *VirtletManager) getStorage(id string) (*sv1.Storage, error) {
	storage, err := v.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return storage, nil
}

func (v *VirtletManager) filerStoragePools(storageId, requireSize string) (*sv1.StoragePool, error) {
	stroagePools, err := v.getStoragePools(storageId)
	if err != nil {
		return nil, err
	}
	if len(stroagePools.Items) < 1 {
		return nil, fmt.Errorf("storage (%s) doesn't have any pool", storageId)
	}
	for _, item := range stroagePools.Items {
		if v.isStorageAvail(item, requireSize) {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("storage doesn't have sufficient storage")
}

func (v *VirtletManager) isStorageConnectorReady(storage *sv1.Storage) bool {
	return strings.ToLower(string(storage.Status.Phase)) == "ready"
}

func (v *VirtletManager) isStorageAvail(pool sv1.StoragePool, requireSize string) bool {
	return true
}

func (v *VirtletManager) getDatacenter(id string) (*dcv1.Datacenter, error) {
	return v.aranClient.DatacenterV1().Datacenters().Get(id, metav1.GetOptions{})
}

func (v *VirtletManager) getStoragePools(scid string) (*sv1.StoragePoolList, error) {
	return v.aranClient.StorageV1().StoragePools().List(scid)
}

func (v *VirtletManager) getTask(name string) ([]*action.Action, error) {
	var ok bool
	actions := make([]*action.Action, 0)
	actions, ok = v.storageTasks[name]
	if !ok {
		return actions, fmt.Errorf("No such task (%s) group initialized", name)
	}
	return actions, nil
}

func (v *VirtletManager) init() {
	if v.storageTasks == nil {
		v.storageTasks = make(map[string][]*action.Action, 0)
	}
	// virtlet storage tasks
	v.storageTasks[acs.CLONE_IMAGE] = []*action.Action{
		&acs.MakeNewConnector,
		&acs.CloneSourceImage,
		&acs.UpdateAssemblyVolume,
		&acs.UpdateAssemblylStatus,
	}

	// v.tasks[storage.DELETE_VOLUME] = []*action.Action{&MakeNewDeleter, &StorageVolumeRemove,	&UpdateAssemblyVolume, &RemoveApiVolume}

}

//
// Start a virtual machine
//
func (v *VirtletManager) Start(in string) error {

	return nil
}

// //
// // Stop a virtual machine
// //
// func (v *VirtletManager) Stop(id string) (*runtimeapi.StopContainerResponse, error) {
// 	glog.V(2).Infof("StopMachine called for Machine ID: %s", id)
// 	glog.V(3).Infof("StopMachine: %s", spew.Sdump(in))
//
// 	if err := v.libvirtVirtualizationTool.StopContainer(id, time.Duration(in.Timeout)*time.Second); err != nil {
// 		glog.Errorf("Error when stopping machine %s: %v", id, err)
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
// func (v *VirtletManager) DeleteMachine(in *runtimeapi.RemoveContainerRequest) (*runtimeapi.RemoveContainerResponse, error) {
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
// func (v *VirtletManager) ListMachines(in *runtimeapi.ListContainersRequest) (*runtimeapi.ListContainersResponse, error) {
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
// func (v *VirtletManager) MachineStatus(in *runtimeapi.ContainerStatusRequest) (*runtimeapi.ContainerStatusResponse, error) {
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

func (v *VirtletManager) DeleteMachine(vmid *rioruntime.MachineConfig) error {
	return fmt.Errorf("not yet implemented")
}
func (v *VirtletManager) StartMachine(vmid string) error {
	return fmt.Errorf("not yet implemented")
}
func (v *VirtletManager) StopMachine(vmid string) error {
	return fmt.Errorf("not yet implemented")
}

//
// delete virtual machine
//
func (v *VirtletManager) ForceDeleteMachine() error {
	glog.V(3).Infof("Machine ForceDelete not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) ForceStopMachine() error {
	glog.V(3).Infof("Machine ForceStop not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) CreateBackup() error {
	glog.V(3).Infof("CreateBackup was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) DeleteBackup() error {
	glog.V(3).Infof("DeleteBackup was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) CreateSnapshot() error {
	glog.V(3).Infof("CreateSnapshot was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) DeleteSnapshot() error {
	glog.V(3).Infof("DeleteSnapshot was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) RevertSnapshot() error {
	glog.V(3).Infof("RevertSnapshot was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) AttachNetwork() error {
	glog.V(3).Infof("AttachNetwork was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) DettachNetwork() error {
	glog.V(3).Infof("DetachNetwork was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) AttachDisk() error {
	glog.V(3).Infof("AttchDisk was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) DetachDisk() error {
	glog.V(3).Infof("DetachDisk was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) PullImage(image rioruntime.ImageSpec, pullSecrets []v1.Secret) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}
// GetImageRef gets the reference (digest or ID) of the image which has already been in
// the local storage. It returns ("", nil) if the image isn't in the local storage.
func (v *VirtletManager) GetImageRef(image rioruntime.ImageSpec) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}
// Gets all images currently on the machine.
func (v *VirtletManager) ListImages() ([]rioruntime.Image, error) {
	return nil, fmt.Errorf("not yet implemented")
}
// Removes the specified image.
func (v *VirtletManager) RemoveImage(image rioruntime.ImageSpec) error {
	return fmt.Errorf("not yet implemented")
}
// Returns Image statistics.
func (v *VirtletManager) ImageStats() (*rioruntime.ImageStats, error) {
  return nil, fmt.Errorf("not yet implemented")
}

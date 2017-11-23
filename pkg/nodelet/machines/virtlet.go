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
	// converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	libvirtmanager "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/manager"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	// "gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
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
	oSInterface     rioruntime.OSInterface
	contextDir      string
	portMgr         *portAllocator
	volumePluginMgr vol.VolumePluginMgr
}

var _ rioruntime.RuntimeMachine = &VirtletManager{}
var _ rioruntime.Machines = &VirtletManager{}

func NewMachineVirtletMananger(
	aranClient clientset.Interface,
	libvirtUri, poolName, downloadProtocol, rawDevices, hostIP, contextDir string,
	volumePlugins []vol.VolumePlugin,
) (rioruntime.Provisioner, error) {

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
		contextDir: contextDir,
		runtimes:   map[rioruntime.VirtServer]rioruntime.Machines{rioruntime.Libvirt: server},
	}

	if err := virt.volumePluginMgr.InitPlugins(volumePlugins, virt); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for virtlet: %v", err)
	}

	err = virt.mkdir(defaultLocalPath)
	if err != nil {
		// return nil, err
	}

	virt.init()

	return virt, nil
}

func (v *VirtletManager) CreateMachine(config *rioruntime.MachineConfig) (string, error) {

	assembly := &v1.Assembly{}

	if err := AddVirtualNetworkInAssembly(assembly, v.aranClient); err != nil {
		//handle error
		glog.V(4).Infof("cannot add network to assembly (%s) Virtlet : %v", config.Name, err)
	}

	if err := v.portMgr.AddVNCPortInAssembly(assembly); err != nil {
		//handle error
		glog.V(4).Infof("cannot add new vnc port to assembly (%s) Virtlet : %v", config.Name, err)
	}

	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return "", err
	}

	return machine.CreateMachine(config)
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

func (v *VirtletManager) CreatePrimaryVolumes(config *rioruntime.MachineConfig) (*rioruntime.Volumes, error) {
	task := acs.CLONE_IMAGE
fmt.Printf("\n  ##############################   1 ########### config %v", config)
	region := config.Region
	dc, err := v.getDatacenter(region)
	if err != nil {
		return nil, err
	}
	fmt.Printf("\n  ##############################   2 ########### dc : %v", dc)
	storageId := dc.Storage
	storage, err := v.getStorage(storageId)
	if err != nil {
		return nil, err
	}
fmt.Printf("\n  ##############################   3 ########### storage :%v", storage)

	if !v.isStorageConnectorReady(storage) {
			return nil, fmt.Errorf("storage connector not ready : %s", storage.Status.Message)
	}

 fmt.Printf("\n  ##############################   4 ###########isStorageConnectorReady  %v",true)


	stgPool, err := v.filerStoragePools(storageId, config.PrimaryDiskSize, storage.Type)
	if err != nil {
		return nil, err
	}

fmt.Printf("\n  ##############################   5 ########### filter stgPool %v",stgPool)

	plugin, err := v.findProvisionablePlugin(storage.Type)
	if err != nil {
		return nil, err
	}
fmt.Printf("\n  ##############################   6 #####find ProvisionablePlugin###### %v", plugin)


	actions, err := v.getTask(task)
	if err != nil {
		return nil, err
	}

fmt.Printf("\n  ##############################   7 ########### got actions  %v",actions)
	pipeline := action.NewPipeline(actions...)

	volumes := &rioruntime.Volumes{}

	args := acs.RunActionsArgs{
		Storage:     storage,
		StoragePool: stgPool,
		Provisioner: plugin,
		CloneImage:  config.Image,
		Volumes:     volumes,
		AssemblyId: config.Id,
	}
	glog.V(4).Infof("--- create storage pool pipeline (%s) for storage pool (%s) \n", task, stgPool.Id)
fmt.Printf("\n  ##############################   8 ########### Execute start args %v", args)
	err = pipeline.Execute(args)
	if err != nil || len(*volumes) == 0 {
		glog.V(4).Infof("--- create storage pool pipeline failed (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err)
		return volumes, err
	}
fmt.Printf("\n  ##############################   9 ###########Execute Ok %v",volumes)
	vol := (*volumes)[0]
	vol.SizeInMB = int64(10240) // config.PrimaryDiskSize
	(*volumes)[0] = vol

	labels := map[string]string{}
	for k, v := range config.Labels {
		labels[k] = v
	}

	labels[riotypes.RioosAssemblyNameLabel] = config.Name
	labels[riotypes.RioosAssemblyNamespaceLabel] = config.Namespace
	labels[riotypes.RioosAssemblyUIDLabel] = config.Id
	labels[riotypes.RioosContainerNameLabel] = config.DomainName
	// labels[riotypes.RioosAssemblyFactoryUIDLabel] = config.ParentId
	isoPath, isoSize, err := v.createISO(config.Id, labels)
	if err != nil {
		return volumes, err
	}

	isoVol := rioruntime.Volume{
		StorageType: "node/local",
		VolumeId:    0,
		VolumeType:  "cdrom",
		VolumePath:  isoPath,
		SizeInMB:    isoSize,
	}

	*volumes = append(*volumes, isoVol)
fmt.Printf("\n  ##############################   10 ########### finished IsoCreate  %v", volumes)
	glog.V(4).Infof("--- create storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)
	return volumes, nil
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

func (v *VirtletManager) filerStoragePools(storageId, requireSize string, stype sv1.StorageType) (*sv1.StoragePool, error) {
	stroagePools, err := v.getStoragePools(storageId)
	// temp fix untime error message parsing
	if err != nil && !strings.Contains(err.Error(), "the server could not find the requested resource") {
		return nil, err
	}
	// if len(stroagePools.Items) < 1 {
	// 	return nil, fmt.Errorf("storage (%s) doesn't have any pool", storageId)
	// }
	if stype == sv1.LocalStorage && len(stroagePools.Items) < 1 {
		glog.V(4).Infof("local storage (%s) doesn't have any pools : ", storageId)
		spool := &sv1.StoragePool{
			ConnectorId: storageId,
			Id:          sv1.DefaultPoolDir,
		}
		return spool, nil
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
	}

	// v.tasks[storage.DELETE_VOLUME] = []*action.Action{&MakeNewDeleter, &StorageVolumeRemove,	&UpdateAssemblyVolume, &RemoveApiVolume}

}

//
// Start a virtual machine
//
func (v *VirtletManager) Start(in rioruntime.InstanceID) error {
	glog.V(2).Infof("Start Machine called for Machine ID: %s", in.ID)
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return err
	}
	return machine.Start(in)
}

//
// Stop a virtual machine
//
func (v *VirtletManager) Stop(in rioruntime.InstanceID) error {
	// if err := v.libvirtVirtualizationTool.Stop(in.ID, time.Duration(in.Timeout)*time.Second); err != nil {
	// 	glog.Errorf("Error when stopping machine %s: %v", id, err)
	// 	return err
	// }
	//
	// glog.V(2).Info("Sending stop response for machineID: %s", in.ID)
	return nil
}

//
// force Stop a virtual machine
//
func (v *VirtletManager) ForceStop(in rioruntime.InstanceID) error {
	// if err := v.libvirtVirtualizationTool.Stop(in.ID, time.Duration(in.Timeout)*time.Second); err != nil {
	// 	glog.Errorf("Error when stopping machine %s: %v", id, err)
	// 	return err
	// }
	//
	// glog.V(2).Info("Sending stop response for machineID: %s", in.ID)
	return nil
}

func (v *VirtletManager) Reboot(in rioruntime.InstanceID) error {
	// if err := v.libvirtVirtualizationTool.Reboot(in.ID, 10*time.Second); err != nil {
	// 	glog.Errorf("Error when stopping machine %s: %v", id, err)
	// 	return err
	// }
	//
	// glog.V(2).Info("Sending stop response for machineID: %s", in.ID)
	return nil
}

//
// Delete a virtual machine
//
func (v *VirtletManager) DeleteMachine(in *rioruntime.MachineConfig) error {
	// glog.V(2).Infof("Delete machine called for machineID: %s", in.ContainerId)
	// glog.V(3).Infof("Delete machine: %s", spew.Sdump(in))
	//
	// if err := v.libvirtVirtualizationTool.RemoveContainer(in.ContainerId); err != nil {
	// 	glog.Errorf("Error when removing machine '%s': %v", in.ContainerId, err)
	// 	return nil, err
	// }

	return nil
}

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

func (v *VirtletManager) Type() string {
	return ""
}

func (v *VirtletManager) Version() (rioruntime.Version, error) {
	return nil, nil
}

func (v *VirtletManager) APIVersion() (rioruntime.Version, error) {
	return nil, nil
}

func (v *VirtletManager) Status() (*rioruntime.RuntimeStatus, error) {
	return nil, nil
}

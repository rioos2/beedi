/* Copyright (c) 2018 Rio Advancement Inc. */

package machines

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	acs "gitlab.com/rioos/beedi/pkg/nodelet/actions"
	libvirtmanager "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/manager"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

const (
	runtimeAPIVersion       = "0.1.0"
	runtimeName             = "virtlet"
	runtimeVersion          = "0.1.0"
	defaultDownloadProtocol = "https"
	defaultVncProtocal      = "http"
)

type VirtletManager struct {
	runtimes           map[rioruntime.VirtServer]rioruntime.Machines
	aranClient         clientset.Interface
	storageTasks       map[string][]*action.Action
	oSInterface        rioruntime.OSInterface
	contextDir         string
	contextStoragePath string
	internalDNS        string
	volumePluginMgr    vol.VolumePluginMgr
	eventRecorder      record.EventRecorder
}

var _ rioruntime.RuntimeMachine = &VirtletManager{}
var _ rioruntime.VolumeInterface = &VirtletManager{}
var _ rioruntime.Machines = &VirtletManager{}

func NewMachineVirtletMananger(
	aranClient clientset.Interface,
	libvirtUri, poolName, downloadProtocol, rawDevices, hostIP, contextDir string,
	volumePlugins []vol.VolumePlugin,
	internalDns string,
	oSInterface rioruntime.OSInterface,
) (rioruntime.Provisioner, error) {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})
	eventRecorder := eventBroadcaster.NewRecorder(api.Scheme, v1.EventSource{Component: "assembly-job"})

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
		aranClient:    aranClient,
		contextDir:    contextDir,
		internalDNS:   internalDns,
		runtimes:      map[rioruntime.VirtServer]rioruntime.Machines{rioruntime.Libvirt: server},
		eventRecorder: eventRecorder,
		oSInterface:   oSInterface,
	}

	if err := virt.volumePluginMgr.InitPlugins(volumePlugins, virt); err != nil {
		return nil, fmt.Errorf("Could not initialize volume plugins for virtlet: %v", err)
	}
	if virt.contextStoragePath == "" {
		virt.contextStoragePath = filepath.Join(defaultLocalPath, sv1.VmPathSuffix)
	}
	err = virt.mkdir(virt.contextStoragePath)
	if err != nil {
		// return nil, err
	}

	virt.init()

	return virt, nil
}

func (v *VirtletManager) CreateMachine(config *rioruntime.MachineConfig) (string, error) {
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return "", err
	}

	id, err := machine.CreateMachine(config)
	if err != nil {
		return "", err
	}
	legacyLogSymlink := legacyLogSymlink(config.Account, config.Id, config.DomainUUID)
	machineSourcePath := machineSourcePath(config.Name)
	if err := v.oSInterface.Symlink(machineSourcePath, legacyLogSymlink); err != nil {
		glog.Warningf("Failed to create legacy symbolic link (%s) to machine (%s) log, err: %v", machineSourcePath, config.Id, err)
	}
	return id, nil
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

func (v *VirtletManager) CreatePrimaryVolume(config *rioruntime.MachineConfig) (*rioruntime.Volume, *sv1.StoragePool, error) {
	task := acs.CLONE_IMAGE
	volumes := &rioruntime.Volumes{}
	region := config.Region
	dc, err := v.getDatacenter(region)
	if err != nil {
		return nil, nil, err
	}
	storageId := dc.Storage
	storage, err := v.getStorage(storageId)
	if err != nil {
		return nil, nil, err
	}

	if !v.isStorageConnectorReady(storage) {
		return nil, nil, fmt.Errorf("storage connector not ready : %s", storage.Status.Message)
	}

	stgPool, err := v.filerStoragePools(storageId, config.PrimaryDiskSize, storage.Type)
	if err != nil {
		return nil, stgPool, err
	}

	if stgPool.ObjectMeta.Labels == nil || stgPool.ObjectMeta.Labels[v1.RioosAssemblyStorageType] == "" {
		stgPool.ObjectMeta.Labels = map[string]string{v1.RioosAssemblyStorageType: string(storage.Type)}
	}

	plugin, err := v.findProvisionablePlugin(storage.Type)
	if err != nil {
		return nil, stgPool, err
	}

	actions, err := v.getTask(task)
	if err != nil {
		return nil, stgPool, err
	}

	pipeline := action.NewPipeline(actions...)

	args := acs.RunActionsArgs{
		Storage:     storage,
		StoragePool: stgPool,
		Provisioner: plugin,
		CloneImage:  config.Image,
		Volumes:     volumes,
		AssemblyId:  config.Id,
		AccountId:   config.Account,
		VMsize:      config.PrimaryDiskSize,
		Recorder:    v.eventRecorder,
	}

	glog.V(4).Infof("--- create storage pool pipeline (%s) for storage pool (%s) \n", task, stgPool.Id)
	err = pipeline.Execute(args)
	if err != nil || len(*volumes) == 0 {
		glog.V(4).Infof("--- create storage pool pipeline failed (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err)

		return nil, stgPool, err
	}
	glog.V(4).Infof("--- create storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)
	volume := (*volumes)[0]
	if size, err := strconv.Atoi(config.PrimaryDiskSize); err == nil {
		volume.SizeInMB = int64(size)
	}

	return &volume, stgPool, nil
}

func (v *VirtletManager) RemoveVolumes(volumes []v1.Volume) error {
	glog.V(4).Infof("Remove volumes from storage pool \n")
	task := acs.REMOVE_VOLUME
	for _, volum := range volumes {
		volume := &volum
		glog.V(4).Infof("Remove volume (%s) from storage pool \n", volume.Target)
		// TODO: temporary fix for get storage pool data
		// have to get from api directly
		poolID := volume.OwnerId("StoragePool")
		connectorID := volume.OwnerId("StorageConnector")
		stgList, err := v.getStoragePools(connectorID)
		if err != nil {
			return err
		}
		storage, err := v.getStorage(connectorID)
		if err != nil {
			return err
		}

		stgPool := &sv1.StoragePool{}
		for _, pool := range stgList.Items {
			if pool.Id == poolID {
				stgPool = &pool
				break
			}
		}

		plugin, err := v.findProvisionablePlugin(storage.Type)
		if err != nil {
			return err
		}

		actions, err := v.getTask(task)
		if err != nil {
			return err
		}

		pipeline := action.NewPipeline(actions...)

		args := acs.RunActionsArgs{
			Storage:     storage,
			StoragePool: stgPool,
			Provisioner: plugin,
			RemoveImage: volume.Target,
			Recorder:    v.eventRecorder,
		}

		glog.V(4).Infof("Remove volume from storage pool pipeline (%s) for storage pool (%s) \n", task, stgPool.Id)
		err = pipeline.Execute(args)
		if err != nil {
			glog.V(4).Infof("Remove volume from storage pool pipeline failed (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err)
			return err
		}
		if err := v.removeVolume(volume.Id); err != nil {
			glog.V(4).Infof("Remove volume from api server (%s) \n --> %s", volume.Id, err)
		}
		glog.V(4).Infof("Remove volume from storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)

	}
	return nil
}

func (v *VirtletManager) RemoveContextISO(assemblyId string) error {
	return v.removeISO(assemblyId)
}

func (v *VirtletManager) CreateContextISO(config *rioruntime.MachineConfig) (*rioruntime.Volume, error) {
	labels := map[string]string{}
	config.Labels[rioruntime.RioosInternalDnsServer] = v.internalDNS
	for k, val := range config.Labels {
		labels[k] = val
	}

	isoPath, isoSize, err := v.createISO(config.Id, labels)
	if err != nil {
		return nil, err
	}

	volume := &rioruntime.Volume{}
	volume.StorageType = sv1.LocalStorage.String()
	volume.VolumeId = 0
	volume.VolumeType = v1.Device(isoPath)
	volume.VolumePath = isoPath
	volume.SizeInMB = isoSize

	return volume, nil
}

func (v *VirtletManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	stype := stgtype.String()
	plugin, err := v.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil {
		if !strings.HasPrefix(stype, "rioos.sh/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("storage type doesn't have prefix rioos.sh/")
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

func (v *VirtletManager) removeVolume(id string) error {
	err := v.aranClient.CoreV1().Volumes().Delete(id, &metav1.DeleteOptions{})
	if err != nil {
		return err
	}
	return nil
}

func (v *VirtletManager) filerStoragePools(storageId, requireSize string, stype sv1.StorageType) (*sv1.StoragePool, error) {
	// filter storage bool based on label support like development team / infra
	stroagePools, err := v.getStoragePools(storageId)
	// temp fix untime error message parsing
	if err != nil && !strings.Contains(err.Error(), "the server could not find the requested resource") {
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
	dcList, err := v.aranClient.DatacenterV1().Datacenters().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	for _, item := range dcList.Items {
		if item.Name == id {
			return &item, nil
		}
	}
	return nil, fmt.Errorf("cloud not find region (%s)", id)
	// return v.aranClient.DatacenterV1().Datacenters().Get(id, metav1.GetOptions{})
}

func (v *VirtletManager) getStoragePools(scid string) (*sv1.StoragePoolList, error) {
	return v.aranClient.StorageV1().StoragePools().List(scid)
}

func (v *VirtletManager) getStoragePool(scid string) (*sv1.StoragePool, error) {
	return v.aranClient.StorageV1().StoragePools().Get(scid, metav1.GetOptions{})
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
		&acs.ImageSizeValidation,
		&acs.CloneSourceImage,
		&acs.ResizeImageVolume,
	}

	v.storageTasks[acs.REMOVE_VOLUME] = []*action.Action{&acs.MakeNewConnector, &acs.RemoveStorageVolume}

}

//
// Start a virtual machine
//
func (v *VirtletManager) Start(in rioruntime.InstanceID) error {
	glog.V(2).Infof("start machine called for Machine ID: %s", in.ID)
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
	glog.V(2).Infof("stop machine called for Machine ID: %s", in.ID)
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return err
	}
	return machine.Stop(in)
}

//
// force Stop a virtual machine
//
func (v *VirtletManager) ForceStop(in rioruntime.InstanceID) error {
	glog.V(2).Infof("force stop machine called for Machine ID: %s", in.ID)
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return err
	}
	return machine.ForceStop(in)
}

func (v *VirtletManager) Reboot(in rioruntime.InstanceID) error {
	glog.V(2).Infof("force stop machine called for Machine ID: %s", in.ID)
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return err
	}
	return machine.Reboot(in)
}

func (v *VirtletManager) GetAssemblys(all bool) ([]*rioruntime.Assembly, error) {
	glog.V(2).Infof("Get all machine active")
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return nil, err
	}
	return machine.GetAssemblys(all)
}

func (v *VirtletManager) DeleteMachine(config *rioruntime.MachineConfig) error {
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return err
	}

	if err := machine.DeleteMachine(config); err != nil {
		return err
	}

	legacyLogSymlink := legacyLogSymlink(config.Account, config.Id, config.DomainUUID)

	if err := v.oSInterface.Remove(legacyLogSymlink); err != nil && !os.IsNotExist(err) {
		glog.Warningf("Failed to remove machine (%s) log legacy symbolic link (%s), err: %v", config.Id, legacyLogSymlink, err)
	}

	return nil
}

func (v *VirtletManager) ResizeMachine(config *rioruntime.MachineConfig) error {
	machine, err := v.findMachineProvision(v.getServer())
	if err != nil {
		return err
	}
	return machine.ResizeMachine(config)
}

//
// Delete a virtual machine
//
// func (v *VirtletManager) DeleteMachine(in *rioruntime.MachineConfig) error {
// glog.V(2).Infof("Delete machine called for machineID: %s", in.ContainerId)
// glog.V(3).Infof("Delete machine: %s", spew.Sdump(in))
//
// if err := v.libvirtVirtualizationTool.RemoveContainer(in.ContainerId); err != nil {
// 	glog.Errorf("Error when removing machine '%s': %v", in.ContainerId, err)
// 	return nil, err
// }

// return nil
// }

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

func (v *VirtletManager) ForceDeleteMachine() error {
	glog.V(4).Infof("force delete was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) CreateBackup() error {
	glog.V(4).Infof("CreateBackup was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) DeleteBackup() error {
	glog.V(4).Infof("DeleteBackup was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) CreateSnapshot() error {
	glog.V(4).Infof("CreateSnapshot was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) DeleteSnapshot() error {
	glog.V(4).Infof("DeleteSnapshot was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) RevertSnapshot() error {
	glog.V(4).Infof("RevertSnapshot was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) AttachNetwork() error {
	glog.V(4).Infof("AttachNetwork was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) DettachNetwork() error {
	glog.V(4).Infof("DetachNetwork was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) AttachDisk() error {
	glog.V(4).Infof("AttchDisk was not implemented")
	return fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) DetachDisk() error {
	glog.V(4).Infof("DetachDisk was not implemented")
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
	return nil, fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) APIVersion() (rioruntime.Version, error) {
	return nil, fmt.Errorf("not yet implemented")
}

func (v *VirtletManager) Status() (*rioruntime.RuntimeStatus, error) {
	return nil, fmt.Errorf("not yet implemented")
}

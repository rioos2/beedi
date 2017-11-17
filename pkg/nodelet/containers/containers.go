/* Copyright (c) 2017 RioCorp Inc. */

package containers

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/golang/glog"
	// "gitlab.com/rioos/beedi/pkg/action"
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	// acs "gitlab.com/rioos/beedi/pkg/nodelet/actions"
	utilexec "gitlab.com/rioos/beedi/pkg/util/exec"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	vol "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	cadvisorapi "github.com/google/cadvisor/info/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// "gitlab.com/rioos/beedi/pkg/credentialprovider"
	internalapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri"
	rioassembly "gitlab.com/rioos/beedi/pkg/nodelet/assembly"
	// runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	// "gitlab.com/rioos/beedi/pkg/nodelet/container/images"
	// "gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim"
	dockerremote "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/remote"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network"
	proberesults "gitlab.com/rioos/beedi/pkg/nodelet/container/prober/results"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/remote"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server"
	docker "gitlab.com/rioos/beedi/pkg/nodelet/containers/docker"
	"gitlab.com/rioos/beedi/pkg/nodelet/containers/rkt"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	// "gitlab.com/rioos/beedi/pkg/nodelet/container/server/stats"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/streaming"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

const (
	runtimeAPIVersion       = "0.1.0"
	runtimeName             = "virtlet"
	runtimeVersion          = "0.1.0"
	defaultDownloadProtocol = "https"
	defaultVncProtocal      = "http"
)

type CEngineManager struct {
	runtimes        map[rioruntime.VirtServer]rioruntime.ContainerRuntime
	aranClient      clientset.Interface
	volumePluginMgr vol.VolumePluginMgr
}

type Config struct {
	ImageBackOff          *flowcontrol.Backoff
	RuntimeHelper         rioruntime.RuntimeHelper
	ContainerRefManager   *rioruntime.RefManager
	RealOS                rioruntime.OSInterface
	VolumePlugins         []vol.VolumePlugin
	MachineInfo           *cadvisorapi.MachineInfo
	HairpinMode           componentconfig.HairpinMode
	SerializeImagePulls   bool
	RegistryPullQPS       float32
	RegistryBurst         int
	RuntimeRequestTimeout time.Duration
	AssemblyManager       rioassembly.Manager
	LivenessManager       proberesults.Manager
	Recorder              record.EventRecorder
	HairpinVeth           componentconfig.HairpinMode
	NetworkPlugin         network.NetworkPlugin
	ContainerRuntime      string
}

func NewContainerEngineMananger(
	aranClient clientset.Interface,
	config *Config,
	dockerConfig *dockershim.Config,
	rktconfig *rkt.Config,
) (rioruntime.Runtime, error) {
	// rktnetes cannot be run with CRI.
	runtimes := make(map[rioruntime.VirtServer]rioruntime.ContainerRuntime, 0)
	if strings.Contains(config.ContainerRuntime, nodetypes.DockerContainerRuntime) {
		dserver, err := newDocker(aranClient, config, dockerConfig)
		if err != nil {
			glog.V(4).Infof("error start docker engine server : %v", err)
			return nil, err
		}
		runtimes[rioruntime.Docker] = dserver
	}
	if strings.Contains(config.ContainerRuntime, nodetypes.RktContainerRuntime) {
		rserver, err := newRkt(config, rktconfig)
		if err != nil {
			glog.V(4).Infof("error start rkt engine server : %v", err)
			return nil, err
		}
			runtimes[rioruntime.Rocket] =rserver
	}

	cmanager := &CEngineManager{
		runtimes: runtimes,
		aranClient: aranClient,
	}
	// volumePluginMgr vol.VolumePluginMgr

	return cmanager, nil
}

func newDocker(aranClient clientset.Interface, config *Config, dockerConfig *dockershim.Config) (rioruntime.ContainerRuntime, error) {
	// Create and start the CRI shim running as a grpc server.
	streamingConfig := getStreamingConfig(dockerConfig.StreamIdleTimeout, dockerConfig.TlsOp)
	ds, err := dockershim.NewDockerService(
		dockerConfig.DockerClient,
		dockerConfig.SeccompProfileRoot,
		dockerConfig.AssemblySandboxImage,
		streamingConfig,
		dockerConfig.NetworkPluginSettings,
		dockerConfig.RuntimeCgroups,
		dockerConfig.CgroupDriver,
		dockerConfig.DockerExecHandlerName,
		dockerConfig.DockershimRootDirectory,
		dockerConfig.DockerDisableSharedPID)
	if err != nil {
		return nil, err
	}
	if err := ds.Start(); err != nil {
		glog.V(4).Infof("DockerService start Error : %v", err)
		return nil, err

	}
	// For now, the CRI shim redirects the streaming requests to the
	// nodelet, which handles the requests using DockerService..
	// nlet.criHandler = ds used for ListenAndServe

	// The unix socket for nodelet <-> dockershim communication.
	glog.V(5).Infof("RemoteRuntimeEndpoint: %q, RemoteImageEndpoint: %q", dockerConfig.RemoteRuntimeEndpoint, dockerConfig.RemoteImageEndpoint)
	glog.V(2).Infof("Starting the GRPC server for the docker CRI shim.")
	server := dockerremote.NewDockerServer(dockerConfig.RemoteRuntimeEndpoint, ds)
	if err := server.Start(); err != nil {
		glog.V(4).Infof("Remote Docker Service Start Error : %v", err)
		return nil, err
	}

	runtimeService, imageService, err := getRuntimeAndImageServices(dockerConfig.RemoteRuntimeEndpoint, dockerConfig.RemoteImageEndpoint, config.RuntimeRequestTimeout)
	if err != nil {
		return nil, err
	}

	httpClient := &http.Client{}
	return docker.NewRioGenericRuntimeManager(
		aranClient,
		rioruntime.FilterEventRecorder(config.Recorder),
		config.LivenessManager,
		config.ContainerRefManager,
		config.MachineInfo,
		config.AssemblyManager,
		rioruntime.RealOS{},
		config.RuntimeHelper,
		httpClient,
		config.ImageBackOff,
		config.SerializeImagePulls,
		config.RegistryPullQPS,
		config.RegistryBurst,
		dockerConfig.CpuCFSQuota,
		runtimeService,
		imageService,
	)
}

func newRkt(config *Config, rktConfig *rkt.Config) (rioruntime.ContainerRuntime, error) {
	httpClient := &http.Client{}
	return rkt.New(
		rktConfig,
		config.RuntimeHelper,
		config.Recorder,
		config.ContainerRefManager,
		config.AssemblyManager,
		config.LivenessManager,
		httpClient,
		config.NetworkPlugin,
		config.HairpinMode == config.HairpinVeth,
		utilexec.New(),
		rioruntime.RealOS{},
		config.ImageBackOff,
		config.SerializeImagePulls,
		config.RegistryPullQPS,
		config.RegistryBurst,
		config.RuntimeRequestTimeout,
	)
}

func (v *CEngineManager) DeployAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {

	glog.V(4).Infof("start virtlet mananger machine deploy : %v", assembly.Name)

	containerConf := converter.NewContainer().ConvertAssemblyToContainer(assembly)

	provisioner, err := v.findContainerProvision(v.getEnginge())
	if err != nil {
		// return err
	}

	instanceId, err := provisioner.CreateContainer(containerConf, pullSecrets, backOff)
	if err != nil {
		glog.V(4).Infof("failed to create container %s on %s  : %v", assembly.Name,instanceId.Type, err)
		assembly.Status.Phase = v1.AssemblyFailed
		assembly.Status.Reason = err.Error()
		// return err
	} else {
		assembly.InstanceId = instanceId.ID
		assembly.Status.Phase = v1.AssemblyRunning
		assembly.Status.Reason = "assembly created successfully"
		// update vmid assembly instance_id field
		if err := v.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("failed to update assembly %s  internalID %s : %v", assembly.Name, instanceId.ID, err)
		}
	}


	if err := v.updateAssemblyStatus(assembly, nil); err != nil {
		glog.V(4).Infof("failed to update assembly %s status %v : %v", assembly.Name, v1.AssemblySucceeded, err)
	}
}

func (c *CEngineManager) getAssemblyFactory(id string) (*v1.AssemblyFactory, error) {
	return c.aranClient.CoreV1().AssemblyFactorys().Get(id, metav1.GetOptions{})
}

func (v *CEngineManager) DeployService(service *v1.Service, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {
	glog.V(4).Infof("start mananger for container deploy : %v", service.Name)
  assemblyfactory, err := v.getAssemblyFactory(service.Spec.Selector[v1.RioOsAssemblyFactoryId])
  if err != nil {
		return
	}
	containerConfig := converter.NewContainer().ConvertServiceToContainer(service, assemblyfactory)

	cond := &v1.ServiceCondition{
		ConditionType:      v1.ServiceLBInitializing,
		Message:            "Service initializing",
		Status:             v1.ConditionTrue,
		Reason:             "",
		LastTransitionTime: metav1.Now().String(),
		LastProbeTime:      metav1.Now().String(),
	}
		container, err := v.findContainerProvision(v.getEnginge())
		if err != nil {
			glog.V(4).Infof("failed to provision service %s condition %v ", service.Name, v1.ServiceInitializing)
			return
		}
	cid, err := container.CreateContainer(containerConfig, pullSecrets, backOff)
	if err := v.updateServiceStatus(service, cond); err != nil {
		glog.V(4).Infof("failed to update service %s condition %v ", service.Name, v1.ServiceInitializing)
	}

	if err != nil {
		service.Status.Phase = v1.ServiceFailed
		service.Status.Reason = err.Error()
		glog.V(4).Infof("failed to update service %s internalID %v : %v", service.Name, cid , err)
	} else {

		service.Spec.Selector[v1.RioOSServiceInstanceId] = cid.ID

		service.Status.Phase = v1.ServiceSucceeded
		service.Status.Reason = "Service created successfully"
		if err := v.updateService(service); err != nil {
			glog.V(4).Infof("failed to update service %s internalID %v : %v", service.Name, cid , err)
		}
	}

	if err := v.updateServiceStatus(service, nil); err != nil {
		glog.V(4).Infof("failed to update service %s status %v : %v", service.Name, v1.ServiceSucceeded, err)
	}
}

// TODO: have to choose engine based on some algorithm
func (v *CEngineManager) getEnginge() string {
	// now temporary fix use default docker
   return "docker"
}

func (v *CEngineManager) findContainerProvision(engine string) (rioruntime.ContainerRuntime, error) {
	if prov, found := v.runtimes[rioruntime.VirtServer(engine)]; found {
		return prov, nil
	}
	return nil, fmt.Errorf("could not found the machine provisioner (%s) ", engine)
}

// func (v *CEngineManager) createPrimaryVolume(assembly *v1.Assembly) ([]*rioruntime.Volume, error) {
// 	task := acs.CLONE_IMAGE
// 	volumes := make([]*rioruntime.Volume, 0)
// 	region := assembly.Region()
// 	dc, err := v.getDatacenter(region)
// 	if err != nil {
// 		return volumes, err
// 	}
// 	storageId := dc.Storage
// 	storage, err := v.getStorage(storageId)
// 	if err != nil {
// 		return volumes, err
// 	}
//
// 	stgPool, err := v.filerStoragePools(storageId, assembly.Storage())
// 	if err != nil {
// 		return volumes, err
// 	}
//
// 	if !v.isStorageConnectorReady(storage) {
// 		return volumes, fmt.Errorf("storage connector not ready : %s", storage.Status.Message)
// 	}
//
// 	plugin, err := v.findProvisionablePlugin(storage.Type)
// 	if err != nil {
// 		return volumes, err
// 	}
//
// 	actions, err := v.getTask(task)
// 	if err != nil {
// 		return volumes, err
// 	}
//
// 	pipeline := action.NewPipeline(actions...)
// 	args := acs.RunActionsArgs{
// 		Storage:     storage,
// 		StoragePool: stgPool,
// 		Provisioner: plugin,
// 		Assembly:    assembly,
// 	}
//
// 	err = pipeline.Execute(args)
// 	if err != nil {
// 		glog.V(4).Infof("--- create storage pool pipeline (%s) for storage pool (%s) \n --> %s", task, stgPool.Id, err)
// 		return volumes, err
// 	}
// 	storageType := plugin.GetPluginName()
// 	for _, volume := range assembly.Volumes {
// 		vlm := &rioruntime.Volume{
// 			VolumeType:  volume.VolumeType,
// 			StorageType: storageType,
// 			VolumePath:  volume.VolumeTarget,
// 			SizeInMB:    volume.SizeInMB,
// 			VolumeId:    volume.Id,
// 		}
// 		volumes = append(volumes, vlm)
// 	}
//
// 	glog.V(4).Infof("--- create storage pool pipeline (%s) for pool (%s)OK", task, stgPool.Name)
// 	return volumes, nil
// }

func (v *CEngineManager) updateAssembly(assembly *v1.Assembly) error {
	_, err := v.aranClient.CoreV1().Assemblys().Update(assembly)
	return err
}

func (v *CEngineManager) updateAssemblyStatus(assembly *v1.Assembly, cond *v1.AssemblyCondition) error {
	if cond != nil {
		assembly.RemoveOldCondition(cond.ConditionType)
		assembly.Status.Conditions = append(assembly.Status.Conditions, *cond)
	}
	_, err := v.aranClient.CoreV1().Assemblys().UpdateStatus(assembly)
	return err
}

func (v *CEngineManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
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

func (v *CEngineManager) getStorage(id string) (*sv1.Storage, error) {
	storage, err := v.aranClient.StorageV1().Storages().Get(id, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	return storage, nil
}

func (v *CEngineManager) filerStoragePools(storageId, requireSize string) (*sv1.StoragePool, error) {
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

func (v *CEngineManager) isStorageConnectorReady(storage *sv1.Storage) bool {
	return strings.ToLower(string(storage.Status.Phase)) == "ready"
}

func (v *CEngineManager) isStorageAvail(pool sv1.StoragePool, requireSize string) bool {
	return true
}

func (v *CEngineManager) getDatacenter(id string) (*dcv1.Datacenter, error) {
	return v.aranClient.DatacenterV1().Datacenters().Get(id, metav1.GetOptions{})
}

func (v *CEngineManager) getStoragePools(scid string) (*sv1.StoragePoolList, error) {
	return v.aranClient.StorageV1().StoragePools().List(scid)
}


func (c *CEngineManager) updateService(service *v1.Service) error {
	_, err := c.aranClient.CoreV1().Services().Update(service)
	return err
}

func (c *CEngineManager) updateServiceStatus(service *v1.Service, cond *v1.ServiceCondition) error {
	if cond != nil {
		service.RemoveOldCondition(cond.ConditionType)
		service.Status.Conditions = append(service.Status.Conditions, *cond)
	}
	_, err := c.aranClient.CoreV1().Services().UpdateStatus(service)
	return err
}

// func (v *CEngineManager) getTask(name string) ([]*action.Action, error) {
// 	var ok bool
// 	actions := make([]*action.Action, 0)
// 	actions, ok = v.storageTasks[name]
// 	if !ok {
// 		return actions, fmt.Errorf("No such task (%s) group initialized", name)
// 	}
// 	return actions, nil
// }

//
// Start a virtual machine
//
func (v *CEngineManager) Start(in string) error {

	return nil
}

// //
// // Stop a virtual machine
// //
// func (v *CEngineManager) Stop(id string) (*runtimeapi.StopContainerResponse, error) {
// 	glog.V(2).Infof("StopContainer called for Container ID: %s", id)
// 	glog.V(3).Infof("StopContainer: %s", spew.Sdump(in))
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
// func (v *CEngineManager) DeleteContainer(in *runtimeapi.RemoveContainerRequest) (*runtimeapi.RemoveContainerResponse, error) {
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
// func (v *CEngineManager) ListContainers(in *runtimeapi.ListContainersRequest) (*runtimeapi.ListContainersResponse, error) {
// 	filter := in.GetFilter()
// 	glog.V(3).Infof("Listing machines with filter: %s", spew.Sdump(filter))
// 	glog.V(3).Infof("ListContainers: %s", spew.Sdump(in))
// 	containers, err := v.libvirtVirtualizationTool.ListContainers(filter)
// 	if err != nil {
// 		glog.Errorf("Error when listing machines with filter %s: %v", spew.Sdump(filter), err)
// 		return nil, err
// 	}
// 	response := &runtimeapi.ListContainersResponse{Containers: containers}
// 	glog.V(3).Infof("ListContainers response:\n%s\n", spew.Sdump(response))
// 	return response, nil
// }
//
// //
// // Get a particular virtual machine status
// //
// func (v *CEngineManager) ContainerStatus(in *runtimeapi.ContainerStatusRequest) (*runtimeapi.ContainerStatusResponse, error) {
// 	glog.V(3).Infof("ContainerStatus: %s", spew.Sdump(in))
// 	status, err := v.libvirtVirtualizationTool.ContainerStatus(in.ContainerId)
// 	if err != nil {
// 		glog.Errorf("Error when getting machine '%s' status: %v", in.ContainerId, err)
// 		return nil, err
// 	}
//
// 	response := &runtimeapi.ContainerStatusResponse{Status: status}
// 	glog.V(3).Infof("ContainerStatus response: %s", spew.Sdump(response))
// 	return response, nil
// }

func (v *CEngineManager) DeleteContainer(vmid *rioruntime.ContainerConfig) error {
	return nil
}
func (v *CEngineManager) StartContainer(vmid string) error {
	return nil
}
func (v *CEngineManager) StopContainer(vmid string) error {
	return nil
}

//
// delete virtual machine
//
func (v *CEngineManager) ForceDeleteContainer() error {
	glog.V(3).Infof("Container ForceDelete not implemented")
	return nil
}

func (v *CEngineManager) ForceStopContainer() error {
	glog.V(3).Infof("Container ForceStop not implemented")
	return nil
}

func (v *CEngineManager) CreateBackup() error {
	glog.V(3).Infof("CreateBackup was not implemented")
	return nil
}

func (v *CEngineManager) DeleteBackup() error {
	glog.V(3).Infof("DeleteBackup was not implemented")
	return nil
}

func (v *CEngineManager) CreateSnapshot() error {
	glog.V(3).Infof("CreateSnapshot was not implemented")
	return nil
}

func (v *CEngineManager) DeleteSnapshot() error {
	glog.V(3).Infof("DeleteSnapshot was not implemented")
	return nil
}

func (v *CEngineManager) RevertSnapshot() error {
	glog.V(3).Infof("RevertSnapshot was not implemented")
	return nil
}

func (v *CEngineManager) AttachNetwork() error {
	glog.V(3).Infof("AttachNetwork was not implemented")
	return nil
}

func (v *CEngineManager) DettachNetwork() error {
	glog.V(3).Infof("DetachNetwork was not implemented")
	return nil
}

func (v *CEngineManager) AttachDisk() error {
	glog.V(3).Infof("AttchDisk was not implemented")
	return nil
}

func (v *CEngineManager) DetachDisk() error {
	glog.V(3).Infof("DetachDisk was not implemented")
	return nil
}


func getRuntimeAndImageServices(remoteRuntimeEndpoint, remoteImageEndpoint string, requestDuration time.Duration) (internalapi.RuntimeService, internalapi.ImageManagerService, error) {
	rs, err := remote.NewRemoteRuntimeService(remoteRuntimeEndpoint, requestDuration)
	if err != nil {
		return nil, nil, err
	}
	is, err := remote.NewRemoteImageService(remoteImageEndpoint, requestDuration)
	if err != nil {
		return nil, nil, err
	}
	return rs, is, err
}

// Gets the streaming server configuration to use with in-process CRI shims.
func getStreamingConfig(streamIdleTimeout time.Duration, tlsOp *server.TLSOptions) *streaming.Config {
	config := &streaming.Config{
		// Use a relative redirect (no scheme or host).
		BaseURL: &url.URL{
			Path: "/cri/",
		},
		StreamIdleTimeout:               streamIdleTimeout,
		StreamCreationTimeout:           streaming.DefaultConfig.StreamCreationTimeout,
		SupportedRemoteCommandProtocols: streaming.DefaultConfig.SupportedRemoteCommandProtocols,
		SupportedPortForwardProtocols:   streaming.DefaultConfig.SupportedPortForwardProtocols,
	}
	if tlsOp != nil {
		config.TLSConfig = tlsOp.Config
	}
	return config
}

func (c *CEngineManager) PullImage(image rioruntime.ImageSpec, pullSecrets []v1.Secret) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}

// GetImageRef gets the reference (digest or ID) of the image which has already been in
// the local storage. It returns ("", nil) if the image isn't in the local storage.
func (c *CEngineManager) GetImageRef(image rioruntime.ImageSpec) (string, error) {
	return "", fmt.Errorf("not yet implemented")
}

// Gets all images currently on the machine.
func (c *CEngineManager) ListImages() ([]rioruntime.Image, error) {
	return nil, fmt.Errorf("not yet implemented")
}

// Removes the specified image.
func (c *CEngineManager) RemoveImage(image rioruntime.ImageSpec) error {
	return fmt.Errorf("not yet implemented")
}

// Returns Image statistics.
func (c *CEngineManager) ImageStats() (*rioruntime.ImageStats, error) {
	return nil, fmt.Errorf("not yet implemented")
}

func (c *CEngineManager) Type() string {
	return ""
}

func (c *CEngineManager) Version() (rioruntime.Version, error) {
	return nil, nil
}

func (c *CEngineManager) APIVersion() (rioruntime.Version, error) {
	return nil, nil
}

func (c *CEngineManager) Status() (*rioruntime.RuntimeStatus, error) {
	return nil, nil
}

/* Copyright (c) 2018 Rio Advancement Inc. */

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
	// converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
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
	"gitlab.com/rioos/beedi/pkg/nodelet/container/remote"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server"
	docker "gitlab.com/rioos/beedi/pkg/nodelet/containers/docker"
	"gitlab.com/rioos/beedi/pkg/nodelet/containers/rkt"
	proberesults "gitlab.com/rioos/beedi/pkg/nodelet/prober/results"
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
	runtimes        map[rioruntime.VirtServer]rioruntime.Containers
	aranClient      clientset.Interface
	volumePluginMgr vol.VolumePluginMgr
	insternalDNS    string
	criHandler      http.Handler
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
	InsternalDNS          string
}

var _ rioruntime.RuntimeContainer = &CEngineManager{}
var _ rioruntime.RuntimeGetters = &CEngineManager{}
var _ rioruntime.Containers = &CEngineManager{}

func NewContainerEngineMananger(
	aranClient clientset.Interface,
	config *Config,
	dockerConfig *dockershim.Config,
	rktconfig *rkt.Config,
) (rioruntime.Provisioner, error) {
	// rktnetes cannot be run with CRI.
	cmanager := &CEngineManager{
		aranClient:   aranClient,
		insternalDNS: config.InsternalDNS,
	}

	runtimes := make(map[rioruntime.VirtServer]rioruntime.Containers, 0)
	if strings.Contains(config.ContainerRuntime, nodetypes.DockerContainerRuntime) {
		dserver, ds, err := newDocker(aranClient, config, dockerConfig)
		if err != nil {
			glog.V(4).Infof("error start docker engine server : %v", err)
			return nil, err
		}
		runtimes[rioruntime.Docker] = dserver
		cmanager.criHandler = ds

	}
	if strings.Contains(config.ContainerRuntime, nodetypes.RktContainerRuntime) {
		rserver, err := newRkt(config, rktconfig)
		if err != nil {
			glog.V(4).Infof("error start rkt engine server : %v", err)
			return nil, err
		}
		runtimes[rioruntime.Rocket] = rserver
	}
	cmanager.runtimes = runtimes

	return cmanager, nil
}

func newDocker(aranClient clientset.Interface, config *Config, dockerConfig *dockershim.Config) (rioruntime.Containers, dockershim.DockerService, error) {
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
		return nil, ds, err
	}
	if err := ds.Start(); err != nil {
		glog.V(4).Infof("DockerService start Error : %v", err)
		return nil, ds, err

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
		return nil, ds, err
	}

	runtimeService, imageService, err := getRuntimeAndImageServices(dockerConfig.RemoteRuntimeEndpoint, dockerConfig.RemoteImageEndpoint, config.RuntimeRequestTimeout)
	if err != nil {
		return nil, ds, err
	}

	rs, err := docker.NewRioGenericRuntimeManager(
		aranClient,
		rioruntime.FilterEventRecorder(config.Recorder),
		config.LivenessManager,
		config.ContainerRefManager,
		config.MachineInfo,
		config.AssemblyManager,
		rioruntime.RealOS{},
		config.RuntimeHelper,
		&http.Client{},
		config.ImageBackOff,
		config.SerializeImagePulls,
		config.RegistryPullQPS,
		config.RegistryBurst,
		dockerConfig.CpuCFSQuota,
		runtimeService,
		imageService,
	)
	return rs, ds, err
}

func newRkt(config *Config, rktConfig *rkt.Config) (rioruntime.Containers, error) {
	return rkt.New(
		rktConfig,
		config.RuntimeHelper,
		config.Recorder,
		config.ContainerRefManager,
		config.AssemblyManager,
		config.LivenessManager,
		&http.Client{},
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

func (v *CEngineManager) CreateContainer(containerConf *rioruntime.ContainerConfig) (rioruntime.InstanceID, error) {
	glog.V(4).Infof("start container mananger container deploy : %v", containerConf.Name)

	provisioner, err := v.findContainerProvision(v.getEnginge())
	if err != nil {
		return rioruntime.InstanceID{}, err
	}
	instanceId, err := provisioner.CreateContainer(containerConf)
	return instanceId, err
}

func (c *CEngineManager) getAssemblyFactory(id string) (*v1.AssemblyFactory, error) {
	return c.aranClient.CoreV1().AssemblyFactorys().Get(id, metav1.GetOptions{})
}

// TODO: have to choose engine based on some algorithm
func (v *CEngineManager) getEnginge() string {
	// now temporary fix use default docker
	return "docker"
}

func (v *CEngineManager) findContainerProvision(engine string) (rioruntime.Containers, error) {
	if prov, found := v.runtimes[rioruntime.VirtServer(engine)]; found {
		return prov, nil
	}
	return nil, fmt.Errorf("could not found the machine provisioner (%s) ", engine)
}

func (v *CEngineManager) GetContainerRuntimes() map[rioruntime.VirtServer]rioruntime.Containers {
	return v.runtimes
}

func (v *CEngineManager) GetDockerCRIHandler() http.Handler {
	return v.criHandler
}

func (v *CEngineManager) findProvisionablePlugin(stgtype sv1.StorageType) (vol.ProvisionableStoragePlugin, error) {
	// Find a plugin for the class
	stype := stgtype.String()
	plugin, err := v.volumePluginMgr.FindStoragePluginByName(stype)
	if err != nil {
		if !strings.HasPrefix(stype, "rioos_sh/") {
			// External provisioner is requested, do not report error
			return nil, fmt.Errorf("storage type doesn't have prefix rioos.sh/")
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
		service.RemoveCondition(cond.ConditionType)
		service.Status.Conditions = append(service.Status.Conditions, *cond)
	}
	_, err := c.aranClient.CoreV1().Services().UpdateStatus(service)
	return err
}

//
// Start a container
//
func (v *CEngineManager) Start(instanceID rioruntime.InstanceID) error {
	provisioner, err := v.findContainerProvision(v.getEnginge())
	if err != nil {
		return err
	}
	return provisioner.Start(instanceID)
}

// GetAssemblys returns a list of containers grouped by assemblys. The boolean parameter
// specifies whether the runtime returns all containers including those already
// exited and dead containers (used for garbage collection).
func (c *CEngineManager) GetAssemblys(all bool) ([]*rioruntime.Assembly, error) {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return nil, err
	}
	return provisioner.GetAssemblys(all)
}

// GetAssemblyStatus returns a current state of containers created by assembly.
func (c *CEngineManager) GetAssemblyStatus(uid, name, account string) (*rioruntime.AssemblyStatus, error) {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return nil, err
	}
	return provisioner.GetAssemblyStatus(uid, name, account)
}

// RunInContainer synchronously executes the command in the container, and returns the output.
func (c *CEngineManager) RunInContainer(id rioruntime.InstanceID, cmd []string, timeout time.Duration) ([]byte, error) {
	prov, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return nil, err
	}

	provisioner, ok := prov.(rioruntime.ContainerCommandRunner)
	if !ok {
		return nil, fmt.Errorf("docker runtime does not support RunInContainer")
	}
	return provisioner.RunInContainer(id, cmd, timeout)
}

//
// Stop a container
//
func (v *CEngineManager) Stop(instanceID rioruntime.InstanceID) error {
	provisioner, err := v.findContainerProvision(v.getEnginge())
	if err != nil {
		return err
	}
	return provisioner.Stop(instanceID)
}

//
// Stop a container
//
func (v *CEngineManager) Reboot(instanceID rioruntime.InstanceID) error {
	provisioner, err := v.findContainerProvision(v.getEnginge())
	if err != nil {
		return err
	}
	return provisioner.Reboot(instanceID)
}

//
// Resize a container resource
//
func (v *CEngineManager) ResizeContainer(containerConf *rioruntime.ContainerConfig) error {
	provisioner, err := v.findContainerProvision(v.getEnginge())
	if err != nil {
		return err
	}
	return provisioner.ResizeContainer(containerConf)
}

//
// force Stop a container
//
func (v *CEngineManager) ForceStop(instanceID rioruntime.InstanceID) error {
	provisioner, err := v.findContainerProvision(v.getEnginge())
	if err != nil {
		return err
	}
	return provisioner.ForceStop(instanceID)
}

func (v *CEngineManager) DeleteContainer(instanceID rioruntime.InstanceID) error {
	provisioner, err := v.findContainerProvision(v.getEnginge())
	if err != nil {
		return err
	}
	return provisioner.DeleteContainer(instanceID)
}

//
// delete container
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
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return "", err
	}

	return provisioner.PullImage(image, pullSecrets)
}

// GetImageRef gets the reference (digest or ID) of the image which has already been in
// the local storage. It returns ("", nil) if the image isn't in the local storage.
func (c *CEngineManager) GetImageRef(image rioruntime.ImageSpec) (string, error) {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return "", err
	}

	return provisioner.GetImageRef(image)
}

// Gets all images currently on the machine.
func (c *CEngineManager) ListImages() ([]rioruntime.Image, error) {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return nil, err
	}

	return provisioner.ListImages()
}

// Removes the specified image.
func (c *CEngineManager) RemoveImage(image rioruntime.ImageSpec) error {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return err
	}

	return provisioner.RemoveImage(image)
}

// Returns Image statistics.
func (c *CEngineManager) ImageStats() (*rioruntime.ImageStats, error) {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return nil, err
	}

	return provisioner.ImageStats()
}

func (c *CEngineManager) Type() string {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return ""
	}

	return provisioner.Type()
}

func (c *CEngineManager) Version() (rioruntime.Version, error) {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return nil, err
	}

	return provisioner.Version()
}

func (c *CEngineManager) APIVersion() (rioruntime.Version, error) {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return nil, err
	}

	return provisioner.APIVersion()
}

func (c *CEngineManager) Status() (*rioruntime.RuntimeStatus, error) {
	provisioner, err := c.findContainerProvision(c.getEnginge())
	if err != nil {
		return nil, err
	}
	status, err := provisioner.Status()
	return status, err
}

func (c *CEngineManager) GarbageCollect(gcPolicy rioruntime.ContainerGCPolicy, allSourcesReady bool, evictNonDeletedAssemblys bool) error {
	return fmt.Errorf("not yet implemented at container mananger")
}

func (v *CEngineManager) findContainerStreamingRuntime(engine string) (rioruntime.IndirectStreamingRuntime, error) {
	if prov, found := v.runtimes[rioruntime.VirtServer(engine)]; found {
		return prov.(rioruntime.IndirectStreamingRuntime), nil
	}
	return nil, fmt.Errorf("could not found the machine provisioner (%s) ", engine)
}

func (m *CEngineManager) GetExec(id rioruntime.InstanceID, cmd []string, stdin, stdout, stderr, tty bool) (*url.URL, error) {
	provisioner, err := m.findContainerStreamingRuntime(m.getEnginge())
	if err != nil {
		return nil, err
	}

	return provisioner.GetExec(id, cmd, stdin, stdout, stderr, tty)
}

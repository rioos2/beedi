/* Copyright (c) 2017 RioCorp Inc. */

package nodelet

import (
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golang/glog"

	cadvisorapi "github.com/google/cadvisor/info/v1"
	cadvisorapiv2 "github.com/google/cadvisor/info/v2"
	certificates "gitlab.com/rioos/beedi/pkg/apis/certificates/v1beta1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/clock"
	// utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/integer"
	// componentconfigv1alpha1 "gitlab.com/rioos/beedi/pkg/apis/componentconfig/v1alpha1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	clientcertificates "gitlab.com/rioos/beedi/pkg/client/clientset/typed/certificates/v1beta1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/features"
	internalapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri"
	"gitlab.com/rioos/beedi/pkg/nodelet/cadvisor"
	"gitlab.com/rioos/beedi/pkg/nodelet/certificate"
	"gitlab.com/rioos/beedi/pkg/nodelet/config"
	"gitlab.com/rioos/beedi/pkg/nodelet/configmap"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/cm"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	// "gitlab.com/rioos/beedi/pkg/nodelet/virtruntime"
	"gitlab.com/rioos/beedi/pkg/nodelet/bridge"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
	dockerremote "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/remote"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/eviction"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/gpu"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/gpu/nvidia"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/images"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/metrics"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/pleg"
	// "gitlab.com/rioos/beedi/pkg/nodelet/container/preemption"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/prober"
	proberesults "gitlab.com/rioos/beedi/pkg/nodelet/container/prober/results"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/remote"
	cruntime "gitlab.com/rioos/beedi/pkg/nodelet/container/rioruntime"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/rkt"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/stats"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/streaming"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/status"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/sysctl"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/volumemanager"
	"gitlab.com/rioos/beedi/pkg/nodelet/events"
	// virtmanager "gitlab.com/rioos/beedi/pkg/nodelet/machine/manager"
	virtletmanager "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/manager"
	runtimeinterface "gitlab.com/rioos/beedi/pkg/nodelet/interface"
	riopod "gitlab.com/rioos/beedi/pkg/nodelet/pod"
	"gitlab.com/rioos/beedi/pkg/nodelet/secret"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/queue"
	// "gitlab.com/rioos/beedi/pkg/nodelet/util/sliceutils"
	"gitlab.com/rioos/beedi/pkg/security/apparmor"
	utildbus "gitlab.com/rioos/beedi/pkg/util/dbus"
	utilexec "gitlab.com/rioos/beedi/pkg/util/exec"
	nodeio "gitlab.com/rioos/beedi/pkg/util/io"
	utilipt "gitlab.com/rioos/beedi/pkg/util/iptables"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	nodeutil "gitlab.com/rioos/beedi/pkg/util/node"
	"gitlab.com/rioos/beedi/pkg/util/oom"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/predicates"
)

const (
	// Max amount of time to wait for the container runtime to come up.
	maxWaitForContainerRuntime = 30 * time.Second

	// nodeStatusUpdateRetry specifies how many times nodelet retries when posting node status failed.
	nodeStatusUpdateRetry = 5

	// Location of container logs.
	ContainerLogsDir = "/var/log/containers"

	// max backoff period, exported for the e2e test
	MaxContainerBackOff = 300 * time.Second

	// Capacity of the channel for storing pods to kill. A small number should
	// suffice because a goroutine is dedicated to check the channel and does
	// not block on anything else.
	podKillingChannelCapacity = 50

	// Period for performing global cleanup tasks.
	housekeepingPeriod = time.Second * 2

	// Period for performing eviction monitoring.
	// TODO ensure this is in sync with internal cadvisor housekeeping.
	evictionMonitoringPeriod = time.Second * 10

	// The path in containers' filesystems where the hosts file is mounted.
	etcHostsPath = "/etc/hosts"

	// Capacity of the channel for receiving pod lifecycle events. This number
	// is a bit arbitrary and may be adjusted in the future.
	plegChannelCapacity = 1000

	// Generic PLEG relies on relisting for discovering container events.
	// A longer period means that nodelet will take longer to detect container
	// changes and to update pod status. On the other hand, a shorter period
	// will cause more frequent relisting (e.g., container runtime operations),
	// leading to higher cpu usage.
	// Note that even though we set the period to 1s, the relisting itself can
	// take more than 1s to finish if the container runtime responds slowly
	// and/or when there are many container changes in one cycle.
	plegRelistPeriod = time.Second * 1

	// backOffPeriod is the period to back off when pod syncing results in an
	// error. It is also used as the base period for the exponential backoff
	// container restarts and image pulls.
	backOffPeriod = time.Second * 10

	// Period for performing container garbage collection.
	ContainerGCPeriod = time.Minute
	// Period for performing image garbage collection.
	ImageGCPeriod = 5 * time.Minute

	// Minimum number of dead containers to keep in a pod
	minDeadContainerInPod = 1

	DockerContainerRuntime = "dockercontainer"

	RocketContainerRuntime = "rktcontainer"

	MachineRuntime = "machine"

	DefaultRuntime = "dockercontainer"

	libvirtUri = "qemu:///system"

	pool = "virtimages"

	imageDownloadProtocol = "https"

	listen = "/run/virtlet.sock"
	// cniPluginsDir = "/opt/cni/bin"
	// cniConfigsDir =  "/etc/cni/net.d"

	rawDevices = "loop*"
)

// SyncHandler is an interface implemented by Nodelet, for testability
type SyncHandler interface {
	// HandlePodAdditions(pods []*v1.Pod)
	// HandlePodUpdates(pods []*v1.Pod)
	// HandlePodRemoves(pods []*v1.Pod)
	// HandlePodReconcile(pods []*v1.Pod)
	// HandlePodSyncs(pods []*v1.Pod)
	// HandlePodCleanups() error

	HandleAssemblyAdditions(assemblys []*v1.Assembly)
}

// Option is a functional option type for Nodelet
type Option func(*Nodelet)

// bootstrapping interface for nodelet, targets the initialization protocol
type NodeletBootstrap interface {
	GetConfiguration() componentconfig.NodeletConfiguration
	BirthCry()
	StartGarbageCollection()
	ListenAndServe(address net.IP, port uint, tlsOptions *server.TLSOptions, auth server.AuthInterface, enableDebuggingHandlers, enableContentionProfiling bool)
	Run()
	// RunOnce(<-chan nodetypes.PodUpdate) ([]RunPodResult, error)
	GetNodelet() *Nodelet
	Runtimes() map[v1.VirtualizationManger]rioruntime.Runtime
}

// create and initialize a Nodelet instance
type NodeletBuilder func(nodeCfg *componentconfig.NodeletConfiguration, nodeDeps *NodeletDeps, crOptions *options.ContainerRuntimeOptions,mcOptions *options.MachineRuntimeOptions, standaloneMode bool, hostnameOverride, nodeIP, providerID string) (NodeletBootstrap, error)

// NodeletDeps is a bin for things we might consider "injected dependencies" -- objects constructed
// at runtime that are necessary for running the Nodelet. This is a temporary solution for grouping
// these objects while we figure out a more comprehensive dependency injection story for the Nodelet.
type NodeletDeps struct {
	// TODO(mtaufen): NodeletBuilder:
	//                Mesos currently uses this as a hook to let them make their own call to
	//                let them wrap the NodeletBootstrap that CreateAndInitNodelet returns with
	//                their own NodeletBootstrap. It's a useful hook. I need to think about what
	//                a nice home for it would be. There seems to be a trend, between this and
	//                the Options fields below, of providing hooks where you can add extra functionality
	//                to the Nodelet for your solution. Maybe we should centralize these sorts of things?
	Builder NodeletBuilder

	// TODO(mtaufen): ContainerRuntimeOptions and Options:
	//                Arrays of functions that can do arbitrary things to the Nodelet and the Runtime
	//                seem like a difficult path to trace when it's time to debug something.
	//                I'm leaving these fields here for now, but there is likely an easier-to-follow
	//                way to support their intended use cases. E.g. ContainerRuntimeOptions
	//                is used by Mesos to set an environment variable in containers which has
	//                some connection to their container GC. It seems that Mesos intends to use
	//                Options to add additional node conditions that are updated as part of the
	//                Nodelet lifecycle (see https://github.com/rioos/rioos/pull/21521).
	//                We should think about providing more explicit ways of doing these things.
	ContainerRuntimeOptions []rioruntime.Option
	Options                 []Option

	// Injected Dependencies
	Auth              server.AuthInterface
	CAdvisorInterface cadvisor.Interface
	Cloud             cloudprovider.Interface
	ContainerManager  cm.ContainerManager
	DockerClient      libdocker.Interface
	EventClient       v1core.EventsGetter
	AranClient        clientset.Interface
	Mounter           mount.Interface
	NetworkPlugins    []network.NetworkPlugin
	OOMAdjuster       *oom.OOMAdjuster
	OSInterface       rioruntime.OSInterface
	Recorder          record.EventRecorder
	Writer            nodeio.Writer
	VolumePlugins     []volume.VolumePlugin
	BridgePlugins     []bridge.BridgePlugin
	TLSOptions        *server.TLSOptions
	// AssemblyConfig    *config.AssemblyConfig
}

func getRuntimeAndImageServices(config *componentconfig.NodeletConfiguration) (internalapi.RuntimeService, internalapi.ImageManagerService, error) {
	rs, err := remote.NewRemoteRuntimeService(config.RemoteRuntimeEndpoint, config.RuntimeRequestTimeout.Duration)
	if err != nil {
		return nil, nil, err
	}
	is, err := remote.NewRemoteImageService(config.RemoteImageEndpoint, config.RuntimeRequestTimeout.Duration)
	if err != nil {
		return nil, nil, err
	}
	return rs, is, err
}

// NewMainNodelet instantiates a new Nodelet object along with all the required internal modules.
// No initialization of Nodelet and its modules should happen here.
func NewMainNodelet(
	nodeCfg *componentconfig.NodeletConfiguration,
	nodeDeps *NodeletDeps,
	crOptions *options.ContainerRuntimeOptions,
	mcOptions *options.MachineRuntimeOptions,
	standaloneMode bool,
	hostnameOverride, nodeIP, providerID string,
) (*Nodelet, error) {

	if nodeCfg.RootDirectory == "" {
		return nil, fmt.Errorf("invalid root directory %q", nodeCfg.RootDirectory)
	}
	if nodeCfg.SyncFrequency.Duration <= 0 {
		return nil, fmt.Errorf("invalid sync frequency %d", nodeCfg.SyncFrequency.Duration)
	}

	if nodeCfg.MakeIPTablesUtilChains {
		if nodeCfg.IPTablesMasqueradeBit > 31 || nodeCfg.IPTablesMasqueradeBit < 0 {
			return nil, fmt.Errorf("iptables-masquerade-bit is not valid. Must be within [0, 31]")
		}
		if nodeCfg.IPTablesDropBit > 31 || nodeCfg.IPTablesDropBit < 0 {
			return nil, fmt.Errorf("iptables-drop-bit is not valid. Must be within [0, 31]")
		}
		if nodeCfg.IPTablesDropBit == nodeCfg.IPTablesMasqueradeBit {
			return nil, fmt.Errorf("iptables-masquerade-bit and iptables-drop-bit must be different")
		}
	}

	hostname := nodeutil.GetHostname(hostnameOverride)
	// Query the cloud provider for our node name, default to hostname
	nodeName := types.NodeName(hostname)
	cloudIPs := []net.IP{}
	cloudNames := []string{}

	containerGCPolicy := rioruntime.ContainerGCPolicy{
		MinAge:             nodeCfg.MinimumGCAge.Duration,
		MaxPerPodContainer: int(nodeCfg.MaxPerPodContainerCount),
		MaxContainers:      int(nodeCfg.MaxContainerCount),
	}

	daemonEndpoints := &v1.NodeDaemonEndpoints{
		NodeletEndpoint: v1.DaemonEndpoint{Port: nodeCfg.Port},
	}

	imageGCPolicy := images.ImageGCPolicy{
		MinAge:               nodeCfg.ImageMinimumGCAge.Duration,
		HighThresholdPercent: int(nodeCfg.ImageGCHighThresholdPercent),
		LowThresholdPercent:  int(nodeCfg.ImageGCLowThresholdPercent),
	}

	diskSpacePolicy := DiskSpacePolicy{
		DockerFreeDiskMB: int(nodeCfg.LowDiskSpaceThresholdMB),
		RootFreeDiskMB:   int(nodeCfg.LowDiskSpaceThresholdMB),
	}

	enforceNodeAllocatable := nodeCfg.EnforceNodeAllocatable
	if nodeCfg.ExperimentalNodeAllocatableIgnoreEvictionThreshold {
		// Do not provide nodeCfg.EnforceNodeAllocatable to eviction threshold parsing if we are not enforcing Evictions
		enforceNodeAllocatable = []string{}
	}
	thresholds, err := eviction.ParseThresholdConfig(enforceNodeAllocatable, nodeCfg.EvictionHard, nodeCfg.EvictionSoft, nodeCfg.EvictionSoftGracePeriod, nodeCfg.EvictionMinimumReclaim)
	if err != nil {
		return nil, err
	}

	evictionConfig := eviction.Config{
		PressureTransitionPeriod:      nodeCfg.EvictionPressureTransitionPeriod.Duration,
		MaxAssemblyGracePeriodSeconds: int64(nodeCfg.EvictionMaxPodGracePeriod),
		Thresholds:                    thresholds,
		KernelMemcgNotification:       nodeCfg.ExperimentalKernelMemcgNotification,
	}
  fmt.Println(evictionConfig)
	// serviceIndexer := cache.NewIndexer(cache.MetaNamespaceKeyFunc, cache.Indexers{cache.NamespaceIndex: cache.MetaNamespaceIndexFunc})
	// if nodeDeps.AranClient != nil {
	// 	serviceLW := cache.NewListWatchFromClient(nodeDeps.AranClient.Core().RESTClient(), "services", metav1.NamespaceAll, fields.Everything())
	// 	cache.NewReflector(serviceLW, &v1.Service{}, serviceIndexer, 0).Run()
	// }
	// serviceLister := corelisters.NewServiceLister(serviceIndexer)

	nodeIndexer := cache.NewIndexer(cache.MetaNamespaceKeyFunc, cache.Indexers{})
	if nodeDeps.AranClient != nil {
		fieldSelector := fields.Set{api.ObjectNameField: string(nodeName)}.AsSelector()
		nodeLW := cache.NewListWatchFromClient(nodeDeps.AranClient.Core().RESTClient(), "nodes", metav1.NamespaceAll, fieldSelector)
		cache.NewReflector(nodeLW, &v1.Node{}, nodeIndexer, 0).Run()
	}

	nodeInfo := &predicates.CachedNodeInfo{NodeLister: corelisters.NewNodeLister(nodeIndexer)}

	// TODO: get the real node object of ourself,
	// and use the real node name and UID.
	// TODO: what is namespace for node?
	nodeRef := &clientv1.ObjectReference{
		Kind:      "Node",
		Name:      string(nodeName),
		UID:       types.UID(nodeName),
		Namespace: "",
	}

	diskSpaceManager, err := newDiskSpaceManager(nodeDeps.CAdvisorInterface, diskSpacePolicy)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize disk manager: %v", err)
	}
	containerRefManager := rioruntime.NewRefManager()

	oomWatcher := NewOOMWatcher(nodeDeps.CAdvisorInterface, nodeDeps.Recorder)

	clusterDNS := make([]net.IP, 0, len(nodeCfg.ClusterDNS))
	for _, ipEntry := range nodeCfg.ClusterDNS {
		ip := net.ParseIP(ipEntry)
		if ip == nil {
			glog.Warningf("Invalid clusterDNS ip '%q'", ipEntry)
		} else {
			clusterDNS = append(clusterDNS, ip)
		}
	}
	glog.V(4).Infof("********************NodeletConfiguration********************************** %#v", nodeCfg)
	nodeip := net.ParseIP(nodeIP)
	nlet := &Nodelet{
		hostname:       hostname,
		nodeName:       nodeName,
		aranClient:     nodeDeps.AranClient,
		rootDirectory:  nodeCfg.RootDirectory,
		resyncInterval: nodeCfg.SyncFrequency.Duration,
		// sourcesReady:        config.NewSourcesReady(nodeDeps.AssemblyConfig.SeenAllSources),
		registerNode:        nodeCfg.RegisterNode,
		registerSchedulable: nodeCfg.RegisterSchedulable,
		standaloneMode:      standaloneMode,
		clusterDomain:       nodeCfg.ClusterDomain,
		clusterDNS:          clusterDNS,
		// serviceLister:                  serviceLister,
		nodeInfo:                       nodeInfo,
		masterServiceNamespace:         nodeCfg.MasterServiceNamespace,
		streamingConnectionIdleTimeout: nodeCfg.StreamingConnectionIdleTimeout.Duration,
		recorder:                       nodeDeps.Recorder,
		cadvisor:                       nodeDeps.CAdvisorInterface,
		diskSpaceManager:               diskSpaceManager,
		cloud:                          nodeDeps.Cloud,
		/*MEGAM*/
		//	autoDetectCloudProvider:   (componentconfigv1alpha1.AutoDetectCloudProvider == nodeCfg.CloudProvider),
		externalCloudProvider:     cloudprovider.IsExternal(nodeCfg.CloudProvider),
		providerID:                providerID,
		nodeRef:                   nodeRef,
		nodeLabels:                nodeCfg.NodeLabels,
		nodeStatusUpdateFrequency: nodeCfg.NodeStatusUpdateFrequency.Duration,
		os:               nodeDeps.OSInterface,
		oomWatcher:       oomWatcher,
		cgroupsPerQOS:    nodeCfg.CgroupsPerQOS,
		cgroupRoot:       nodeCfg.CgroupRoot,
		mounter:          nodeDeps.Mounter,
		writer:           nodeDeps.Writer,
		maxPods:          int(nodeCfg.MaxPods),
		podsPerCore:      int(nodeCfg.PodsPerCore),
		syncLoopMonitor:  atomic.Value{},
		resolverConfig:   nodeCfg.ResolverConfig,
		daemonEndpoints:  daemonEndpoints,
		containerManager: nodeDeps.ContainerManager,
		nodeIP:           nodeip,
		clock:            clock.RealClock{},
		outOfDiskTransitionFrequency:            nodeCfg.OutOfDiskTransitionFrequency.Duration,
		enableControllerAttachDetach:            nodeCfg.EnableControllerAttachDetach,
		iptClient:                               utilipt.New(utilexec.New(), utildbus.New(), utilipt.ProtocolIpv4),
		makeIPTablesUtilChains:                  nodeCfg.MakeIPTablesUtilChains,
		iptablesMasqueradeBit:                   int(nodeCfg.IPTablesMasqueradeBit),
		iptablesDropBit:                         int(nodeCfg.IPTablesDropBit),
		experimentalHostUserNamespaceDefaulting: utilfeature.DefaultFeatureGate.Enabled(features.ExperimentalHostUserNamespaceDefaultingGate),
	}

	if nlet.runtime == nil {
		nlet.runtime = make(map[v1.VirtualizationManger]rioruntime.Runtime, 0)
	}

	secretManager := secret.NewCachingSecretManager(
		nodeDeps.AranClient, secret.GetObjectTTLFromNodeFunc(nlet.GetNode))
	nlet.secretManager = secretManager

	configMapManager := configmap.NewCachingConfigMapManager(
		nodeDeps.AranClient, configmap.GetObjectTTLFromNodeFunc(nlet.GetNode))
	nlet.configMapManager = configMapManager

	if nlet.experimentalHostUserNamespaceDefaulting {
		glog.Infof("Experimental host user namespace defaulting is enabled.")
	}
	glog.V(4).Infof("********************nodeCfg.HairpinMode************", nodeCfg.HairpinMode)
	hairpinMode, err := effectiveHairpinMode(componentconfig.HairpinMode(componentconfig.PromiscuousBridge), nodeCfg.ContainerRuntime, crOptions.NetworkPluginName)
	if err != nil {
		// This is a non-recoverable error. Returning it up the callstack will just
		// lead to retries of the same failure, so just fail hard.
		glog.Fatalf("Invalid hairpin mode: %v", err)
	}
	glog.Infof("Hairpin mode set to %q", hairpinMode)

	// TODO(#36485) Remove this workaround once we fix the init-container issue.
	// Touch iptables lock file, which will be shared among all processes accessing
	// the iptables.
	f, err := os.OpenFile(utilipt.LockfilePath16x, os.O_CREATE, 0600)
	if err != nil {
		glog.Warningf("Failed to open iptables lock file: %v", err)
	} else if err = f.Close(); err != nil {
		glog.Warningf("Failed to close iptables lock file: %v", err)
	}

	if plug, err := network.InitNetworkPlugin(nodeDeps.NetworkPlugins, crOptions.NetworkPluginName, &criNetworkHost{&networkHost{nlet}, &network.NoopPortMappingGetter{}}, hairpinMode, nodeCfg.NonMasqueradeCIDR, int(crOptions.NetworkPluginMTU)); err != nil {
		return nil, err
	} else {
		nlet.networkPlugin = plug
	}

	machineInfo, err := nlet.GetCachedMachineInfo()
	if err != nil {
		return nil, err
	}
	glog.V(4).Infof("machineInfo   %v", machineInfo)
	imageBackOff := flowcontrol.NewBackOff(backOffPeriod, MaxContainerBackOff)

	nlet.livenessManager = proberesults.NewManager()

	nlet.podCache = rioruntime.NewCache()

	nlet.assemblyCache = virtmanager.NewCache()
	// assemblyManageris also responsible for keeping secretManager and configMapManager contents up-to-date.
	nlet.assemblyManager = riopod.NewBasicAssemblyManager(secretManager, configMapManager)

	if nodeCfg.RemoteRuntimeEndpoint != "" {
		// nodeCfg.RemoteImageEndpoint is same as nodeCfg.RemoteRuntimeEndpoint if not explicitly specified
		if nodeCfg.RemoteImageEndpoint == "" {
			nodeCfg.RemoteImageEndpoint = nodeCfg.RemoteRuntimeEndpoint
		}
	}

	// rktnetes cannot be run with CRI.
	if nodeCfg.ContainerRuntime == nodetypes.DockerContainerRuntime {
		if err := nlet.setupDockerRuntime(nodeCfg, nodeDeps, crOptions, hairpinMode, imageBackOff, containerRefManager); err != nil {
			return nil, err
		}
	}
	if nodeCfg.ContainerRuntime == nodetypes.RktContainerRuntime {
		if err := nlet.setupRktRuntime(nodeCfg, nodeDeps, crOptions, hairpinMode, imageBackOff, containerRefManager); err != nil {
			return nil, err
		}
	}

	if nodeCfg.EnableVirtlet {
		if err := nlet.setupVirtletRuntime(mcOptions, nodeDeps.AranClient); err != nil {
			return nil, err
		}
	}

	// TODO: Factor out "StatsProvider" from Nodelet so we don't have a cyclic dependency
	nlet.resourceAnalyzer = stats.NewResourceAnalyzer(nlet, nodeCfg.VolumeStatsAggPeriod.Duration, nlet.containerRuntime)
	nlet.pleg = pleg.NewGenericPLEG(nlet.runtime[v1.DockerEngine], plegChannelCapacity, plegRelistPeriod, nlet.podCache, clock.RealClock{})
	nlet.runtimeState = newRuntimeState(maxWaitForContainerRuntime)
	nlet.runtimeState.addHealthCheck("PLEG", nlet.pleg.Healthy)
	nlet.updatePodCIDR(nodeCfg.PodCIDR)
	// setup containerGC
	containerGC, err := rioruntime.NewContainerGC(nlet.runtime[v1.DockerEngine], containerGCPolicy, nlet.sourcesReady)
	if err != nil {
		return nil, err
	}
	nlet.containerGC = containerGC
	nlet.containerDeletor = newPodContainerDeletor(nlet.runtime[v1.DockerEngine], integer.IntMax(containerGCPolicy.MaxPerPodContainer, minDeadContainerInPod))
	// setup imageManager
	imageManager, err := images.NewImageGCManager(nlet.runtime[v1.DockerEngine], nodeDeps.CAdvisorInterface, nodeDeps.Recorder, nodeRef, imageGCPolicy)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize image manager: %v", err)
	}
	nlet.imageManager = imageManager

	nlet.statusManager = status.NewManager(nlet.aranClient, nlet.assemblyManager, nlet)
	if utilfeature.DefaultFeatureGate.Enabled(features.RotateNodeletServerCertificate) && nodeDeps.TLSOptions != nil {
		var ips []net.IP
		var mapIPs map[string][]net.IP
		cfgAddress := net.ParseIP(nodeCfg.Address)
		if cfgAddress == nil || cfgAddress.IsUnspecified() {
			if localIPs, err := allLocalIPsWithoutLoopback(); err != nil {
				return nil, err
			} else {
				mapIPs = localIPs
			}
		} else {
			ips = []net.IP{cfgAddress}
		}
		if len(mapIPs) > 0 {
			for _, ipset := range mapIPs {
				ips = append(ips, ipset...)
			}
		}
		ips = append(ips, cloudIPs...)
		names := append([]string{nlet.GetHostname(), hostnameOverride}, cloudNames...)
		nlet.serverCertificateManager, err = initializeServerCertificateManager(nlet.aranClient, nodeCfg, nlet.nodeName, ips, names)
		if err != nil {
			return nil, fmt.Errorf("failed to initialize certificate manager: %v", err)
		}
		nodeDeps.TLSOptions.Config.GetCertificate = func(*tls.ClientHelloInfo) (*tls.Certificate, error) {
			cert := nlet.serverCertificateManager.Current()
			if cert == nil {
				return nil, fmt.Errorf("no certificate available")
			}
			return cert, nil
		}
	}
	nlet.probeManager = prober.NewManager(
		nlet.statusManager,
		nlet.livenessManager,
		nlet.runner,
		containerRefManager,
		nodeDeps.Recorder)

	nlet.volumePluginMgr, err =
		NewInitializedVolumePluginMgr(nlet, secretManager, configMapManager, nodeDeps.VolumePlugins)

	if err != nil {
		return nil, err
	}

	nlet.bridgePluginMgr, err = NewInitializedBridgePluginMgr(nlet, nodeDeps.BridgePlugins)
	if err != nil {
		return nil, err
	}
	// If the experimentalMounterPathFlag is set, we do not want to
	// check node capabilities since the mount path is not the default
	if len(nodeCfg.ExperimentalMounterPath) != 0 {
		nodeCfg.ExperimentalCheckNodeCapabilitiesBeforeMount = false
	}
	// setup volumeManager
	nlet.volumeManager = volumemanager.NewVolumeManager(
		nodeCfg.EnableControllerAttachDetach,
		nodeName,
		nlet.assemblyManager,
		// nlet.statusManager,
		nlet.aranClient,
		nlet.volumePluginMgr,
		nlet.runtime[v1.DockerEngine],
		nodeDeps.Mounter,
		nlet.getPodsDir(),
		nodeDeps.Recorder,
		nodeCfg.ExperimentalCheckNodeCapabilitiesBeforeMount,
		nodeCfg.KeepTerminatedPodVolumes)
	runtimeCache, err := rioruntime.NewRuntimeCache(nlet.runtime[v1.DockerEngine])
	if err != nil {
		return nil, err
	}
	nlet.runtimeCache = runtimeCache
	nlet.reasonCache = NewReasonCache()
	nlet.workQueue = queue.NewBasicWorkQueue(nlet.clock)
	// nlet.podWorkers = newPodWorkers(nlet.syncPod, nodeDeps.Recorder, nlet.workQueue, nlet.resyncInterval, backOffPeriod, nlet.podCache)


	nlet.backOff = flowcontrol.NewBackOff(backOffPeriod, MaxContainerBackOff)
	nlet.podKillingCh = make(chan *rioruntime.PodPair, podKillingChannelCapacity)
	nlet.setNodeStatusFuncs = nlet.defaultNodeStatusFuncs()

	// setup eviction manager
	// evictionManager, evictionAdmitHandler := eviction.NewManager(nlet.resourceAnalyzer, evictionConfig, killPodNow(nlet.podWorkers, nodeDeps.Recorder), nlet.imageManager, nlet.containerGC, nodeDeps.Recorder, nodeRef, nlet.clock)

	// nlet.evictionManager = evictionManager
	// nlet.admitHandlers.AddPodAdmitHandler(evictionAdmitHandler)

	//TODO Kishore add sysctl admission
	runtimeSupport, err := sysctl.NewRuntimeAdmitHandler(nlet.runtime[v1.DockerEngine])
	if err != nil {
		return nil, err
	}
	fmt.Println(runtimeSupport)
	//TODO Kishore
	safeWhitelist, err := sysctl.NewWhitelist(sysctl.SafeSysctlWhitelist(), v1.SysctlsPodAnnotationKey)
	if err != nil {
		return nil, err
	}

	// Safe, whitelisted sysctls can always be used as unsafe sysctls in the spec
	// Hence, we concatenate those two lists.
	safeAndUnsafeSysctls := append(sysctl.SafeSysctlWhitelist(), nodeCfg.AllowedUnsafeSysctls...)
	unsafeWhitelist, err := sysctl.NewWhitelist(safeAndUnsafeSysctls, v1.UnsafeSysctlsPodAnnotationKey)
	if err != nil {
		return nil, err
	}
	fmt.Println(safeWhitelist, unsafeWhitelist)
	// nlet.admitHandlers.AddPodAdmitHandler(runtimeSupport)
	// nlet.admitHandlers.AddPodAdmitHandler(safeWhitelist)
	// nlet.admitHandlers.AddPodAdmitHandler(unsafeWhitelist)

	// enable active deadline handler
	activeDeadlineHandler, err := newActiveDeadlineHandler(nodeDeps.Recorder, nlet.clock) // nlet.statusManager,
	if err != nil {
		return nil, err
	}
	nlet.AddPodSyncLoopHandler(activeDeadlineHandler)
	nlet.AddPodSyncHandler(activeDeadlineHandler)

	// criticalPodAdmissionHandler := preemption.NewCriticalPodAdmissionHandler(nlet.GetActivePods, killPodNow(nlet.podWorkers, nodeDeps.Recorder), nodeDeps.Recorder)
	// nlet.admitHandlers.AddPodAdmitHandler(lifecycle.NewPredicateAdmitHandler(nlet.getNodeAnyWay, criticalPodAdmissionHandler))
	// apply functional Option's
	for _, opt := range nodeDeps.Options {
		opt(nlet)
	}

	nlet.appArmorValidator = apparmor.NewValidator(nodeCfg.ContainerRuntime)
	nlet.softAdmitHandlers.AddPodAdmitHandler(lifecycle.NewAppArmorAdmitHandler(nlet.appArmorValidator))
	if utilfeature.DefaultFeatureGate.Enabled(features.Accelerators) {
		if nodeCfg.ContainerRuntime == nodetypes.DockerContainerRuntime {
			if nlet.gpuManager, err = nvidia.NewNvidiaGPUManager(nlet, nodeDeps.DockerClient); err != nil {
				return nil, err
			}
		} else {
			glog.Errorf("Accelerators feature is supported with docker runtime only. Disabling this feature internally.")
		}
	}

	// Set GPU manager to a stub implementation if it is not enabled or cannot be supported.
	if nlet.gpuManager == nil {
		nlet.gpuManager = gpu.NewGPUManagerStub()
	}

	// Finally, put the most recent version of the config on the Nodelet, so
	// people can see how it was configured.
	nlet.nodeletConfiguration = *nodeCfg
	return nlet, nil
}

func (nlet *Nodelet) setupVirtletRuntime(
	options *options.MachineRuntimeOptions,
	aranClient clientset.Interface,
) error {
	var nodeip string
	if nlet.nodeIP != nil {
		nodeip = nlet.nodeIP.String()
	}
	server, err := virtmanager.NewVirtletRuntimeManager(libvirtUri, pool, imageDownloadProtocol, nodeip, rawDevices, options.MachineContextDirectory, aranClient)
	if err != nil {
		glog.Errorf("Initializing server failed: %v", err)
		os.Exit(1)
		// return nil, err
	}

	glog.V(1).Infof("Starting server on socket %s", listen)
	if err = server.Serve(listen); err != nil {
		glog.Errorf("Serving failed: %v", err)
		// os.Exit(1)
		return err
	}


    /*glog.V(1).Infof("=================================>Creating virtlet object")
    virt, err := virtletmanager.NewVirtlet(libvirtUri, pool, imageDownloadProtocol, nodeip, rawDevices, contextdir, aranClient)
	if err != nil {
		glog.Errorf("Initializing server failed: %v", err)
		os.Exit(1)
		// return nil, err
	}
	glog.V(1).Infof("=================================>Created virtlet object: %v", virt)
    glog.V(1).Infof("Starting server on socket %s", listen)
	if err = virt.Serve(listen); err != nil {
		glog.Errorf("Serving failed: %v", err)
		// os.Exit(1)
		return err
	}*/

	nlet.runtime[runtimeinterface.LibvirtMachine] = server
	return nil
}

// nodelet defers to the runtime shim to setup networking. Setting
// this to nil will prevent it from trying to invoke the plugin.
// It's easier to always probe and initialize plugins till cri
// becomes the default.
func (nlet *Nodelet) setupDockerRuntime(
	nodeCfg *componentconfig.NodeletConfiguration,
	nodeDeps *NodeletDeps,
	crOptions *options.ContainerRuntimeOptions,
	hairpinMode componentconfig.HairpinMode,
	imageBackOff *flowcontrol.Backoff,
	containerRefManager *rioruntime.RefManager) error {

	nlet.networkPlugin = nil
	// TODO: These need to become arguments to a standalone docker shim.
	binDir := crOptions.CNIBinDir
	if binDir == "" {
		binDir = crOptions.NetworkPluginDir
	}
	pluginSettings := dockershim.NetworkPluginSettings{
		HairpinMode:       hairpinMode,
		NonMasqueradeCIDR: nodeCfg.NonMasqueradeCIDR,
		PluginName:        crOptions.NetworkPluginName,
		PluginConfDir:     crOptions.CNIConfDir,
		PluginBinDir:      binDir,
		MTU:               int(crOptions.NetworkPluginMTU),
	}

	// Remote runtime shim just cannot talk back to nodelet, so it doesn't
	// support bandwidth shaping or hostports till #35457. To enable legacy
	// features, replace with networkHost.
	var nl *NoOpLegacyHost
	pluginSettings.LegacyRuntimeHost = nl

	// Create and start the CRI shim running as a grpc server.
	streamingConfig := getStreamingConfig(nodeCfg, nodeDeps)
	ds, err := dockershim.NewDockerService(nodeDeps.DockerClient, nodeCfg.SeccompProfileRoot, crOptions.AssemblySandboxImage,
		streamingConfig, &pluginSettings, nodeCfg.RuntimeCgroups, nodeCfg.CgroupDriver, crOptions.DockerExecHandlerName,
		crOptions.DockershimRootDirectory, crOptions.DockerDisableSharedPID)
	if err != nil {
		return err
	}
	if err := ds.Start(); err != nil {
		glog.V(4).Infof("DockerService start Error : %v", err)
		return err

	}
	// For now, the CRI shim redirects the streaming requests to the
	// nodelet, which handles the requests using DockerService..
	nlet.criHandler = ds

	// The unix socket for nodelet <-> dockershim communication.
	glog.V(5).Infof("RemoteRuntimeEndpoint: %q, RemoteImageEndpoint: %q",
		nodeCfg.RemoteRuntimeEndpoint,
		nodeCfg.RemoteImageEndpoint)
	glog.V(2).Infof("Starting the GRPC server for the docker CRI shim.")
	server := dockerremote.NewDockerServer(nodeCfg.RemoteRuntimeEndpoint, ds)
	if err := server.Start(); err != nil {
		glog.V(4).Infof("Remote Docker Service Start Error : %v", err)
		return err
	}

	runtimeService, imageService, err := getRuntimeAndImageServices(nodeCfg)
	if err != nil {
		return err
	}

	httpClient := &http.Client{}
	runtime, err := cruntime.NewRioGenericRuntimeManager(
		nodeDeps.AranClient,
		rioruntime.FilterEventRecorder(nodeDeps.Recorder),
		nlet.livenessManager,
		containerRefManager,
		nlet.machineInfo,
		nlet.assemblyManager,
		nodeDeps.OSInterface,
		nlet,
		httpClient,
		imageBackOff,
		nodeCfg.SerializeImagePulls,
		float32(nodeCfg.RegistryPullQPS),
		int(nodeCfg.RegistryBurst),
		nodeCfg.CPUCFSQuota,
		runtimeService,
		imageService,
	)
	if err != nil {
		return err
	}

	nlet.runtime[v1.DockerEngine] = runtime
	nlet.containerRuntime = runtime
	nlet.runner = runtime

	return nil
}

func (nlet *Nodelet) setupRktRuntime(
	nodeCfg *componentconfig.NodeletConfiguration,
	nodeDeps *NodeletDeps,
	crOptions *options.ContainerRuntimeOptions,
	hairpinMode componentconfig.HairpinMode,
	imageBackOff *flowcontrol.Backoff,
	containerRefManager *rioruntime.RefManager) error {
	// rkt uses the legacy, non-CRI, integration. Configure it the old way.
	// TODO: Include hairpin mode settings in rkt?
	conf := &rkt.Config{
		Path:            crOptions.RktPath,
		Stage1Image:     crOptions.RktStage1Image,
		InsecureOptions: "image,ondisk",
	}
	httpClient := &http.Client{}
	runtime, err := rkt.New(
		crOptions.RktAPIEndpoint,
		conf,
		nlet,
		nodeDeps.Recorder,
		containerRefManager,
		nlet.assemblyManager,
		nlet.livenessManager,
		httpClient,
		nlet.networkPlugin,
		hairpinMode == componentconfig.HairpinVeth,
		utilexec.New(),
		rioruntime.RealOS{},
		imageBackOff,
		nodeCfg.SerializeImagePulls,
		float32(nodeCfg.RegistryPullQPS),
		int(nodeCfg.RegistryBurst),
		nodeCfg.RuntimeRequestTimeout.Duration,
	)
	if err != nil {
		return err
	}
	nlet.runtime[v1.RktEngine] = runtime
	nlet.runner = rioruntime.DirectStreamingRunner(runtime)
	return nil
}

func (nlet *Nodelet) GetNodelet() *Nodelet {
	return nlet
}

func (nlet *Nodelet) Runtimes() map[v1.VirtualizationManger]rioruntime.Runtime {
	return nlet.runtime
}

type serviceLister interface {
	List(labels.Selector) ([]*v1.Service, error)
}

// Nodelet is the main nodelet implementation.
type Nodelet struct {
	nodeletConfiguration componentconfig.NodeletConfiguration

	hostname      string
	nodeName      types.NodeName
	runtimeCache  rioruntime.RuntimeCache
	aranClient    clientset.Interface
	iptClient     utilipt.Interface
	rootDirectory string

	// resyncInterval is the interval between periodic full reconciliations of
	// pods on this node.
	resyncInterval time.Duration

	// sourcesReady records the sources seen by the nodelet, it is thread-safe.
	sourcesReady config.SourcesReady

	// assemblyManageris a facade that abstracts away the various sources of pods
	// this Nodelet services.
	assemblyManager riopod.Manager

	// Needed to observe and respond to situations that could impact node stability
	evictionManager eviction.Manager

	// Optional, defaults to /logs/ from /var/log
	logServer http.Handler
	// Optional, defaults to simple Docker implementation
	runner rioruntime.ContainerCommandRunner

	// cAdvisor used for container information.
	cadvisor cadvisor.Interface

	// Set to true to have the node register itself with the apiserver.
	registerNode bool
	// Set id of the node that is generated by apiserver.
	apiGeneratedId string
	// Set to true to have the node register itself as schedulable.
	registerSchedulable bool
	// for internal book keeping; access only from within registerWithApiserver
	registrationCompleted bool

	// Set to true if the nodelet is in standalone mode (i.e. setup without an apiserver)
	standaloneMode bool

	// If non-empty, use this for container DNS search.
	clusterDomain string

	// If non-nil, use this for container DNS server.
	clusterDNS []net.IP

	// masterServiceNamespace is the namespace that the master service is exposed in.
	masterServiceNamespace string
	// serviceLister knows how to list services
	serviceLister serviceLister
	// nodeInfo knows how to get information about the node for this nodelet.
	nodeInfo predicates.NodeInfo

	// a list of node labels to register
	nodeLabels map[string]string

	// Last timestamp when runtime responded on ping.
	// Mutex is used to protect this value.
	runtimeState *runtimeState

	// Volume plugins.
	volumePluginMgr *volume.VolumePluginMgr

	bridgePluginMgr *bridge.BridgeManager

	// Network plugin.
	networkPlugin network.NetworkPlugin

	// Handles container probing.
	probeManager prober.Manager
	// Manages container health check results.
	livenessManager proberesults.Manager

	// How long to keep idle streaming command execution/port forwarding
	// connections open before terminating them
	streamingConnectionIdleTimeout time.Duration

	// The EventRecorder to use
	recorder record.EventRecorder

	// Policy for handling garbage collection of dead containers.
	containerGC rioruntime.ContainerGC

	// Manager for image garbage collection.
	imageManager images.ImageGCManager

	// Diskspace manager.
	diskSpaceManager diskSpaceManager

	// Secret manager.
	secretManager secret.Manager

	// ConfigMap manager.
	configMapManager configmap.Manager

	// Cached MachineInfo returned by cadvisor.
	machineInfo *cadvisorapi.MachineInfo

	//Cached RootFsInfo returned by cadvisor
	rootfsInfo *cadvisorapiv2.FsInfo

	// Handles certificate rotations.
	serverCertificateManager certificate.Manager

	// Syncs pods statuses with apiserver; also used as a cache of statuses.
	statusManager status.Manager

	// VolumeManager runs a set of asynchronous loops that figure out which
	// volumes need to be attached/mounted/unmounted/detached based on the pods
	// scheduled on this node and makes it so.
	volumeManager volumemanager.VolumeManager

	// Cloud provider interface.
	cloud                   cloudprovider.Interface
	autoDetectCloudProvider bool
	// Indicates that the node initialization happens in an external cloud controller
	externalCloudProvider bool
	// Reference to this node.
	nodeRef *clientv1.ObjectReference

	// Container runtime.
	containerRuntime rioruntime.Runtime

	// machineRuntime rioruntime.Runtime

	runtime map[runtimeinterface.Virtualization]rioruntime.Runtime
	// reasonCache caches the failure reason of the last creation of all containers, which is
	// used for generating ContainerStatus.
	reasonCache *ReasonCache

	// nodeStatusUpdateFrequency specifies how often nodelet posts node status to master.
	// Note: be cautious when changing the constant, it must work with nodeMonitorGracePeriod
	// in nodecontroller. There are several constraints:
	// 1. nodeMonitorGracePeriod must be N times more than nodeStatusUpdateFrequency, where
	//    N means number of retries allowed for nodelet to post node status. It is pointless
	//    to make nodeMonitorGracePeriod be less than nodeStatusUpdateFrequency, since there
	//    will only be fresh values from Nodelet at an interval of nodeStatusUpdateFrequency.
	//    The constant must be less than podEvictionTimeout.
	// 2. nodeStatusUpdateFrequency needs to be large enough for nodelet to generate node
	//    status. Nodelet may fail to update node status reliably if the value is too small,
	//    as it takes time to gather all necessary node information.
	nodeStatusUpdateFrequency time.Duration

	// Generates pod events.
	pleg pleg.PodLifecycleEventGenerator

	// Store rioruntime.PodStatus for all pods.
	podCache rioruntime.Cache

	// Store vritruntime.AssemblyStatus for all assemblys.
	assemblyCache virtmanager.Cache

	// os is a facade for various syscalls that need to be mocked during testing.
	os rioruntime.OSInterface

	// Watcher of out of memory events.
	oomWatcher OOMWatcher

	// Monitor resource usage
	resourceAnalyzer stats.ResourceAnalyzer

	// Whether or not we should have the QOS cgroup hierarchy for resource management
	cgroupsPerQOS bool

	// If non-empty, pass this to the container runtime as the root cgroup.
	cgroupRoot string

	// Mounter to use for volumes.
	mounter mount.Interface

	// Writer interface to use for volumes.
	writer nodeio.Writer

	// Manager of non-Runtime containers.
	containerManager cm.ContainerManager

	// Maximum Number of Pods which can be run by this Nodelet
	maxPods int

	// Monitor Nodelet's sync loop
	syncLoopMonitor atomic.Value

	// Container restart Backoff
	backOff *flowcontrol.Backoff

	// Channel for sending pods to kill.
	podKillingCh chan *rioruntime.PodPair

	// The configuration file used as the base to generate the container's
	// DNS resolver configuration file. This can be used in conjunction with
	// clusterDomain and clusterDNS.
	resolverConfig string

	// Information about the ports which are opened by daemons on Node running this Nodelet server.
	daemonEndpoints *v1.NodeDaemonEndpoints

	// A queue used to trigger pod workers.
	workQueue queue.WorkQueue

	// oneTimeInitializer is used to initialize modules that are dependent on the runtime to be up.
	oneTimeInitializer sync.Once

	// If non-nil, use this IP address for the node
	nodeIP net.IP

	// If non-nil, this is a unique identifier for the node in an external database, eg. cloudprovider
	providerID string

	// clock is an interface that provides time related functionality in a way that makes it
	// easy to test the code.
	clock clock.Clock

	// outOfDiskTransitionFrequency specifies the amount of time the nodelet has to be actually
	// not out of disk before it can transition the node condition status from out-of-disk to
	// not-out-of-disk. This prevents a pod that causes out-of-disk condition from repeatedly
	// getting rescheduled onto the node.
	outOfDiskTransitionFrequency time.Duration

	// handlers called during the tryUpdateNodeStatus cycle
	setNodeStatusFuncs []func(*v1.Node) error

	// TODO: think about moving this to be centralized in PodWorkers in follow-on.
	// the list of handlers to call during pod admission.
	admitHandlers lifecycle.PodAdmitHandlers

	// softAdmithandlers are applied to the pod after it is admitted by the Nodelet, but before it is
	// run. A pod rejected by a softAdmitHandler will be left in a Pending state indefinitely. If a
	// rejected pod should not be recreated, or the scheduler is not aware of the rejection rule, the
	// admission rule should be applied by a softAdmitHandler.
	softAdmitHandlers lifecycle.PodAdmitHandlers

	// the list of handlers to call during pod sync loop.
	lifecycle.PodSyncLoopHandlers

	// the list of handlers to call during pod sync.
	lifecycle.PodSyncHandlers

	// the number of allowed pods per core
	podsPerCore int

	// enableControllerAttachDetach indicates the Attach/Detach controller
	// should manage attachment/detachment of volumes scheduled to this node,
	// and disable nodelet from executing any attach/detach operations
	enableControllerAttachDetach bool

	// trigger deleting containers in a pod
	containerDeletor *podContainerDeletor

	// config iptables util rules
	makeIPTablesUtilChains bool

	// The bit of the fwmark space to mark packets for SNAT.
	iptablesMasqueradeBit int

	// The bit of the fwmark space to mark packets for dropping.
	iptablesDropBit int

	// The AppArmor validator for checking whether AppArmor is supported.
	appArmorValidator apparmor.Validator

	// The handler serving CRI streaming calls (exec/attach/port-forward).
	criHandler http.Handler

	// experimentalHostUserNamespaceDefaulting sets userns=true when users request host namespaces (pid, ipc, net),
	// are using non-namespaced capabilities (mknod, sys_time, sys_module), the pod contains a privileged container,
	// or using host path volumes.
	// This should only be enabled when the container runtime is performing user remapping AND if the
	// experimental behavior is desired.
	experimentalHostUserNamespaceDefaulting bool

	// GPU Manager
	gpuManager gpu.GPUManager

	// dockerLegacyService contains some legacy methods for backward compatibility.
	// It should be set only when docker is using non json-file logging driver.
	dockerLegacyService dockershim.DockerLegacyService
}

func initializeServerCertificateManager(aranClient clientset.Interface, nodeCfg *componentconfig.NodeletConfiguration, nodeName types.NodeName, ips []net.IP, hostnames []string) (certificate.Manager, error) {
	var certSigningRequestClient clientcertificates.CertificateSigningRequestInterface
	if aranClient != nil && aranClient.Certificates() != nil {
		certSigningRequestClient = aranClient.Certificates().CertificateSigningRequests()
	}
	certificateStore, err := certificate.NewFileStore(
		"nodelet-server",
		nodeCfg.CertDirectory,
		nodeCfg.CertDirectory,
		nodeCfg.TLSCertFile,
		nodeCfg.TLSPrivateKeyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize certificate store: %v", err)
	}
	return certificate.NewManager(&certificate.Config{
		CertificateSigningRequestClient: certSigningRequestClient,
		Template: &x509.CertificateRequest{
			Subject: pkix.Name{
				CommonName:   fmt.Sprintf("system:node:%s", nodeName),
				Organization: []string{"system:nodes"},
			},
			DNSNames:    hostnames,
			IPAddresses: ips,
		},
		Usages: []certificates.KeyUsage{
			// https://tools.ietf.org/html/rfc5280#section-4.2.1.3
			//
			// Digital signature allows the certificate to be used to verify
			// digital signatures used during TLS negotiation.
			certificates.UsageDigitalSignature,
			// KeyEncipherment allows the cert/key pair to be used to encrypt
			// keys, including the symetric keys negotiated during TLS setup
			// and used for data transfer.
			certificates.UsageKeyEncipherment,
			// ServerAuth allows the cert to be used by a TLS server to
			// authenticate itself to a TLS client.
			certificates.UsageServerAuth,
		},
		CertificateStore: certificateStore,
	})
}

func allLocalIPsWithoutLoopback() (map[string][]net.IP, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, fmt.Errorf("could not list network interfaces: %v", err)
	}
	ipsmap := make(map[string][]net.IP, 0)
	for _, i := range interfaces {
		var ips []net.IP
		addresses, err := i.Addrs()
		if err != nil {
			return nil, fmt.Errorf("could not list the addresses for network interface %v: %v\n", i, err)
		}
		for _, address := range addresses {
			switch v := address.(type) {
			case *net.IPNet:
				if !v.IP.IsLoopback() {
					ips = append(ips, v.IP)
				}
			}
		}
		if len(ips) > 0 {
			ipsmap[i.Name] = ips
		}
	}
	return ipsmap, nil
}

// setupDataDirs creates:
// 1.  the root directory
// 2.  the pods directory
// 3.  the plugins directory
func (kl *Nodelet) setupDataDirs() error {
	kl.rootDirectory = path.Clean(kl.rootDirectory)
	if err := os.MkdirAll(kl.getRootDir(), 0750); err != nil {
		return fmt.Errorf("error creating root directory: %v", err)
	}
	if err := os.MkdirAll(kl.getPodsDir(), 0750); err != nil {
		return fmt.Errorf("error creating pods directory: %v", err)
	}
	if err := os.MkdirAll(kl.getPluginsDir(), 0750); err != nil {
		return fmt.Errorf("error creating plugins directory: %v", err)
	}
	return nil
}

// Starts garbage collection threads.
func (kl *Nodelet) StartGarbageCollection() {
	loggedContainerGCFailure := false
	go wait.Until(func() {
		if err := kl.containerGC.GarbageCollect(); err != nil {
			glog.Errorf("Container garbage collection failed: %v", err)
			kl.recorder.Eventf(kl.nodeRef, v1.EventTypeWarning, events.ContainerGCFailed, err.Error())
			loggedContainerGCFailure = true
		} else {
			var vLevel glog.Level = 4
			if loggedContainerGCFailure {
				vLevel = 1
				loggedContainerGCFailure = false
			}

			glog.V(vLevel).Infof("Container garbage collection succeeded")
		}
	}, ContainerGCPeriod, wait.NeverStop)

	prevImageGCFailed := false
	go wait.Until(func() {
		if err := kl.imageManager.GarbageCollect(); err != nil {
			if prevImageGCFailed {
				glog.Errorf("Image garbage collection failed multiple times in a row: %v", err)
				// Only create an event for repeated failures
				kl.recorder.Eventf(kl.nodeRef, v1.EventTypeWarning, events.ImageGCFailed, err.Error())
			} else {
				glog.Errorf("Image garbage collection failed once. Stats initialization may not have completed yet: %v", err)
			}
			prevImageGCFailed = true
		} else {
			var vLevel glog.Level = 4
			if prevImageGCFailed {
				vLevel = 1
				prevImageGCFailed = false
			}

			glog.V(vLevel).Infof("Image garbage collection succeeded")
		}
	}, ImageGCPeriod, wait.NeverStop)
}

// initializeModules will initialize internal modules that do not require the container runtime to be up.
// Note that the modules here must not depend on modules that are not initialized here.
func (kl *Nodelet) initializeModules() error {
	// Prometheus metrics.
	metrics.Register(kl.runtimeCache)

	// Setup filesystem directories.
	if err := kl.setupDataDirs(); err != nil {
		return err
	}

	// If the container logs directory does not exist, create it.
	if _, err := os.Stat(ContainerLogsDir); err != nil {
		if err := kl.os.MkdirAll(ContainerLogsDir, 0755); err != nil {
			glog.Errorf("Failed to create directory %q: %v", ContainerLogsDir, err)
		}
	}

	// Start the image manager.
	kl.imageManager.Start()

	// Start the certificate manager.
	if utilfeature.DefaultFeatureGate.Enabled(features.RotateNodeletServerCertificate) {
		kl.serverCertificateManager.Start()
	}

	// Start container manager.
	node, err := kl.getNodeAnyWay()
	if err != nil {
		return fmt.Errorf("Nodelet failed to get node info: %v", err)
	}

	if err := kl.containerManager.Start(node, kl.GetActivePods); err != nil {
		return fmt.Errorf("Failed to start ContainerManager %v", err)
	}

	// Start out of memory watcher.
	if err := kl.oomWatcher.Start(kl.nodeRef); err != nil {
		return fmt.Errorf("Failed to start OOM watcher %v", err)
	}

	// Initialize GPUs
	if err := kl.gpuManager.Start(); err != nil {
		glog.Errorf("Failed to start gpuManager %v", err)
	}

	// Start resource analyzer
	kl.resourceAnalyzer.Start()

	return nil
}

// initializeRuntimeDependentModules will initialize internal modules that require the container runtime to be up.
func (kl *Nodelet) initializeRuntimeDependentModules() {
	if err := kl.cadvisor.Start(); err != nil {
		// Fail nodelet and rely on the babysitter to retry starting nodelet.
		// TODO(random-liu): Add backoff logic in the babysitter
		glog.Fatalf("Failed to start cAdvisor %v", err)
	}
	// eviction manager must start after cadvisor because it needs to know if the container runtime has a dedicated imagefs
	kl.evictionManager.Start(kl.cadvisor, kl.GetActiveAssemblys, kl.assemblyResourcesAreReclaimed, kl, evictionMonitoringPeriod)
}

// Run starts the nodelet reacting to config updates
func (kl *Nodelet) Run() {
	if kl.logServer == nil { //
		kl.logServer = http.StripPrefix("/logs/", http.FileServer(http.Dir("/var/log/")))
	}

	if kl.aranClient.IsNil() {
		glog.Warning("No api server defined - no node status update will be sent.")
	}

	// if err := kl.initializeModules(); err != nil {
	// 	kl.recorder.Eventf(kl.nodeRef, v1.EventTypeWarning, events.NodeletSetupFailed, err.Error())
	// 	glog.Error(err)
	// 	kl.runtimeState.setInitError(err)
	// }

	// // Start volume manager
	// go kl.volumeManager.Run(kl.sourcesReady, wait.NeverStop)

	if !kl.aranClient.IsNil() {
		// Start syncing node status immediately, this may set up things the runtime needs to run.
		go wait.Until(kl.syncNodeStatus, kl.nodeStatusUpdateFrequency, wait.NeverStop)
	}
	// go wait.Until(kl.syncNetworkStatus, 30*time.Second, wait.NeverStop)
	//
	// go wait.Until(kl.updateRuntimeUp, 5*time.Second, wait.NeverStop)
	//
	// // Start loop to sync iptables util rules
	// if kl.makeIPTablesUtilChains {
	// 	go wait.Until(kl.syncNetworkUtil, 1*time.Minute, wait.NeverStop)
	// }
	//
	// // Start a goroutine responsible for killing pods (that are not properly
	// // handled by pod workers).
	// go wait.Until(kl.podKiller, 1*time.Second, wait.NeverStop)
	//
	// // Start gorouting responsible for checking limits in resolv.conf
	// if kl.resolverConfig != "" {
	// 	go wait.Until(func() { kl.checkLimitsForResolvConf() }, 30*time.Second, wait.NeverStop)
	// }
	//
	// // Start component sync loops.
	// kl.statusManager.Start()
	// kl.probeManager.Start()
	//
	// // Start the pod lifecycle event generator.
	// kl.pleg.Start()
	// kl.syncLoop(updates, kl)
}

// GetAranClient returns the Rioos client.
// TODO: This is currently only required by network plugins. Replace
// with more specific methods.
func (kl *Nodelet) GetAranClient() clientset.Interface {
	return kl.aranClient
}

// GetClusterDNS returns a list of the DNS servers and a list of the DNS search
// domains of the cluster.
func (kl *Nodelet) GetClusterDNS(assembly *v1.Assembly) ([]string, []string, bool, error) {
	var hostDNS, hostSearch []string
	return hostDNS, hostSearch, false, nil
	//
	// // Get host DNS settings
	// if kl.resolverConfig != "" {
	// 	f, err := os.Open(kl.resolverConfig)
	// 	if err != nil {
	// 		return nil, nil, false, err
	// 	}
	// 	defer f.Close()
	//
	// 	hostDNS, hostSearch, err = kl.parseResolvConf(f)
	// 	if err != nil {
	// 		return nil, nil, false, err
	// 	}
	// }
	// useClusterFirstPolicy := ((pod.Spec.DNSPolicy == v1.DNSClusterFirst && !rioruntime.IsHostNetworkPod(pod)) || pod.Spec.DNSPolicy == v1.DNSClusterFirstWithHostNet)
	// if useClusterFirstPolicy && len(kl.clusterDNS) == 0 {
	// 	// clusterDNS is not known.
	// 	// pod with ClusterDNSFirst Policy cannot be created
	// 	kl.recorder.Eventf(pod, v1.EventTypeWarning, "MissingClusterDNS", "nodelet does not have ClusterDNS IP configured and cannot create Pod using %q policy. Falling back to DNSDefault policy.", pod.Spec.DNSPolicy)
	// 	log := fmt.Sprintf("nodelet does not have ClusterDNS IP configured and cannot create Pod using %q policy. pod: %q. Falling back to DNSDefault policy.", pod.Spec.DNSPolicy, format.Pod(pod))
	// 	kl.recorder.Eventf(kl.nodeRef, v1.EventTypeWarning, "MissingClusterDNS", log)
	//
	// 	// fallback to DNSDefault
	// 	useClusterFirstPolicy = false
	// }
	//
	// if !useClusterFirstPolicy {
	// 	// When the nodelet --resolv-conf flag is set to the empty string, use
	// 	// DNS settings that override the docker default (which is to use
	// 	// /etc/resolv.conf) and effectively disable DNS lookups. According to
	// 	// the bind documentation, the behavior of the DNS client library when
	// 	// "nameservers" are not specified is to "use the nameserver on the
	// 	// local machine". A nameserver setting of localhost is equivalent to
	// 	// this documented behavior.
	// 	if kl.resolverConfig == "" {
	// 		hostDNS = []string{"127.0.0.1"}
	// 		hostSearch = []string{"."}
	// 	} else {
	// 		hostSearch = kl.formDNSSearchForDNSDefault(hostSearch, pod)
	// 	}
	// 	return hostDNS, hostSearch, useClusterFirstPolicy, nil
	// }
	//
	// // for a pod with DNSClusterFirst policy, the cluster DNS server is the only nameserver configured for
	// // the pod. The cluster DNS server itself will forward queries to other nameservers that is configured to use,
	// // in case the cluster DNS server cannot resolve the DNS query itself
	// dns := make([]string, len(kl.clusterDNS))
	// for i, ip := range kl.clusterDNS {
	// 	dns[i] = ip.String()
	// }
	// dnsSearch := kl.formDNSSearch(hostSearch, pod)
	//
	// return dns, dnsSearch, useClusterFirstPolicy, nil
}

func (kl *Nodelet) getRuntimeProvisioner(instanceType v1.VirtualizationManger) (rioruntime.Runtime, error) {
	// if provision, ok := kl.runtime[instanceType]; ok {
	// 	return provision, nil
	// }
	// return nil, fmt.Errorf("can not found assembly virtualization type %v ",instanceType)
	return kl.runtime[v1.DockerEngine], nil
}

// deletePod deletes the pod from the internal state of the nodelet by:
// 1.  stopping the associated pod worker asynchronously
// 2.  signaling to kill the pod by sending on the podKillingCh channel
//
// deletePod returns an error if not all sources are ready or the pod is not
// found in the runtime cache.
func (kl *Nodelet) deletePod(pod *v1.Pod) error {
	if pod == nil {
		return fmt.Errorf("deletePod does not allow nil pod")
	}
	if !kl.sourcesReady.AllReady() {
		// If the sources aren't ready, skip deletion, as we may accidentally delete pods
		// for sources that haven't reported yet.
		return fmt.Errorf("skipping delete because sources aren't ready yet")
	}
	// kl.podWorkers.ForgetWorker(pod.UID)

	// Runtime cache may not have been updated to with the pod, but it's okay
	// because the periodic cleanup routine will attempt to delete again later.
	runningPods, err := kl.runtimeCache.GetPods()
	if err != nil {
		return fmt.Errorf("error listing containers: %v", err)
	}
	runningPod := rioruntime.Pods(runningPods).FindPod("", pod.UID)
	if runningPod.IsEmpty() {
		return fmt.Errorf("pod not found")
	}
	podPair := rioruntime.PodPair{APIPod: pod, RunningPod: &runningPod}

	kl.podKillingCh <- &podPair
	// TODO: delete the mirror pod here?

	// We leave the volume/directory cleanup to the periodic cleanup routine.
	return nil
}

// isOutOfDisk detects if pods can't fit due to lack of disk space.
func (kl *Nodelet) isOutOfDisk() bool {
	// Check disk space once globally and reject or accept all new pods.
	withinBounds, err := kl.diskSpaceManager.IsRuntimeDiskSpaceAvailable()
	// Assume enough space in case of errors.
	if err != nil {
		glog.Errorf("Failed to check if disk space is available for the runtime: %v", err)
	} else if !withinBounds {
		return true
	}

	withinBounds, err = kl.diskSpaceManager.IsRootDiskSpaceAvailable()
	// Assume enough space in case of errors.
	if err != nil {
		glog.Errorf("Failed to check if disk space is available on the root partition: %v", err)
	} else if !withinBounds {
		return true
	}
	return false
}

// rejectPod records an event about the pod with the given reason and message,
// and updates the pod to the failed phase in the status manage.
func (kl *Nodelet) rejectPod(pod *v1.Pod, reason, message string) {
	// kl.recorder.Eventf(pod, v1.EventTypeWarning, reason, message)
	// kl.statusManager.SetAssemblyStatus(pod, v1.PodStatus{
	// 	Phase:   v1.PodFailed,
	// 	Reason:  reason,
	// 	Message: "Pod " + message})
}

// canAdmitPod determines if a pod can be admitted, and gives a reason if it
// cannot. "pod" is new pod, while "pods" are all admitted pods
// The function returns a boolean value indicating whether the pod
// can be admitted, a brief single-word reason and a message explaining why
// the pod cannot be admitted.
func (kl *Nodelet) canAdmitPod(pods []*v1.Pod, pod *v1.Pod) (bool, string, string) {
	// the nodelet will invoke each pod admit handler in sequence
	// if any handler rejects, the pod is rejected.
	// TODO: move out of disk check into a pod admitter
	// TODO: out of resource eviction should have a pod admitter call-out
	attrs := &lifecycle.PodAdmitAttributes{Pod: pod, OtherPods: pods}
	for _, podAdmitHandler := range kl.admitHandlers {
		if result := podAdmitHandler.Admit(attrs); !result.Admit {
			return false, result.Reason, result.Message
		}
	}
	// TODO: When disk space scheduling is implemented (#11976), remove the out-of-disk check here and
	// add the disk space predicate to predicates.GeneralPredicates.
	if kl.isOutOfDisk() {
		glog.Warningf("Failed to admit pod %v - %s", format.Pod(pod), "predicate fails due to OutOfDisk")
		return false, "OutOfDisk", "cannot be started due to lack of disk space."
	}

	return true, "", ""
}


// LatestLoopEntryTime returns the last time in the sync loop monitor.
func (kl *Nodelet) LatestLoopEntryTime() time.Time {
	val := kl.syncLoopMonitor.Load()
	if val == nil {
		return time.Time{}
	}
	return val.(time.Time)
}

// updateRuntimeUp calls the container runtime status callback, initializing
// the runtime dependent modules when the container runtime first comes up,
// and returns an error if the status check fails.  If the status check is OK,
// update the container runtime uptime in the nodelet runtimeState.
func (kl *Nodelet) updateRuntimeUp() {
	s, err := kl.runtime[v1.DockerEngine].Status()
	if err != nil {
		glog.Errorf("Container runtime sanity check failed: %v", err)
		return
	}
	// rkt uses the legacy, non-CRI integration. Don't check the runtime
	// conditions for it.
	if kl.nodeletConfiguration.ContainerRuntime != nodetypes.RktContainerRuntime {
		if s == nil {
			glog.Errorf("Container runtime status is nil")
			return
		}
		// Periodically log the whole runtime status for debugging.
		// TODO(random-liu): Consider to send node event when optional
		// condition is unmet.
		glog.V(4).Infof("Container runtime status: %v", s)
		networkReady := s.GetRuntimeCondition(rioruntime.NetworkReady)
		if networkReady == nil || !networkReady.Status {
			glog.Errorf("Container runtime network not ready: %v", networkReady)
			kl.runtimeState.setNetworkState(fmt.Errorf("runtime network not ready: %v", networkReady))
		} else {
			// Set nil if the container runtime network is ready.
			kl.runtimeState.setNetworkState(nil)
		}
		// TODO(random-liu): Add runtime error in runtimeState, and update it
		// when runtime is not ready, so that the information in RuntimeReady
		// condition will be propagated to NodeReady condition.
		runtimeReady := s.GetRuntimeCondition(rioruntime.RuntimeReady)
		// If RuntimeReady is not set or is false, report an error.
		if runtimeReady == nil || !runtimeReady.Status {
			glog.Errorf("Container runtime not ready: %v", runtimeReady)
			return
		}
	}
	kl.oneTimeInitializer.Do(kl.initializeRuntimeDependentModules)
	kl.runtimeState.setRuntimeSync(kl.clock.Now())
}

// updateCloudProviderFromMachineInfo updates the node's provider ID field
// from the given cadvisor machine info.
func (kl *Nodelet) updateCloudProviderFromMachineInfo(node *v1.Node, info *cadvisorapi.MachineInfo) {
	if info.CloudProvider != cadvisorapi.UnknownProvider &&
		info.CloudProvider != cadvisorapi.Baremetal {
		// The cloud providers from pkg/cloudprovider/providers/* that update ProviderID
		// will use the format of cloudprovider://project/availability_zone/instance_name
		// here we only have the cloudprovider and the instance name so we leave project
		// and availability zone empty for compatibility.
		node.Spec.ProviderID = strings.ToLower(string(info.CloudProvider)) +
			":////" + string(info.InstanceID)
	}
}

// GetConfiguration returns the NodeletConfiguration used to configure the nodelet.
func (kl *Nodelet) GetConfiguration() componentconfig.NodeletConfiguration {
	return kl.nodeletConfiguration
}

// BirthCry sends an event that the nodelet has started up.
func (kl *Nodelet) BirthCry() {
	// Make an event that nodelet restarted.
	kl.recorder.Eventf(kl.nodeRef, v1.EventTypeNormal, events.StartingNodelet, "Starting nodelet.")
}

// StreamingConnectionIdleTimeout returns the timeout for streaming connections to the HTTP server.
func (kl *Nodelet) StreamingConnectionIdleTimeout() time.Duration {
	return kl.streamingConnectionIdleTimeout
}

// ResyncInterval returns the interval used for periodic syncs.
func (kl *Nodelet) ResyncInterval() time.Duration {
	return kl.resyncInterval
}

// ListenAndServe runs the nodelet HTTP server.
func (kl *Nodelet) ListenAndServe(address net.IP, port uint, tlsOptions *server.TLSOptions, auth server.AuthInterface, enableDebuggingHandlers, enableContentionProfiling bool) {
	server.ListenAndServeNodeletServer(kl, kl.resourceAnalyzer, address, port, tlsOptions, auth, enableDebuggingHandlers, enableContentionProfiling, kl.runtime[v1.DockerEngine], kl.criHandler)
}

// Delete the eligible dead container instances in a pod. Depending on the configuration, the latest dead containers may be kept around.
func (kl *Nodelet) cleanUpContainersInPod(podId types.UID, exitedContainerID string) {
	// if podStatus, err := kl.podCache.Get(podId); err == nil {
	// 	removeAll := false
	// if syncedPod, ok := kl.assemblyManager.GetAssemblyByUID(podId); ok {
	// 	// When an evicted pod has already synced, all containers can be removed.
	// 	removeAll = eviction.PodIsEvicted(syncedPod.Status)
	// }
	// 	kl.containerDeletor.deleteContainersInPod(exitedContainerID, podStatus, removeAll)
	// }
}

// isSyncPodWorthy filters out events that are not worthy of pod syncing
func isSyncPodWorthy(event *pleg.PodLifecycleEvent) bool {
	// ContatnerRemoved doesn't affect pod state
	return event.Type != pleg.ContainerRemoved
}

// Gets the streaming server configuration to use with in-process CRI shims.
func getStreamingConfig(nodeCfg *componentconfig.NodeletConfiguration, nodeDeps *NodeletDeps) *streaming.Config {
	config := &streaming.Config{
		// Use a relative redirect (no scheme or host).
		BaseURL: &url.URL{
			Path: "/cri/",
		},
		StreamIdleTimeout:               nodeCfg.StreamingConnectionIdleTimeout.Duration,
		StreamCreationTimeout:           streaming.DefaultConfig.StreamCreationTimeout,
		SupportedRemoteCommandProtocols: streaming.DefaultConfig.SupportedRemoteCommandProtocols,
		SupportedPortForwardProtocols:   streaming.DefaultConfig.SupportedPortForwardProtocols,
	}
	if nodeDeps.TLSOptions != nil {
		config.TLSConfig = nodeDeps.TLSOptions.Config
	}
	return config
}

// func (kl *Nodelet) getRuntime(provision string)  noderuntime.Runtime {
//    if provision != "" {
//       return kl.runtime[provision]
// 	 }
// 	 return kl.runtime[DefaultRuntime]
// }

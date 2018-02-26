// Copyright (c) 2018 Rio Advancement Inc.

// Package options provides the flags used for the controller manager.
//
package options

import (
	"fmt"
	"strings"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/client/leaderelection"
	"gitlab.com/rioos/beedi/pkg/master/ports"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	// add the rioos feature gates
	_ "gitlab.com/rioos/beedi/pkg/features"

	"github.com/spf13/pflag"
)

// CMServer is the main context object for the controller manager.
type CMServer struct {
	componentconfig.RioControllerManagerConfiguration

	APIServer   string
	WatchServer string
	RioConfig   string
}

// NewCMServer creates a new CMServer with a default config.
func NewCMServer() *CMServer {

	s := CMServer{
		RioControllerManagerConfiguration: componentconfig.RioControllerManagerConfiguration{
			Controllers:                                     []string{"*"},
			Port:                                            ports.ControllerManagerPort,
			Address:                                         "0.0.0.0",
			ConcurrentServiceSyncs:                          1,
			LookupCacheSizeForRC:                            4096,
			LookupCacheSizeForRS:                            4096,
			ConcurrentRSSyncs:                               1,
			LookupCacheSizeForDaemonSet:                     1024,
			ServiceSyncPeriod:                               metav1.Duration{Duration: 5 * time.Minute},
			RouteReconciliationPeriod:                       metav1.Duration{Duration: 10 * time.Second},
			ResourceQuotaSyncPeriod:                         metav1.Duration{Duration: 5 * time.Minute},
			NamespaceSyncPeriod:                             metav1.Duration{Duration: 5 * time.Minute},
			HorizontalPodAutoscalerSyncPeriod:               metav1.Duration{Duration: 30 * time.Second},
			HorizontalScalerSyncPeriod:                      metav1.Duration{Duration: 30 * time.Second},
			HorizontalPodAutoscalerUpscaleForbiddenWindow:   metav1.Duration{Duration: 3 * time.Minute},
			HorizontalPodAutoscalerDownscaleForbiddenWindow: metav1.Duration{Duration: 5 * time.Minute},
			VerticalPodAutoscalerSyncPeriod:                 metav1.Duration{Duration: 30 * time.Second},
			VerticalScalerSyncPeriod:                        metav1.Duration{Duration: 30 * time.Second},
			VerticalPodAutoscalerUpscaleForbiddenWindow:     metav1.Duration{Duration: 3 * time.Minute},
			VerticalPodAutoscalerDownscaleForbiddenWindow:   metav1.Duration{Duration: 5 * time.Minute},
			DeploymentControllerSyncPeriod:                  metav1.Duration{Duration: 30 * time.Second},
			MinResyncPeriod:                                 metav1.Duration{Duration: 12 * time.Hour},
			RegisterRetryCount:                              10,
			AssemblyEvictionTimeout:                         metav1.Duration{Duration: 5 * time.Minute},
			NodeMonitorGracePeriod:                          metav1.Duration{Duration: 40 * time.Second},
			NodeStartupGracePeriod:                          metav1.Duration{Duration: 60 * time.Second},
			NodeMonitorPeriod:                               metav1.Duration{Duration: 5 * time.Second},
			ClusterName:                                     "rioos",
			NodeCIDRMaskSize:                                24,
			ConfigureCloudRoutes:                            true,
			TerminatedPodGCThreshold:                        12500,
			VolumeConfiguration: componentconfig.VolumeConfiguration{
				EnableHostPathProvisioning: false,
				EnableDynamicProvisioning:  true,
				PersistentVolumeRecyclerConfiguration: componentconfig.PersistentVolumeRecyclerConfiguration{
					MaximumRetry:             3,
					MinimumTimeoutNFS:        300,
					IncrementTimeoutNFS:      30,
					MinimumTimeoutHostPath:   60,
					IncrementTimeoutHostPath: 30,
				},
			},
			ContentType:                           "application/json",
			RioosAPIQPS:                           20.0,
			RioosAPIBurst:                         30,
			LeaderElection:                        leaderelection.DefaultLeaderElectionConfiguration(),
			ControllerStartInterval:               metav1.Duration{Duration: 0 * time.Second},
			EnableGarbageCollector:                true,
			ConcurrentGCSyncs:                     20,
			ClusterSigningCertFile:                "/var/lib/rioos/cache/keys/ca.pem",
			ClusterSigningKeyFile:                 "/var/lib/rioos/cache/keys/ca.key",
			ReconcilerSyncLoopPeriod:              metav1.Duration{Duration: 60 * time.Second},
			EnableTaintManager:                    true,
			HorizontalPodAutoscalerUseRESTClients: false,
			VerticalPodAutoscalerUseRESTClients:   false,
			LoadBalanceProvider:                   "vulcand",
			DnsProvider:                           "powerdns",
			DnsEndpoint:                           "http://localhost:8081",
		},
	}
	s.LeaderElection.LeaderElect = false
	return &s
}

// AddFlags adds flags for a specific CMServer to the specified FlagSet
func (s *CMServer) AddFlags(fs *pflag.FlagSet, allControllers []string, disabledByDefaultControllers []string) {

	//Required. START
	fs.StringVar(&s.APIServer, "api-server", s.APIServer, "The address of the RioOS API server (overrides any value in rioconfig)")
	fs.StringVar(&s.WatchServer, "watch-server", s.WatchServer, "The address of the RioOS Watch server (overrides any value in rioconfig)")
	fs.StringVar(&s.RioConfig, "rioconfig", s.RioConfig, "Path to rio controller file with authorization and master location information.")
	fs.StringSliceVar(&s.Controllers, "controllers", s.Controllers, fmt.Sprintf(""+
		"A list of controllers to enable.  '*' enables all on-by-default controllers, 'foo' enables the controller "+
		"named 'foo', '-foo' disables the controller named 'foo'.\nAll controllers: %s\nDisabled-by-default controllers: %s",
		strings.Join(allControllers, ", "), strings.Join(disabledByDefaultControllers, ", ")))
	fs.Int32Var(&s.Port, "port", s.Port, "The port that the controller-manager's http service runs on")
	fs.Var(componentconfig.IPVar{Val: &s.Address}, "address", "The IP address to serve on (set to 0.0.0.0 for all interfaces)")
	fs.BoolVar(&s.UseServiceAccountCredentials, "use-service-account-credentials", s.UseServiceAccountCredentials, "If true, use individual service account credentials for each controller.")
	fs.Int32Var(&s.ConcurrentDeploymentSyncs, "concurrent-deployment-syncs", s.ConcurrentDeploymentSyncs, "The number of deployment objects that are allowed to sync concurrently. Larger number = more responsive deployments, but more CPU (and network) load")
	fs.Int32Var(&s.ConcurrentNamespaceSyncs, "concurrent-namespace-syncs", s.ConcurrentNamespaceSyncs, "The number of namespace objects that are allowed to sync concurrently. Larger number = more responsive namespace termination, but more CPU (and network) load")
	fs.Int32Var(&s.ConcurrentSATokenSyncs, "concurrent-serviceaccount-token-syncs", s.ConcurrentSATokenSyncs, "The number of service account token objects that are allowed to sync concurrently. Larger number = more responsive token generation, but more CPU (and network) load")
	fs.StringVar(&s.LoadBalanceProvider, "load-balance-provider", s.LoadBalanceProvider, "The provider of load balance services. Default vulcand")
	fs.StringVar(&s.DnsProvider, "dns-provider", s.DnsProvider, "The provider of DNS services. Default powerDNS")
	fs.StringVar(&s.DnsEndpoint, "dns-endpoint", s.DnsEndpoint, "The Provider DNS server endpoint. Default http://localhost:8081")
	fs.StringVar(&s.DnsApiKey, "dns-apikey", s.DnsApiKey, "The provider DNS server api key. Default rioos_api_key")
	//REQUIRED: END

	//START: NEEDS discussion
	fs.DurationVar(&s.ServiceSyncPeriod.Duration, "service-sync-period", s.ServiceSyncPeriod.Duration, "The period for syncing services with their external load balancers")
	fs.DurationVar(&s.RouteReconciliationPeriod.Duration, "route-reconciliation-period", s.RouteReconciliationPeriod.Duration, "The period for reconciling routes created for Nodes by cloud provider.")
	fs.DurationVar(&s.ResourceQuotaSyncPeriod.Duration, "resource-quota-sync-period", s.ResourceQuotaSyncPeriod.Duration, "The period for syncing quota usage status in the system")
	fs.DurationVar(&s.NamespaceSyncPeriod.Duration, "namespace-sync-period", s.NamespaceSyncPeriod.Duration, "The period for syncing namespace life-cycle updates")
	fs.DurationVar(&s.MinResyncPeriod.Duration, "min-resync-period", s.MinResyncPeriod.Duration, "The resync period in reflectors will be random between MinResyncPeriod and 2*MinResyncPeriod")

	fs.DurationVar(&s.HorizontalPodAutoscalerSyncPeriod.Duration, "horizontal-autoscaler-sync-period", s.HorizontalPodAutoscalerSyncPeriod.Duration, "The period for syncing the number of pods in horizontal pod autoscaler.")
	fs.DurationVar(&s.HorizontalPodAutoscalerUpscaleForbiddenWindow.Duration, "horizontal-autoscaler-upscale-delay", s.HorizontalPodAutoscalerUpscaleForbiddenWindow.Duration, "The period since last upscale, before another upscale can be performed in horizontal pod autoscaler.")
	fs.DurationVar(&s.HorizontalPodAutoscalerDownscaleForbiddenWindow.Duration, "horizontal-autoscaler-downscale-delay", s.HorizontalPodAutoscalerDownscaleForbiddenWindow.Duration, "The period since last downscale, before another downscale can be performed in horizontal pod autoscaler.")
	fs.DurationVar(&s.VerticalPodAutoscalerSyncPeriod.Duration, "vertical-autoscaler-sync-period", s.VerticalPodAutoscalerSyncPeriod.Duration, "The period for syncing the number of pods in vertical pod autoscaler.")
	fs.DurationVar(&s.VerticalPodAutoscalerUpscaleForbiddenWindow.Duration, "vertical-autoscaler-upscale-delay", s.VerticalPodAutoscalerUpscaleForbiddenWindow.Duration, "The period since last upscale, before another upscale can be performed in vertical pod autoscaler.")
	fs.DurationVar(&s.VerticalPodAutoscalerDownscaleForbiddenWindow.Duration, "vertical-autoscaler-downscale-delay", s.VerticalPodAutoscalerDownscaleForbiddenWindow.Duration, "The period since last downscale, before another downscale can be performed in vertical pod autoscaler.")
	fs.DurationVar(&s.AssemblyEvictionTimeout.Duration, "assembly-eviction-timeout", s.AssemblyEvictionTimeout.Duration, "The grace period for deleting assemblys on failed nodes.")
	//END: NEEDS discussion

	//REQUIRED: START
	fs.DurationVar(&s.NodeMonitorGracePeriod.Duration, "node-monitor-grace-period", s.NodeMonitorGracePeriod.Duration,
		"Amount of time which we allow running Node to be unresponsive before marking it unhealthy. "+
			"Must be N times more than nodelet's nodeStatusUpdateFrequency, "+
			"where N means number of retries allowed for nodelet to post node status.")
	fs.DurationVar(&s.NodeStartupGracePeriod.Duration, "node-startup-grace-period", s.NodeStartupGracePeriod.Duration,
		"Amount of time which we allow starting Node to be unresponsive before marking it unhealthy.")
	fs.DurationVar(&s.NodeMonitorPeriod.Duration, "node-monitor-period", s.NodeMonitorPeriod.Duration,
		"The period for syncing NodeStatus in NodeController.")
	fs.StringVar(&s.ServiceAccountKeyFile, "service-account-private-key-file", s.ServiceAccountKeyFile, "Filename containing a PEM-encoded private RSA or ECDSA key used to sign service account tokens.")

	//REQUIRED: ClusterSigningCertFile, Do we need it ?
	fs.StringVar(&s.ClusterSigningCertFile, "cluster-signing-cert-file", s.ClusterSigningCertFile, "Filename containing a PEM-encoded X509 CA certificate used to issue cluster-scoped certificates")
	fs.StringVar(&s.ClusterSigningKeyFile, "cluster-signing-key-file", s.ClusterSigningKeyFile, "Filename containing a PEM-encoded RSA or ECDSA private key used to sign cluster-scoped certificates")
	fs.DurationVar(&s.ClusterSigningDuration.Duration, "experimental-cluster-signing-duration", s.ClusterSigningDuration.Duration, "The length of duration signed certificates will be given.")

	fs.BoolVar(&s.EnableProfiling, "profiling", true, "Enable profiling via web interface host:port/debug/pprof/")
	fs.BoolVar(&s.EnableContentionProfiling, "contention-profiling", false, "Enable lock contention profiling, if profiling is enabled")

	fs.StringVar(&s.ClusterName, "cluster-name", s.ClusterName, "The instance prefix for the cluster")
	fs.StringVar(&s.ClusterCIDR, "cluster-cidr", s.ClusterCIDR, "CIDR Range for Pods in cluster.")
	fs.StringVar(&s.ServiceCIDR, "service-cluster-ip-range", s.ServiceCIDR, "CIDR Range for Services in cluster.")
	fs.Int32Var(&s.NodeCIDRMaskSize, "node-cidr-mask-size", s.NodeCIDRMaskSize, "Mask size for node cidr in cluster.")
	fs.BoolVar(&s.AllocateNodeCIDRs, "allocate-node-cidrs", false,
		"Should CIDRs for Pods be allocated and set on the cloud provider.")
	fs.StringVar(&s.CIDRAllocatorType, "cidr-allocator-type", "RangeAllocator",
		"Type of CIDR allocator to use")
	fs.BoolVar(&s.ConfigureCloudRoutes, "configure-cloud-routes", true, "Should CIDRs allocated by allocate-node-cidrs be configured on the cloud provider.")
	fs.StringVar(&s.RootCAFile, "root-ca-file", s.RootCAFile, "If set, this root certificate authority will be included in service account's token secret. This must be a valid PEM-encoded CA bundle.")
	fs.StringVar(&s.ContentType, "rioos-api-content-type", s.ContentType, "Content type of requests sent to apiserver. Default: application/json")
	fs.Float32Var(&s.RioosAPIQPS, "rioos-api-qps", s.RioosAPIQPS, "QPS to use while talking with rioos apiserver")
	fs.Int32Var(&s.RioosAPIBurst, "rioos-api-burst", s.RioosAPIBurst, "Burst to use while talking with rioos apiserver")

	fs.DurationVar(&s.ControllerStartInterval.Duration, "controller-start-interval", s.ControllerStartInterval.Duration, "Interval between starting controller managers.")

	fs.BoolVar(&s.EnableGarbageCollector, "enable-garbage-collector", s.EnableGarbageCollector, "Enables the generic garbage collector. MUST be synced with the corresponding flag of the rioos-apiserver.")
	fs.Int32Var(&s.ConcurrentGCSyncs, "concurrent-gc-syncs", s.ConcurrentGCSyncs, "The number of garbage collector workers that are allowed to sync concurrently.")
	fs.Float32Var(&s.NodeEvictionRate, "node-eviction-rate", 0.1, "Number of nodes per second on which pods are deleted in case of node failure when a zone is healthy (see --unhealthy-zone-threshold for definition of healthy/unhealthy). Zone refers to entire cluster in non-multizone clusters.")
	fs.Float32Var(&s.SecondaryNodeEvictionRate, "secondary-node-eviction-rate", 0.01, "Number of nodes per second on which pods are deleted in case of node failure when a zone is unhealthy (see --unhealthy-zone-threshold for definition of healthy/unhealthy). Zone refers to entire cluster in non-multizone clusters. This value is implicitly overridden to 0 if the cluster size is smaller than --large-cluster-size-threshold.")
	fs.Int32Var(&s.LargeClusterSizeThreshold, "large-cluster-size-threshold", 50, "Number of nodes from which NodeController treats the cluster as large for the eviction logic purposes. --secondary-node-eviction-rate is implicitly overridden to 0 for clusters this size or smaller.")
	fs.Float32Var(&s.UnhealthyZoneThreshold, "unhealthy-zone-threshold", 0.55, "Fraction of Nodes in a zone which needs to be not Ready (minimum 3) for zone to be treated as unhealthy. ")
	fs.BoolVar(&s.DisableAttachDetachReconcilerSync, "disable-attach-detach-reconcile-sync", false, "Disable volume attach detach reconciler sync. Disabling this may cause volumes to be mismatched with pods. Use wisely.")
	fs.DurationVar(&s.ReconcilerSyncLoopPeriod.Duration, "attach-detach-reconcile-sync-period", s.ReconcilerSyncLoopPeriod.Duration, "The reconciler sync wait time between volume attach detach. This duration must be larger than one second, and increasing this value from the default may allow for volumes to be mismatched with pods.")
	fs.BoolVar(&s.EnableTaintManager, "enable-taint-manager", s.EnableTaintManager, "WARNING: Beta feature. If set to true enables NoExecute Taints and will evict all not-tolerating Pod running on Nodes tainted with this kind of Taints.")
	//REQUIRED: END

	leaderelection.BindFlags(&s.LeaderElection, fs)

	utilfeature.DefaultFeatureGate.AddFlag(fs)
}

// Validate is used to validate the options and config before launching the controller manager
func (s *CMServer) Validate(allControllers []string, disabledByDefaultControllers []string) error {
	var errs []error

	allControllersSet := sets.NewString(allControllers...)
	for _, controller := range s.Controllers {
		if controller == "*" {
			continue
		}
		if strings.HasPrefix(controller, "-") {
			controller = controller[1:]
		}

		if !allControllersSet.Has(controller) {
			errs = append(errs, fmt.Errorf("%q is not in the list of known controllers", controller))
		}
	}

	return utilerrors.NewAggregate(errs)
}

// Copyright (c) 2018 Rio Advancement Inc.

package options

import (
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/client/leaderelection"
	"gitlab.com/rioos/beedi/pkg/master/ports"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"

	// add the Rioos feature gates
	_ "gitlab.com/rioos/beedi/pkg/features"

	"github.com/spf13/pflag"
)

// CloudControllerMangerServer is the main context object for the controller manager.
type CloudControllerManagerServer struct {
	componentconfig.RioControllerManagerConfiguration

	AranServer string
	RioConfig  string

	// NodeStatusUpdateFrequency is the freuency at which the controller updates nodes' status
	NodeStatusUpdateFrequency meta_v1.Duration
}

// NewCloudControllerManagerServer creates a new ExternalCMServer with a default config.
func NewCloudControllerManagerServer() *CloudControllerManagerServer {
	s := CloudControllerManagerServer{
		RioControllerManagerConfiguration: componentconfig.RioControllerManagerConfiguration{
			Port:                    ports.CloudControllerManagerPort,
			Address:                 "0.0.0.0",
			ConcurrentServiceSyncs:  1,
			MinResyncPeriod:         meta_v1.Duration{Duration: 12 * time.Hour},
			NodeMonitorPeriod:       meta_v1.Duration{Duration: 5 * time.Second},
			ClusterName:             "rioos",
			ConfigureCloudRoutes:    true,
			ContentType:             "application/json",
			RioosAPIQPS:             20.0,
			RioosAPIBurst:           30,
			LeaderElection:          leaderelection.DefaultLeaderElectionConfiguration(),
			ControllerStartInterval: met_v1.Duration{Duration: 0 * time.Second},
		},
		NodeStatusUpdateFrequency: meta_v1.Duration{Duration: 5 * time.Minute},
	}
	s.LeaderElection.LeaderElect = true
	return &s
}

// AddFlags adds flags for a specific ExternalCMServer to the specified FlagSet
func (s *CloudControllerManagerServer) AddFlags(fs *pflag.FlagSet) {
	//Beedi flags

	fs.StringVar(&s.AranServer, "api-server", s.AranServer, "The address of the Rioos API server (overrides any value in beedi config)")
	fs.StringVar(&s.RioConfig, "rioconfig", s.RioConfig, "Path to beedi config file with authorization and master location information.")

	// Rioos flags
	fs.Int32Var(&s.Port, "port", s.Port, "The port that the cloud-controller-manager's http service runs on")
	fs.Var(componentconfig.IPVar{Val: &s.Address}, "address", "The IP address to serve on (set to 0.0.0.0 for all interfaces)")
	fs.StringVar(&s.CloudProvider, "cloud-provider", s.CloudProvider, "The provider of cloud services. Cannot be empty.")
	fs.StringVar(&s.CloudConfigFile, "cloud-config", s.CloudConfigFile, "The path to the cloud provider configuration file.  Empty string for no configuration file.")
	fs.DurationVar(&s.MinResyncPeriod.Duration, "min-resync-period", s.MinResyncPeriod.Duration, "The resync period in reflectors will be random between MinResyncPeriod and 2*MinResyncPeriod")
	fs.DurationVar(&s.NodeMonitorPeriod.Duration, "node-monitor-period", s.NodeMonitorPeriod.Duration,
		"The period for syncing NodeStatus in NodeController.")
	fs.DurationVar(&s.NodeStatusUpdateFrequency.Duration, "node-status-update-frequency", s.NodeStatusUpdateFrequency.Duration, "Specifies how often the controller updates nodes' status.")
	fs.StringVar(&s.ServiceAccountKeyFile, "service-account-private-key-file", s.ServiceAccountKeyFile, "Filename containing a PEM-encoded private RSA or ECDSA key used to sign service account tokens.")
	fs.BoolVar(&s.UseServiceAccountCredentials, "use-service-account-credentials", s.UseServiceAccountCredentials, "If true, use individual service account credentials for each controller.")
	fs.DurationVar(&s.RouteReconciliationPeriod.Duration, "route-reconciliation-period", s.RouteReconciliationPeriod.Duration, "The period for reconciling routes created for Nodes by cloud provider.")
	fs.BoolVar(&s.ConfigureCloudRoutes, "configure-cloud-routes", true, "Should CIDRs allocated by allocate-node-cidrs be configured on the cloud provider.")
	fs.BoolVar(&s.EnableProfiling, "profiling", true, "Enable profiling via web interface host:port/debug/pprof/")
	fs.BoolVar(&s.EnableContentionProfiling, "contention-profiling", false, "Enable lock contention profiling, if profiling is enabled")
	fs.StringVar(&s.ClusterCIDR, "cluster-cidr", s.ClusterCIDR, "CIDR Range for Pods in cluster.")
	fs.BoolVar(&s.AllocateNodeCIDRs, "allocate-node-cidrs", false, "Should CIDRs for Pods be allocated and set on the cloud provider.")
	fs.StringVar(&s.ContentType, "rioos-api-content-type", s.ContentType, "Content type of requests sent to apiserver.")
	fs.Float32Var(&s.RioosAPIQPS, "rioos-api-qps", s.RioosAPIQPS, "QPS to use while talking with rioos apiserver")
	fs.Int32Var(&s.RioosAPIBurst, "rioos-api-burst", s.RioosAPIBurst, "Burst to use while talking with rioos apiserver")
	fs.DurationVar(&s.ControllerStartInterval.Duration, "controller-start-interval", s.ControllerStartInterval.Duration, "Interval between starting controller managers.")

	leaderelection.BindFlags(&s.LeaderElection, fs)

	utilfeature.DefaultFeatureGate.AddFlag(fs)
}

// Copyright (c) 2018 Rio Advancement Inc.

// Package options provides the scheduler flags
package options

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/client/leaderelection"
	nodeletapis "gitlab.com/rioos/beedi/pkg/nodelet/apis"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/factory"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	"time"

	// add the rioos feature gates
	_ "gitlab.com/rioos/beedi/pkg/features"

	"github.com/spf13/pflag"
)

// SchedulerPolicySettingMapKey defines the key of the element in the
// scheduler's policy SettingMap that contains scheduler's policy config.
const SchedulerPolicySettingMapKey string = "policy.cfg"

// SchedulerServer has all the context and params needed to run a Scheduler
type SchedulerServer struct {
	componentconfig.RioSchedulerConfiguration
	// Master is the address of the Rioos API server (overrides any
	// value in rioconfig).
	APIServer   string
	WatchServer string
	// Rioosconfig is Path to rioconfig file with authorization and master
	// location information.
	RioConfig string
	// Dynamic conifguration for scheduler features.
}

// NewSchedulerServer creates a new SchedulerServer with default parameters
func NewSchedulerServer() *SchedulerServer {
	cfg := componentconfig.RioSchedulerConfiguration{
		HardAssemblyAffinitySymmetricWeight: api.DefaultHardAssemblyAffinitySymmetricWeight,
		LeaderElection: componentconfig.LeaderElectionConfiguration{
			LeaderElect: false,
		},
		MinResyncPeriod: metav1.Duration{Duration: 12 * time.Hour},
	}
	componentconfig.SetDefaults_RioSchedulerConfiguration(&cfg)
	cfg.LeaderElection.LeaderElect = true
	s := SchedulerServer{
		RioSchedulerConfiguration: cfg,
	}
	return &s
}

// AddFlags adds flags for a specific SchedulerServer to the specified FlagSet
func (s *SchedulerServer) AddFlags(fs *pflag.FlagSet) {
	fs.Int32Var(&s.Port, "port", s.Port, "The port that the scheduler's http service runs on")
	fs.StringVar(&s.Address, "address", s.Address, "The IP address to serve on (set to 0.0.0.0 for all interfaces)")
	fs.StringVar(&s.AlgorithmProvider, "algorithm-provider", s.AlgorithmProvider, "The scheduling algorithm provider to use, one of: "+factory.ListAlgorithmProviders())
	fs.StringVar(&s.APIServer, "api-server", s.APIServer, "The address of the RioOS API server (overrides any value in beedi config)")
	fs.StringVar(&s.WatchServer, "watch-server", s.WatchServer, "The address of the RioOS Watch server (overrides any value in rioconfig)")
	fs.StringVar(&s.RioConfig, "rioconfig", s.RioConfig, "Path to rio scheduler config file with authorization and master location information.")

	fs.StringVar(&s.PolicyConfigFile, "policy-config-file", s.PolicyConfigFile, "File with scheduler policy configuration. This file is used if policy SettingMap is not provided or --use-legacy-policy-config==true")
	usage := fmt.Sprintf("Name of the SettingMap object that contains scheduler's policy configuration. It must exist in the system namespace before scheduler initialization if --use-legacy-policy-config==false. The config must be provided as the value of an element in 'Data' map with the key='%v'", SchedulerPolicySettingMapKey)
	fs.StringVar(&s.PolicySettingMapName, "policy-settingmap", s.PolicySettingMapName, usage)
	fs.StringVar(&s.PolicySettingMapNamespace, "policy-settingmap-namespace", s.PolicySettingMapNamespace, "The namespace where policy SettingMap is located. The system namespace will be used if this is not provided or is empty.")
	fs.BoolVar(&s.UseLegacyPolicyConfig, "use-legacy-policy-config", false, "When set to true, scheduler will ignore policy SettingMap and uses policy config file")
	fs.BoolVar(&s.EnableProfiling, "profiling", true, "Enable profiling via web interface host:port/debug/pprof/")
	fs.BoolVar(&s.EnableContentionProfiling, "contention-profiling", false, "Enable lock contention profiling, if profiling is enabled")
	fs.StringVar(&s.ContentType, "rioos-api-content-type", s.ContentType, "Content type of requests sent to apiserver.")
	fs.Float32Var(&s.RioosAPIQPS, "rioos-api-qps", s.RioosAPIQPS, "QPS to use while talking with rioos apiserver")
	fs.Int32Var(&s.RioosAPIBurst, "rioos-api-burst", s.RioosAPIBurst, "Burst to use while talking with rioos apiserver")
	fs.StringVar(&s.SchedulerName, "scheduler-name", s.SchedulerName, "Name of the scheduler, used to select which pods will be processed by this scheduler, based on pod's \"spec.SchedulerName\".")
	fs.StringVar(&s.LockObjectNamespace, "lock-object-namespace", s.LockObjectNamespace, "Define the namespace of the lock object.")
	fs.StringVar(&s.LockObjectName, "lock-object-name", s.LockObjectName, "Define the name of the lock object.")
	fs.IntVar(&s.HardPodAffinitySymmetricWeight, "hard-pod-affinity-symmetric-weight", api.DefaultHardPodAffinitySymmetricWeight,
		"RequiredDuringScheduling affinity is not symmetric, but there is an implicit PreferredDuringScheduling affinity rule corresponding "+
			"to every RequiredDuringScheduling affinity rule. --hard-pod-affinity-symmetric-weight represents the weight of implicit PreferredDuringScheduling affinity rule.")
	fs.MarkDeprecated("hard-pod-affinity-symmetric-weight", "This option was moved to the policy configuration file")
	fs.StringVar(&s.FailureDomains, "failure-domains", nodeletapis.DefaultFailureDomains, "Indicate the \"all topologies\" set for an empty topologyKey when it's used for PreferredDuringScheduling pod anti-affinity.")
	fs.MarkDeprecated("failure-domains", "Doesn't have any effect. Will be removed in future version.")
	fs.StringVar(&s.ServiceAccountKeyFile, "service-account-private-key-file", s.ServiceAccountKeyFile, "Filename containing a PEM-encoded private RSA or ECDSA key used to sign service account tokens.")
	fs.BoolVar(&s.UseServiceAccountCredentials, "use-service-account-credentials", s.UseServiceAccountCredentials, "If true, use individual service account credentials for each controller.")
	fs.StringVar(&s.RootCAFile, "root-ca-file", s.RootCAFile, "If set, this root certificate authority will be included in service account's token secret. This must be a valid PEM-encoded CA bundle.")
	leaderelection.BindFlags(&s.LeaderElection, fs)
	utilfeature.DefaultFeatureGate.AddFlag(fs)
}

/* Copyright (c) 2018 Rio Advancement Inc. */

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

// GMServer is the main context object for the controller manager.
type GMServer struct {
	componentconfig.RioGulpdManagerConfiguration
	SecurityOptions *GulpdSecurityOptions
	AranServer      string
	WatchServer     string
	RioConfig       string
	RootDirectory   string
}

type GulpdSecurityOptions struct {
	SlackApiKey  string
	SlackChannel string
}

// NewGMServer creates a new GMServer with a default config.
func NewGMServer() *GMServer {

	s := GMServer{
		SecurityOptions: &GulpdSecurityOptions{},
		RioConfig:       "/var/lib/rioos/gulp/gulpd.conf",
		RootDirectory:   "/var/lib/rioos/gulp/",
		RioGulpdManagerConfiguration: componentconfig.RioGulpdManagerConfiguration{
			Controllers:              []string{"*"},
			Port:                     ports.GulpdPort,
			Address:                  "0.0.0.0",
			ResourceQuotaSyncPeriod:  meta_v1.Duration{Duration: 5 * time.Minute},
			MinResyncPeriod:          meta_v1.Duration{Duration: 12 * time.Hour},
			ClusterName:              "rioos",
			ContentType:              "application/json",
			RioosAPIQPS:              20.0,
			RioosAPIBurst:            30,
			LeaderElection:           leaderelection.DefaultLeaderElectionConfiguration(),
			ControllerStartInterval:  meta_v1.Duration{Duration: 0 * time.Second},
			ClusterSigningCertFile:   "/var/lib/rioos/cache/keys/ca.pem",
			ClusterSigningKeyFile:    "/var/lib/rioos/cache/keys/ca.key",
			ReconcilerSyncLoopPeriod: meta_v1.Duration{Duration: 60 * time.Second},
		},
	}
	s.LeaderElection.LeaderElect = false
	return &s
}

func (s *GulpdSecurityOptions) AddFlags(fs *pflag.FlagSet) {
	fs.StringVar(&s.SlackApiKey, "slack-api-key", s.SlackApiKey, "slack api key to authentication with slack message server")
	fs.StringVar(&s.SlackChannel, "slack-channel", s.SlackChannel, "slack channel ids to send notificaion")
}

// AddFlags adds flags for a specific GMServer to the specified FlagSet
func (s *GMServer) AddFlags(fs *pflag.FlagSet, allControllers []string, disabledByDefaultControllers []string) {

	//Required. START
	fs.StringVar(&s.AranServer, "api-server", s.AranServer, "The address of the RioOS API server (overrides any value in rioconfig)")
	fs.StringVar(&s.WatchServer, "watch-server", s.WatchServer, "The address of the RioOS Watch server (overrides any value in rioconfig)")
	fs.StringVar(&s.RioConfig, "rioconfig", s.RioConfig, "Path to rio controller file with authorization and master location information.")
	fs.Int32Var(&s.Port, "port", s.Port, "The port that the controller-manager's http service runs on")
	fs.Var(componentconfig.IPVar{Val: &s.Address}, "address", "The IP address to serve on (set to 0.0.0.0 for all interfaces)")

	// fs.BoolVar(&s.UseServiceAccountCredentials, "use-service-account-credentials", s.UseServiceAccountCredentials, "If true, use individual service account credentials for each controller.")
	// fs.Int32Var(&s.ConcurrentSATokenSyncs, "concurrent-serviceaccount-token-syncs", s.ConcurrentSATokenSyncs, "The number of service account token objects that are allowed to sync concurrently. Larger number = more responsive token generation, but more CPU (and network) load")
	// fs.StringVar(&s.ServiceAccountKeyFile, "service-account-private-key-file", s.ServiceAccountKeyFile, "Filename containing a PEM-encoded private RSA or ECDSA key used to sign service account tokens.")

	//REQUIRED: END

	//REQUIRED: START
	fs.BoolVar(&s.EnableProfiling, "profiling", true, "Enable profiling via web interface host:port/debug/pprof/")
	fs.BoolVar(&s.EnableContentionProfiling, "contention-profiling", false, "Enable lock contention profiling, if profiling is enabled")

	//REQUIRED: ClusterSigningCertFile, Do we need it ?
	fs.StringVar(&s.ClusterSigningCertFile, "cluster-signing-cert-file", s.ClusterSigningCertFile, "Filename containing a PEM-encoded X509 CA certificate used to issue cluster-scoped certificates")
	fs.StringVar(&s.ClusterSigningKeyFile, "cluster-signing-key-file", s.ClusterSigningKeyFile, "Filename containing a PEM-encoded RSA or ECDSA private key used to sign cluster-scoped certificates")
	fs.DurationVar(&s.ClusterSigningDuration.Duration, "experimental-cluster-signing-duration", s.ClusterSigningDuration.Duration, "The length of duration signed certificates will be given.")

	fs.StringVar(&s.ClusterName, "cluster-name", s.ClusterName, "The instance prefix for the cluster")
	fs.StringVar(&s.RootCAFile, "root-ca-file", s.RootCAFile, "If set, this root certificate authority will be included in service account's token secret. This must be a valid PEM-encoded CA bundle.")
	fs.StringVar(&s.ContentType, "rioos-api-content-type", s.ContentType, "Content type of requests sent to apiserver. Default: application/json")
	fs.Float32Var(&s.RioosAPIQPS, "rioos-api-qps", s.RioosAPIQPS, "QPS to use while talking with rioos apiserver")
	fs.Int32Var(&s.RioosAPIBurst, "rioos-api-burst", s.RioosAPIBurst, "Burst to use while talking with rioos apiserver")

	fs.DurationVar(&s.ControllerStartInterval.Duration, "controller-start-interval", s.ControllerStartInterval.Duration, "Interval between starting controller managers.")
	fs.StringVar(&s.RootDirectory, "root-dir", s.RootDirectory, "Directory path for managing nodelet files (volume mounts,etc).")

	// TODO: MVIJ have to discuss
	leaderelection.BindFlags(&s.LeaderElection, fs)
	utilfeature.DefaultFeatureGate.AddFlag(fs)
}

// Validate is used to validate the options and config before launching the controller manager
func (s *GMServer) Validate(allControllers []string, disabledByDefaultControllers []string) error {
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

/* Copyright (c) 2018 Rio Advancement Inc. */

package options

import (
	"github.com/spf13/pflag"
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/flag"
)

// A configuration field should go in StorletFlags instead of StorletConfiguration if any of these are true:
// - its value will never, or cannot safely be changed during the lifetime of a node
// - its value cannot be safely shared between nodes at the same time (e.g. a hostname)
//   StorletConfiguration is intended to be shared between nodes
// In general, please try to avoid adding flags or configuration fields,
// we already have a confusingly large amount of them.
type StorletFlags struct {
	RioConfig          flag.StringFlag
	BootstrapRioconfig string

	// If true, an invalid RioConfig will result in the Storlet exiting with an error.
	RequireRioConfig bool
	APIServer        string
	WatchServer      string
	// HostnameOverride is the hostname used to identify the storlet instead
	// of the actual hostname.
	HostnameOverride string
	// NodeIP is IP address of the node.
	// If set, storlet will use this IP address for the node.
	NodeIP string
}

// StorletServer encapsulates all of the parameters necessary for starting up
// a storlet. These can either be set via command line or directly.
type StorletServer struct {
	StorletFlags
	componentconfig.StorletConfiguration
}

func NewStorletServer() *StorletServer {
	config := componentconfig.StorletConfiguration{}
	componentconfig.SetDefaults_StorletConfiguration(&config)
	server := &StorletServer{
		StorletConfiguration: config,
	}
	server.RioConfig = flag.NewStringFlag("/var/lib/rioos/config/storlet.rioconfig")
	server.RequireRioConfig = false
	return server
}

type storletConfiguration componentconfig.StorletConfiguration

// AddFlags adds flags for a specific StorletServer to the specified FlagSet
func (s *StorletServer) AddFlags(fs *pflag.FlagSet) {
	var sc *storletConfiguration = (*storletConfiguration)(&s.StorletConfiguration)
	s.StorletFlags.AddFlags(fs)
	sc.addflags(fs)
}

// AddFlags adds flags for a specific StorletFlags to the specified FlagSet
func (f *StorletFlags) AddFlags(fs *pflag.FlagSet) {
	fs.Var(&f.RioConfig, "rioconfig", "Path to a rioconfig file, specifying how to connect to the API server. --api-servers will be used for the location unless --require-rioconfig is set.")
	fs.BoolVar(&f.RequireRioConfig, "require-rioconfig", f.RequireRioConfig, "If true the Storlet will exit if there are configuration errors, and will ignore the value of --api-servers in favor of the server defined in the rioconfig file.")
	fs.StringVar(&f.APIServer, "api-server", f.APIServer, "RioOS API server for publishing events, and reading assemblys and services. (ip:port).")
	fs.StringVar(&f.WatchServer, "watch-server", f.WatchServer, "The address of the RioOS Watch server (overrides any value in rioconfig)")
}

// addFlags adds flags for a specific componentconfig.StorletConfiguration to the specified FlagSet
func (f *storletConfiguration) addflags(fs *pflag.FlagSet) {
	fs.DurationVar(&f.StorletStatusUpdateFrequency.Duration, "storlet-status-update-frequency", f.StorletStatusUpdateFrequency.Duration, "Specifies how often nodelet posts node status to master. Note: be cautious when changing the constant, it must work with nodeMonitorGracePeriod in nodecontroller.")
	fs.StringVar(&f.ContentType, "rio-api-content-type", f.ContentType, "Content type of requests sent to apiserver.")
	fs.BoolVar(&f.RegisterStorage, "register-storage", f.RegisterStorage, "Register the storage connector with the apiserver (defaults to true if --storage-node is true)")
	fs.BoolVar(&f.EnableContainer, "enable-container", f.EnableContainer, "Enable container mode. In this mode, nodelet will start container process also.")
	fs.StringVar(&f.ContainerRuntime, "container-runtime", f.ContainerRuntime, "The container runtime to use. Possible values: 'docker', 'rkt'.")
	fs.StringVar(&f.DockerEndpoint, "docker-endpoint", f.DockerEndpoint, "Use this for the docker endpoint to communicate with")
	fs.StringVar(&f.TemporaryImageStore, "temp-imagestore", f.TemporaryImageStore, "The downloading images/tar files will be store here until push to storage or registry")
	fs.Var(&f.SystemReserved, "system-reserved", "A set of ResourceName=ResourceQuantity (e.g. cpu=200m,memory=500Mi) pairs that describe resources reserved for non-RioOS components. Currently only cpu and memory are supported. See https://digital.rioos.sh/docs/user-guide/compute-resources for more detail. [default=none]")
	fs.Var(&f.RioReserved, "rio-reserved", "A set of ResourceName=ResourceQuantity (e.g. cpu=200m,memory=500Mi, storage=1Gi) pairs that describe resources reserved for RioOS system components. Currently cpu, memory and local storage for root file system are supported. See https://digital.rioos.sh/docs/user-guide/compute-resources for more detail. [default=none]")
	fs.Int32Var(&f.HealthzPort, "healthz-port", f.HealthzPort, "The port of the localhost healthz endpoint")
	fs.StringVar(&f.TLSCertFile, "tls-cert-file", f.TLSCertFile, ""+
		"File containing x509 Certificate used for serving HTTPS (with intermediate certs, if any, concatenated after server cert). "+
		"If --tls-cert-file and --tls-private-key-file are not provided, a self-signed certificate and key "+
		"are generated for the public address and saved to the directory passed to --cert-dir.")
	fs.StringVar(&f.TLSPrivateKeyFile, "tls-private-key-file", f.TLSPrivateKeyFile, "File containing x509 private key matching --tls-cert-file.")
	fs.StringVar(&f.CertDirectory, "cert-dir", f.CertDirectory, "The directory where the TLS certs are located. "+
		"If --tls-cert-file and --tls-private-key-file are provided, this flag will be ignored.")
	fs.DurationVar(&f.SyncFrequency.Duration, "sync-frequency", f.SyncFrequency.Duration, "Max period between synchronizing running containers and config")
	fs.Var(componentconfig.IPVar{Val: &f.HealthzBindAddress}, "healthz-bind-address", "The IP address for the healthz server to serve on. (set to 0.0.0.0 for all interfaces)")
	fs.Var(componentconfig.IPVar{Val: &f.Address}, "address", "The IP address for the Storlet to serve on (set to 0.0.0.0 for all interfaces)")
	fs.Int32Var(&f.Port, "port", f.Port, "The port for the Storlet to serve on.")
	fs.StringVar(&f.RootDirectory, "root-dir", f.RootDirectory, "Directory path for managing storlet files (volume mounts,etc).")
	fs.StringVar(&f.ServiceAccountKeyFile, "service-account-private-key-file", f.ServiceAccountKeyFile, "Filename containing a PEM-encoded private RSA or ECDSA key used to sign service account tokens.")
	fs.BoolVar(&f.UseServiceAccountCredentials, "use-service-account-credentials", f.UseServiceAccountCredentials, "If true, use individual service account credentials for each controller.")
	fs.BoolVar(&f.CephOsd, "ceph-osd", f.CephOsd, "If true, OSD connect with ceph cluster.")
	fs.StringVar(&f.RootCAFile, "root-ca-file", f.RootCAFile, "If set, this root certificate authority will be included in service account's token secret. This must be a valid PEM-encoded CA bundle.")
}

/* Copyright (c) 2018 Rio Advancement Inc.  */

// Package app makes it easy to create a nodelet server for various contexts.
package app

import (
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"fmt"
	"math/rand"
	"net"
	"net/http"
	_ "net/http/pprof"
	"net/url"
	"os"
	"path"
	"strconv"
	"time"

	"github.com/golang/glog"
	// "github.com/spf13/cobra"
	// "github.com/spf13/pflag"

	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	"gitlab.com/rioos/beedi/pkg/api"
	certificates "gitlab.com/rioos/beedi/pkg/apis/certificates/v1beta1"
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/capabilities"
	"gitlab.com/rioos/beedi/pkg/client/chaosclient"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	// "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	clientauth "gitlab.com/rioos/beedi/rio.io/client-go/tools/auth"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
	clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	certutil "gitlab.com/rioos/beedi/rio.io/client-go/util/cert"
	//	"gitlab.com/rioos/beedi/pkg/credentialprovider"
	"gitlab.com/rioos/beedi/pkg/cadvisor"
	"gitlab.com/rioos/beedi/pkg/features"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	"gitlab.com/rioos/beedi/pkg/nodelet/certificate"
	// "gitlab.com/rioos/beedi/pkg/nodelet/config"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/cm"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/libdocker"
	dockerremote "gitlab.com/rioos/beedi/pkg/nodelet/container/dockershim/remote"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/eviction"
	evictionapi "gitlab.com/rioos/beedi/pkg/nodelet/container/eviction/api"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/streaming"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/util/configz"
	// "gitlab.com/rioos/beedi/pkg/util/flock"
	rioio "gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	nodeutil "gitlab.com/rioos/beedi/pkg/util/node"
	"gitlab.com/rioos/beedi/pkg/util/oom"
	"gitlab.com/rioos/beedi/pkg/util/rlimit"
	// "gitlab.com/rioos/beedi/pkg/version"
	clientbuilder "gitlab.com/rioos/beedi/rio.io/client"
)

const (
	// Nodelet component name
	componentNodelet = "nodelet"
)

// UnsecuredNodeletDeps returns a NodeletDeps suitable for being run, or an error if the server setup
// is not valid.  It will not start any background processes, and does not include authentication/authorization
func UnsecuredNodeletDeps(s *options.NodeletServer) (*nodelet.NodeletDeps, error) {
	// Initialize the TLS Options

	tlsOptions, err := InitializeTLS(s)
	if err != nil {
		return nil, err
	}

	mounter := mount.New(s.ExperimentalMounterPath)
	var writer rioio.Writer = &rioio.StdWriter{}
	if s.Containerized {
		glog.V(2).Info("Running nodelet in containerized mode (experimental)")
		mounter = mount.NewNsenterMounter()
		writer = &rioio.NsenterWriter{}
	}

	var dockerClient libdocker.Interface
	if s.ContainerRuntime == riotypes.DockerContainerRuntime {
		dockerClient = libdocker.ConnectToDockerOrDie(s.DockerEndpoint, s.RuntimeRequestTimeout.Duration,
			s.ImagePullProgressDeadline.Duration)
	} else {
		dockerClient = nil
	}
	glog.V(4).Infof("Nodelet docker client  %#v ", dockerClient)

	return &nodelet.NodeletDeps{
		Auth:              nil, // default does not enforce auth[nz]
		CAdvisorInterface: nil, // cadvisor.New launches background processes (bg http.ListenAndServe, and some bg cleaners), not set here
		Cloud:             nil, // cloud provider might start background processes
		ContainerManager:  nil,
		DockerClient:      dockerClient,
		AranClient:        nil,
		Mounter:           mounter,
		//		NetworkPlugins:     ProbeNetworkPlugins(s.NetworkPluginDir, s.CNIConfDir, s.CNIBinDir),
		OOMAdjuster:   oom.NewOOMAdjuster(),
		OSInterface:   rioruntime.RealOS{},
		Writer:        writer,
		VolumePlugins: ProbeVolumePlugins(),
		BridgePlugins: ProbeBridgePlugins(),
		TLSOptions:    tlsOptions,
	}, nil
}

func getAranClient(s *options.NodeletServer) (*clientset.Clientset, clientbuilder.ControllerClientBuilder, string, error) {
	clientConfig, err := CreateAPIServerClientConfig(s)
	if err == nil {
		rioosClient, err := clientset.NewForConfig(clientConfig)
		if err != nil {
			return nil, nil, "", err
		}
		secretName := clientConfig.SecretName
		rootClientBuilder := clientbuilder.SimpleControllerClientBuilder{
			ClientConfig: clientConfig,
		}

		var clientBuilder clientbuilder.ControllerClientBuilder
		if len(s.ServiceAccountKeyFile) > 0 && s.UseServiceAccountCredentials {
			clientBuilder = clientbuilder.SAControllerClientBuilder{
				ClientConfig:         restclient.AnonymousClientConfig(clientConfig),
				CoreClient:           rioosClient.Core(),
				AuthenticationClient: rioosClient.Authentication(),
				Namespace:            "rioos_system",
			}
		} else {
			clientBuilder = rootClientBuilder
		}
		return rioosClient, clientBuilder, secretName, nil
	}
	return nil, nil, "", err
}

// Tries to download the nodelet-<node-name> configmap from "rio-system" namespace via the API server and returns a JSON string or error
func getRemoteNodeletConfig(s *options.NodeletServer, nodeDeps *nodelet.NodeletDeps) (string, error) {
	// TODO(mtaufen): should probably cache clientset and pass into this function rather than regenerate on every request
	aranClient, _, _, err := getAranClient(s)
	if err != nil {
		return "", err
	}

	configmap, err := func() (*v1.ConfigMap, error) {
		//var nodename types.NodeName
		hostname := nodeutil.GetHostname(s.HostnameOverride)

		// No cloud provider yet, so can't get the nodename via Cloud.Instances().CurrentNodeName(hostname), try just using the hostname
		configmap, err := aranClient.CoreV1Client.ConfigMaps("rio-system").Get(fmt.Sprintf("nodelet-%s", hostname), metav1.GetOptions{})
		if err != nil {
			return nil, fmt.Errorf("cloud provider was nil, and attempt to use hostname to find config resulted in: %v", err)
		}
		return configmap, nil
	}()
	if err != nil {
		return "", err
	}

	// When we create the NodeletConfiguration configmap, we put a json string
	// representation of the config in a `nodelet.config` key.
	jsonstr, ok := configmap.Data["nodelet.config"]
	if !ok {
		return "", fmt.Errorf("NodeletConfiguration configmap did not contain a value with key `nodelet.config`")
	}

	return jsonstr, nil
}

func startNodeletConfigSyncLoop(s *options.NodeletServer, currentKC string) {
	glog.Infof("Starting Nodelet configuration sync loop")
	go func() {
		wait.PollInfinite(30*time.Second, func() (bool, error) {
			glog.Infof("Checking API server for new Nodelet configuration.")
			remoteKC, err := getRemoteNodeletConfig(s, nil)
			if err == nil {
				// Detect new config by comparing with the last JSON string we extracted.
				if remoteKC != currentKC {
					glog.Info("Found new Nodelet configuration via API server, restarting!")
					os.Exit(0)
				}
			} else {
				glog.Infof("Did not find a configuration for this Nodelet via API server: %v", err)
			}
			return false, nil // Always return (false, nil) so we poll forever.
		})
	}()
}

// Try to check for config on the API server, return that config if we get it, and start
// a background thread that checks for updates to configs.
func initNodeletConfigSync(s *options.NodeletServer) (*componentconfig.NodeletConfiguration, error) {
	jsonstr, err := getRemoteNodeletConfig(s, nil)
	if err == nil {
		// We will compare future API server config against the config we just got (jsonstr):
		startNodeletConfigSyncLoop(s, jsonstr)

		// Convert json from API server to external type struct, and convert that to internal type struct
		nc := componentconfig.NodeletConfiguration{}
		err := runtime.DecodeInto(api.Codecs.UniversalDecoder(), []byte(jsonstr), &nc)
		if err != nil {
			return nil, err
		}

		componentconfig.SetDefaults_NodeletConfiguration(&nc)

		// err = api.Scheme.Convert(&extKC, &nc, nil)
		// if err != nil {
		// 	return nil, err
		// }
		return &nc, nil
	} else {
		// Couldn't get a configuration from the API server yet.
		// Restart as soon as anything comes back from the API server.
		startNodeletConfigSyncLoop(s, "")
		return nil, err
	}
}

func checkPermissions() error {
	if uid := os.Getuid(); uid != 0 {
		return fmt.Errorf("Nodelet needs to run as uid `0`. It is being run as %d", uid)
	}
	// TODO: Check if nodelet is running in the `initial` user namespace.
	// http://man7.org/linux/man-pages/man7/user_namespaces.7.html
	return nil
}

func setConfigz(cz *configz.Config, nc *componentconfig.NodeletConfiguration) {
	cz.Set(nc)
}

func initConfigz(nc *componentconfig.NodeletConfiguration) (*configz.Config, error) {
	cz, err := configz.New("componentconfig")
	if err == nil {
		setConfigz(cz, nc)
	} else {
		glog.Errorf("unable to register configz: %s", err)
	}
	return cz, err
}

// validateConfig validates configuration of Nodelet and returns an error if the input configuration is invalid.
func validateConfig(s *options.NodeletServer) error {
	if !s.CgroupsPerQOS && len(s.EnforceNodeAllocatable) > 0 {
		return fmt.Errorf("Node Allocatable enforcement is not supported unless Cgroups Per QOS feature is turned on")
	}
	if s.SystemCgroups != "" && s.CgroupRoot == "" {
		return fmt.Errorf("invalid configuration: system container was specified and cgroup root was not specified")
	}
	for _, val := range s.EnforceNodeAllocatable {
		switch val {
		case cm.NodeAllocatableEnforcementKey:
		case cm.SystemReservedEnforcementKey:
		case cm.RioReservedEnforcementKey:
			continue
		default:
			return fmt.Errorf("invalid option %q specified for EnforceNodeAllocatable setting. Valid options are %q, %q or %q", val, cm.NodeAllocatableEnforcementKey, cm.SystemReservedEnforcementKey, cm.RioReservedEnforcementKey)
		}
	}
	return nil
}

// makeEventRecorder sets up nodeDeps.Recorder if its nil. Its a no-op otherwise.
func makeEventRecorder(s *componentconfig.NodeletConfiguration, nodeDeps *nodelet.NodeletDeps, nodeName types.NodeName) {
	if nodeDeps.Recorder != nil {
		return
	}
	eventBroadcaster := record.NewBroadcaster()
	nodeDeps.Recorder = eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: componentNodelet, Host: string(nodeName)})
	eventBroadcaster.StartLogging(glog.V(3).Infof)
	if nodeDeps.EventClient != nil {
		glog.V(4).Infof("Sending events to api server.")
		eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: nodeDeps.EventClient.Events("")})
	} else {
		glog.Warning("No api server defined - no events will be sent to API server.")
	}
}

func buildNodeDeps(s *options.NodeletServer, aranClient clientset.Interface) (*nodelet.NodeletDeps, error) {
	var eventClient v1core.EventsGetter
	standaloneMode := (len(s.APIServer) == 0 && !s.RequireRioConfig)

	nodeName := getNodeName(nodeutil.GetHostname(s.HostnameOverride))

	nodeDeps, err := UnsecuredNodeletDeps(s)
	if err != nil {
		return nil, err
	}

	if s.BootstrapRioconfig != "" {
		if err := bootstrapClientCert(s.RioConfig.Value(), s.BootstrapRioconfig, s.CertDirectory, nodeName); err != nil {
			return nil, err
		}
	}
	clientConfig, err := CreateAPIServerClientConfig(s)

	var clientCertificateManager certificate.Manager
	if err == nil {
		if utilfeature.DefaultFeatureGate.Enabled(features.RotateNodeletClientCertificate) {
			clientCertificateManager, err = initializeClientCertificateManager(s.CertDirectory, nodeName, clientConfig.CertData, clientConfig.KeyData, clientConfig.CertFile, clientConfig.KeyFile)
			if err != nil {
				return nil, err
			}
			if err := updateTransport(clientConfig, clientCertificateManager); err != nil {
				return nil, err
			}
		}
		if err != nil {
			glog.Warningf("New aranClient from clientConfig error: %v", err)
		} else if aranClient.Certificates() != nil && clientCertificateManager != nil {
			glog.V(2).Info("Starting client certificate rotation.")
			clientCertificateManager.SetCertificateSigningRequestClient(aranClient.Certificates().CertificateSigningRequests())
			clientCertificateManager.Start()
		}
		// make a separate client for events
		eventClientConfig := *clientConfig
		eventClientConfig.QPS = float32(s.EventRecordQPS)
		eventClientConfig.Burst = int(s.EventBurst)
		eventClient, err = clientset.NewForConfig(&eventClientConfig)
		if err != nil {
			glog.Warningf("Failed to create API Server client: %v", err)
		}
	} else {
		if s.RequireRioConfig {
			return nil, fmt.Errorf("invalid rioconfig: %v", err)
		} else if s.RioConfig.Provided() && !standaloneMode {
			glog.Warningf("Invalid rioconfig: %v", err)
		}
		if standaloneMode {
			glog.Warningf("No API client: %v", err)
		}
	}

	nodeDeps.AranClient = aranClient
	nodeDeps.EventClient = eventClient

	return nodeDeps, nil
}

func newNodelet(s *options.NodeletServer, nodeDeps *nodelet.NodeletDeps) (nodelet.NodeletBootstrap, error) {
	// TODO: this should be replaced by a --standalone flag
	standaloneMode := (len(s.APIServer) == 0 && !s.RequireRioConfig)

	// Set feature gates based on the value in NodeletConfiguration
	err := utilfeature.DefaultFeatureGate.Set(s.NodeletConfiguration.FeatureGates)
	if err != nil {
		return nil, err
	}

	// Register current configuration with /configz endpoint
	cfgz, cfgzErr := initConfigz(&s.NodeletConfiguration)

	if utilfeature.DefaultFeatureGate.Enabled(features.DynamicNodeletConfig) {
		// Look for config on the API server. If it exists, replace s.NodeletConfiguration
		// with it and continue. initNodeletConfigSync also starts the background thread that checks for new config.

		// Don't do dynamic Nodelet configuration in runonce mode
		if s.RunOnce == false {
			remoteKC, err := initNodeletConfigSync(s)
			if err == nil {
				// Update s (NodeletServer) with new config from API server
				s.NodeletConfiguration = *remoteKC
				// Ensure that /configz is up to date with the new config
				if cfgzErr != nil {
					glog.Errorf("was unable to register configz before due to %s, will not be able to set now", cfgzErr)
				} else {
					setConfigz(cfgz, &s.NodeletConfiguration)
				}
				// Update feature gates from the new config
				err = utilfeature.DefaultFeatureGate.Set(s.NodeletConfiguration.FeatureGates)
				if err != nil {
					return nil, err
				}
			} else {
				glog.Errorf("failed to init dynamic Nodelet configuration sync: %v", err)
			}
		}
	}
	// Validate configuration.
	if err := validateConfig(s); err != nil {
		return nil, err
	}

	nodeName := getNodeName(nodeutil.GetHostname(s.HostnameOverride))

	if nodeDeps.CAdvisorInterface == nil {
		nodeDeps.CAdvisorInterface, err = cadvisor.New(s.Address, uint(s.CAdvisorPort), s.ContainerRuntime, s.RootDirectory)
		if err != nil {
			return nil, err
		}
	}

	// TODO: Kishore authentication fix
	if nodeDeps.Auth == nil {
		// ** RioOS ** for testing
		auth, err := BuildAuth(nodeName, nodeDeps.AranClient, s.NodeletConfiguration)
		if err != nil {
			return nil, err
		}
		nodeDeps.Auth = auth
	}

	if err := buildCM(s, nodeDeps); err != nil {
		return nil, err
	}

	// Setup event recorder if required.
	makeEventRecorder(&s.NodeletConfiguration, nodeDeps, nodeName)

	if err := checkPermissions(); err != nil {
		glog.Error(err)
	}
	utilruntime.ReallyCrash = s.ReallyCrashForTesting

	rand.Seed(time.Now().UTC().UnixNano())

	// TODO(vmarmol): Do this through container config.
	oomAdjuster := nodeDeps.OOMAdjuster
	if err := oomAdjuster.ApplyOOMScoreAdj(0, int(s.OOMScoreAdj)); err != nil {
		glog.Warning(err)
	}

	return NewNodelet(&s.NodeletFlags, &s.NodeletConfiguration, nodeDeps, s.RunOnce, standaloneMode)
}

func buildCM(s *options.NodeletServer, nodeDeps *nodelet.NodeletDeps) error {
	if s.CgroupsPerQOS && s.CgroupRoot == "" {
		glog.Infof("--cgroups-per-qos enabled, but --cgroup-root was not specified.  defaulting to /")
		s.CgroupRoot = "/"
	}
	rioReserved, err := parseResourceList(s.RioReserved)
	if err != nil {
		return err
	}
	systemReserved, err := parseResourceList(s.SystemReserved)
	if err != nil {
		return err
	}
	var hardEvictionThresholds []evictionapi.Threshold
	// If the user requested to ignore eviction thresholds, then do not set valid values for hardEvictionThresholds here.
	if !s.ExperimentalNodeAllocatableIgnoreEvictionThreshold {
		hardEvictionThresholds, err = eviction.ParseThresholdConfig([]string{}, s.EvictionHard, "", "", "")
		if err != nil {
			return err
		}
	}
	experimentalQOSReserved, err := cm.ParseQOSReserved(s.ExperimentalQOSReserved)
	if err != nil {
		return err
	}

	nodeDeps.ContainerManager, err = cm.NewContainerManager(
		nodeDeps.Mounter,
		nodeDeps.CAdvisorInterface,
		cm.NodeConfig{
			RuntimeCgroupsName:    s.RuntimeCgroups,
			SystemCgroupsName:     s.SystemCgroups,
			NodeletCgroupsName:    s.NodeletCgroups,
			ContainerRuntime:      s.ContainerRuntime,
			CgroupsPerQOS:         s.CgroupsPerQOS,
			CgroupRoot:            s.CgroupRoot,
			CgroupDriver:          s.CgroupDriver,
			ProtectKernelDefaults: s.ProtectKernelDefaults,
			NodeAllocatableConfig: cm.NodeAllocatableConfig{
				RioReservedCgroupName:    s.RioReservedCgroup,
				SystemReservedCgroupName: s.SystemReservedCgroup,
				EnforceNodeAllocatable:   sets.NewString(s.EnforceNodeAllocatable...),
				RioReserved:              rioReserved,
				SystemReserved:           systemReserved,
				HardEvictionThresholds:   hardEvictionThresholds,
			},
			ExperimentalQOSReserved: *experimentalQOSReserved,
		},
		s.ExperimentalFailSwapOn,
		nodeDeps.Recorder)
	return err

}

func updateTransport(clientConfig *restclient.Config, clientCertificateManager certificate.Manager) error {
	if clientConfig.Transport != nil {
		return fmt.Errorf("there is already a transport configured")
	}
	tlsConfig, err := restclient.TLSConfigFor(clientConfig)
	if err != nil {
		return fmt.Errorf("unable to configure TLS for the rest client: %v", err)
	}
	if tlsConfig == nil {
		tlsConfig = &tls.Config{}
	}
	tlsConfig.Certificates = nil
	tlsConfig.GetClientCertificate = func(requestInfo *tls.CertificateRequestInfo) (*tls.Certificate, error) {
		cert := clientCertificateManager.Current()
		if cert == nil {
			return &tls.Certificate{Certificate: nil}, nil
		}
		return cert, nil
	}
	clientConfig.Transport = utilnet.SetTransportDefaults(&http.Transport{
		Proxy:               http.ProxyFromEnvironment,
		TLSHandshakeTimeout: 10 * time.Second,
		TLSClientConfig:     tlsConfig,
		MaxIdleConnsPerHost: 25,
		Dial: (&net.Dialer{
			Timeout:   30 * time.Second,
			KeepAlive: 30 * time.Second,
		}).Dial,
	})
	clientConfig.CertData = nil
	clientConfig.KeyData = nil
	clientConfig.CertFile = ""
	clientConfig.KeyFile = ""
	clientConfig.CAData = nil
	clientConfig.CAFile = ""
	return nil
}

// initializeClientCertificateManager sets up a certificate manager without a
// client that can be used to sign new certificates (or rotate). It answers with
// whatever certificate it is initialized with. If a CSR client is set later, it
// may begin rotating/renewing the client cert
func initializeClientCertificateManager(certDirectory string, nodeName types.NodeName, certData []byte, keyData []byte, certFile string, keyFile string) (certificate.Manager, error) {
	certificateStore, err := certificate.NewFileStore(
		"nodelet-client",
		certDirectory,
		certDirectory,
		certFile,
		keyFile)
	if err != nil {
		return nil, fmt.Errorf("failed to initialize certificate store: %v", err)
	}
	clientCertificateManager, err := certificate.NewManager(&certificate.Config{
		Template: &x509.CertificateRequest{
			Subject: pkix.Name{
				Organization: []string{"system:nodes"},
				CommonName:   fmt.Sprintf("system:node:%s", nodeName),
			},
		},
		Usages: []certificates.KeyUsage{
			// https://tools.ietf.org/html/rfc5280#section-4.2.1.3
			//
			// DigitalSignature allows the certificate to be used to verify
			// digital signatures including signatures used during TLS
			// negotiation.
			certificates.UsageDigitalSignature,
			// KeyEncipherment allows the cert/key pair to be used to encrypt
			// keys, including the symetric keys negotiated during TLS setup
			// and used for data transfer..
			certificates.UsageKeyEncipherment,
			// ClientAuth allows the cert to be used by a TLS client to
			// authenticate itself to the TLS server.
			certificates.UsageClientAuth,
		},
		CertificateStore:        certificateStore,
		BootstrapCertificatePEM: certData,
		BootstrapKeyPEM:         keyData,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize certificate manager: %v", err)
	}
	return clientCertificateManager, nil
}

// getNodeName returns the node name according to the cloud provider
// if cloud provider is specified. Otherwise, returns the hostname of the node.
func getNodeName(hostname string) types.NodeName {
	return types.NodeName(hostname)
}

// func InitializeTLSFromConfig(s *options.NodeletServer) (*server.TLSOptions, error) {
// 	clientConfig, err := CreateAPIServerClientConfig(s)
// 	if err != nil {
// 		return nil, err
// 	}
// 	if len(clientConfig.CertData) <= 0 || len(clientConfig.KeyData) <= 0 || len(clientConfig.CAData) <= 0 {
// 		return nil, fmt.Errorf("Unable to initialize TLS with empty cert/key/CA data")
// 	}
// 	tlsOptions := &server.TLSOptions{
// 		Config: &tls.Config{
// 			// Can't use SSLv3 because of POODLE and BEAST
// 			// Can't use TLSv1.0 because of POODLE and BEAST using CBC cipher
// 			// Can't use TLSv1.1 because of RC4 cipher usage
// 			MinVersion: tls.VersionTLS12,
// 		},
// 		CertData: clientConfig.CertData,
// 		KeyData:  clientConfig.KeyData,
// 	}
//
// 	clientCAs, err := certutil.NewPoolData(clientConfig.CAData)
// 	if err != nil {
// 		return nil, fmt.Errorf("Unable to load client CA data err: %v", err)
// 	}
// 	// Specify allowed CAs for client certificates
// 	tlsOptions.Config.ClientCAs = clientCAs
// 	// Populate PeerCertificates in requests, but don't reject connections without verified certificates
// 	tlsOptions.Config.ClientAuth = tls.RequestClientCert
//
// 	return tlsOptions, nil
// }

// InitializeTLS checks for a configured TLSCertFile and TLSPrivateKeyFile: if unspecified a new self-signed
// certificate and key file are generated. Returns a configured server.TLSOptions object.
func InitializeTLS(s *options.NodeletServer) (*server.TLSOptions, error) {
	nc := &s.NodeletConfiguration
	clientConfig, err := CreateAPIServerClientConfig(s)
	if err != nil {
		return nil, err
	}
	nc.Authentication.X509.ClientCAFile = path.Join(nc.CertDirectory, "server-ca.cert.pem")
	if !utilfeature.DefaultFeatureGate.Enabled(features.RotateNodeletServerCertificate) && nc.TLSCertFile == "" && nc.TLSPrivateKeyFile == "" {
		nc.TLSCertFile = path.Join(nc.CertDirectory, "nodelet.crt")
		nc.TLSPrivateKeyFile = path.Join(nc.CertDirectory, "nodelet.key")

		if len(clientConfig.CertData) <= 0 && len(clientConfig.KeyData) <= 0 || len(clientConfig.CAData) <= 0 {
			return nil, fmt.Errorf("Unable to initialize TLS with empty cert/key/CA data")
		}

		canReadCertAndKey, err := certutil.CanReadCertAndKey(nc.TLSCertFile, nc.TLSPrivateKeyFile)
		if err != nil {
			return nil, err
		}
		if !canReadCertAndKey {
			// Nodelet use rioconfig cert/keys
			// cert, key, err := certutil.GenerateSelfSignedCertKey(nodeutil.GetHostname(kf.HostnameOverride), nil, nil)
			// if err != nil {
			// 	return nil, fmt.Errorf("unable to generate self signed cert: %v", err)
			// }

			if len(clientConfig.CertData) > 0 && len(clientConfig.KeyData) > 0 {
				if err := certutil.WriteCert(nc.TLSCertFile, clientConfig.CertData); err != nil {
					return nil, err
				}

				if err := certutil.WriteKey(nc.TLSPrivateKeyFile, clientConfig.KeyData); err != nil {
					return nil, err
				}

				glog.V(4).Infof("Using api-server signed cert (%s, %s)", nc.TLSCertFile, nc.TLSPrivateKeyFile)
			}
		}

	}
	tlsOptions := &server.TLSOptions{
		Config: &tls.Config{
			// Can't use SSLv3 because of POODLE and BEAST
			// Can't use TLSv1.0 because of POODLE and BEAST using CBC cipher
			// Can't use TLSv1.1 because of RC4 cipher usage
			MinVersion: tls.VersionTLS12,
		},
		CertFile: nc.TLSCertFile,
		KeyFile:  nc.TLSPrivateKeyFile,
	}

	if len(clientConfig.CAData) > 0 {
		clientCAs, err := certutil.NewPoolData(clientConfig.CAData)
		if err != nil {
			return nil, fmt.Errorf("Unable to load client CA data err: %v", err)
		}
		// Specify allowed CAs for client certificates
		tlsOptions.Config.ClientCAs = clientCAs
		// Populate PeerCertificates in requests, but don't reject connections without verified certificates
		tlsOptions.Config.ClientAuth = tls.RequestClientCert
	}

	return tlsOptions, nil
}

func rioconfigClientConfig(s *options.NodeletServer) (*restclient.Config, error) {
	if s.RequireRioConfig {
		// Ignores the values of s.APIServerList
		return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
			&clientcmd.ClientConfigLoadingRules{ExplicitPath: s.RioConfig.Value()},
			&clientcmd.ConfigOverrides{},
		).ClientConfig()
	}
	return clientcmd.NewNonInteractiveDeferredLoadingClientConfig(
		&clientcmd.ClientConfigLoadingRules{ExplicitPath: s.RioConfig.Value()},
		&clientcmd.ConfigOverrides{ClusterInfo: clientcmdapi.Cluster{Server: s.APIServer, WatchServer: s.WatchServer}},
	).ClientConfig()
}

// createClientConfig creates a client configuration from the command line
// arguments. If --rioconfig is explicitly set, it will be used. If it is
// not set, we attempt to load the default rioconfig file, and if we cannot,
// we fall back to the default client with no auth - this fallback does not, in
// and of itself, constitute an error.
func createClientConfig(s *options.NodeletServer) (*restclient.Config, error) {
	if s.RequireRioConfig {
		return rioconfigClientConfig(s)
	}

	// TODO: handle a new --standalone flag that bypasses rioconfig loading and returns no error.
	// DEPRECATED: all subsequent code is deprecated
	if len(s.APIServer) == 0 {
		return nil, fmt.Errorf("no api server specified")
	}

	if s.RioConfig.Provided() {
		return rioconfigClientConfig(s)
	}
	// If RioConfig was not provided, try to load the default file, then fall back
	// to a default auth config.
	clientConfig, err := rioconfigClientConfig(s)
	if err != nil {
		glog.Warningf("Could not load rioconfig file %s: %v. Using default client config instead.", s.RioConfig, err)

		authInfo := &clientauth.Info{}
		authConfig, err := authInfo.MergeWithConfig(restclient.Config{})
		if err != nil {
			return nil, err
		}
		authConfig.Host = s.APIServer
		authConfig.WatchHost = s.WatchServer
		clientConfig = &authConfig
	}
	return clientConfig, nil
}

// CreateAPIServerClientConfig generates a client.Config from command line flags,
// including api-server-list, via createClientConfig and then injects chaos into
// the configuration via addChaosToClientConfig. This func is exported to support
// integration with third party nodelet extensions (e.g. rioos-mesos).
func CreateAPIServerClientConfig(s *options.NodeletServer) (*restclient.Config, error) {
	clientConfig, err := createClientConfig(s)
	if err != nil {
		return nil, err
	}

	clientConfig.ContentType = s.ContentType
	// // Override rioconfig qps/burst settings from flags
	// clientConfig.QPS = float32(s.RioosAPIQPS)
	// clientConfig.Burst = int(s.RioosAPIBurst)

	return clientConfig, nil
}

// addChaosToClientConfig injects random errors into client connections if configured.
func addChaosToClientConfig(s *options.NodeletServer, config *restclient.Config) {
	if s.ChaosChance != 0.0 {
		config.WrapTransport = func(rt http.RoundTripper) http.RoundTripper {
			seed := chaosclient.NewSeed(1)
			// TODO: introduce a standard chaos package with more tunables - this is just a proof of concept
			// TODO: introduce random latency and stalls
			return chaosclient.NewChaosRoundTripper(rt, chaosclient.LogChaos, seed.P(s.ChaosChance, chaosclient.ErrSimulatedConnectionResetByPeer))
		}
	}
}

func setupPrivileged(hn, hpid, hipc []string, allow bool) {
	// TODO(mtaufen): I moved the validation of these fields here, from UnsecuredNodeletConfig,
	//                so that I could remove the associated fields from NodeletConfig. I would
	//                prefer this to be done as part of an independent validation step on the
	//                NodeletConfiguration. But as far as I can tell, we don't have an explicit
	//                place for validation of the NodeletConfiguration yet.
	hostNetworkSources, err := riotypes.GetValidatedSources(hn)
	if err != nil {
		glog.V(4).Infof("error validate sources %v", err)
		return
	}

	hostPIDSources, err := riotypes.GetValidatedSources(hpid)
	if err != nil {
		glog.V(4).Infof("error validate sources %v", err)
		return
	}

	hostIPCSources, err := riotypes.GetValidatedSources(hipc)
	if err != nil {
		glog.V(4).Infof("error validate sources %v", err)
		return
	}

	capabilities.Setup(allow, capabilities.PrivilegedSources{
		HostNetworkSources: hostNetworkSources,
		HostPIDSources:     hostPIDSources,
		HostIPCSources:     hostIPCSources,
	}, 0)
}

// NewNodelet is responsible for setting up and running a nodelet.  It is used in three different applications:
//   1 Integration tests
//   2 Nodelet binary
//   3 Standalone 'rioos' binary
// Eventually, #2 will be replaced with instances of #3
func NewNodelet(rioFlags *options.NodeletFlags, nodeCfg *componentconfig.NodeletConfiguration, nodeDeps *nodelet.NodeletDeps, runOnce bool, standaloneMode bool) (nodelet.NodeletBootstrap, error) {
	hostname := nodeutil.GetHostname(rioFlags.HostnameOverride)
	// Query the cloud provider for our node name, default to hostname if kcfg.Cloud == nil
	nodeName := getNodeName(hostname)

	// Setup event recorder if required.
	makeEventRecorder(nodeCfg, nodeDeps, nodeName)

	// Setup AllowedPrivileged
	setupPrivileged(nodeCfg.HostNetworkSources, nodeCfg.HostPIDSources, nodeCfg.HostIPCSources, nodeCfg.AllowPrivileged)

	//	credentialprovider.SetPreferredDockercfgPath(nodeCfg.RootDirectory)
	glog.V(2).Infof("Using root directory: %v", nodeCfg.RootDirectory)

	builder := nodeDeps.Builder
	if builder == nil {
		builder = CreateAndInitNodelet
	}
	if nodeDeps.OSInterface == nil {
		nodeDeps.OSInterface = rioruntime.RealOS{}
	}
	nlb, err := builder(nodeCfg, nodeDeps, &rioFlags.ContainerRuntimeOptions, &rioFlags.MachineRuntimeOptions, standaloneMode, rioFlags.HostnameOverride, rioFlags.NodeIP, rioFlags.ProviderID)
	if err != nil {
		return nil, fmt.Errorf("failed to create nodelet: %v", err)
	}

	rlimit.RlimitNumFiles(uint64(nodeCfg.MaxOpenFiles))

	return nlb, nil
}

func CreateAndInitNodelet(nodeCfg *componentconfig.NodeletConfiguration, nodeDeps *nodelet.NodeletDeps, crOptions *options.ContainerRuntimeOptions, mrOptions *options.MachineRuntimeOptions, standaloneMode bool, hostnameOverride, nodeIP, providerID string) (nlb nodelet.NodeletBootstrap, err error) {
	// TODO: block until all sources have delivered at least one update to the channel, or break the sync loop
	// up into "per source" synchronizations
	nlb, err = nodelet.NewMainNodelet(nodeCfg, nodeDeps, crOptions, mrOptions, standaloneMode, hostnameOverride, nodeIP, providerID)
	if err != nil {
		return nil, err
	}

	nlb.BirthCry()

	// nlb.StartGarbageCollection()

	return nlb, nil
}

// parseResourceList parses the given configuration map into an API
// ResourceList or returns an error.
func parseResourceList(m componentconfig.ConfigurationMap) (v1.ResourceList, error) {
	if len(m) == 0 {
		return nil, nil
	}
	rl := make(v1.ResourceList)
	for k, v := range m {
		switch v1.ResourceName(k) {
		// CPU, memory and local storage resources are supported.
		case v1.ResourceCPU, v1.ResourceMemory, v1.ResourceStorage:
			q, err := resource.ParseQuantity(v)
			if err != nil {
				return nil, err
			}
			if q.Sign() == -1 {
				return nil, fmt.Errorf("resource quantity for %q cannot be negative: %v", k, v)
			}
			rl[v1.ResourceName(k)] = q
		default:
			return nil, fmt.Errorf("cannot reserve %q resource", k)
		}
	}
	return rl, nil
}

// RunDockershim only starts the dockershim in current process. This is only used for cri validate testing purpose
// TODO(random-liu): Move this to a separate binary.
func RunDockershim(c *componentconfig.NodeletConfiguration, r *options.ContainerRuntimeOptions) error {
	// Create docker client.
	dockerClient := libdocker.ConnectToDockerOrDie(r.DockerEndpoint, c.RuntimeRequestTimeout.Duration,
		r.ImagePullProgressDeadline.Duration)

	// Initialize network plugin settings.
	binDir := r.CNIBinDir
	if binDir == "" {
		binDir = r.NetworkPluginDir
	}
	nh := &nodelet.NoOpLegacyHost{}
	pluginSettings := dockershim.NetworkPluginSettings{
		HairpinMode:       componentconfig.HairpinMode(c.HairpinMode),
		NonMasqueradeCIDR: c.NonMasqueradeCIDR,
		PluginName:        r.NetworkPluginName,
		PluginConfDir:     r.CNIConfDir,
		PluginBinDir:      binDir,
		MTU:               int(r.NetworkPluginMTU),
		LegacyRuntimeHost: nh,
	}

	// Initialize streaming configuration. (Not using TLS now)
	streamingConfig := &streaming.Config{
		// Use a relative redirect (no scheme or host).
		BaseURL:                         &url.URL{Path: "/cri/"},
		StreamIdleTimeout:               c.StreamingConnectionIdleTimeout.Duration,
		StreamCreationTimeout:           streaming.DefaultConfig.StreamCreationTimeout,
		SupportedRemoteCommandProtocols: streaming.DefaultConfig.SupportedRemoteCommandProtocols,
		SupportedPortForwardProtocols:   streaming.DefaultConfig.SupportedPortForwardProtocols,
	}

	ds, err := dockershim.NewDockerService(dockerClient, c.SeccompProfileRoot, r.AssemblySandboxImage,
		streamingConfig, &pluginSettings, c.RuntimeCgroups, c.CgroupDriver, r.DockerExecHandlerName, r.DockershimRootDirectory,
		r.DockerDisableSharedPID)
	if err != nil {
		return err
	}
	if err := ds.Start(); err != nil {
		return err
	}

	glog.V(2).Infof("Starting the GRPC server for the docker CRI shim.")
	server := dockerremote.NewDockerServer(c.RemoteRuntimeEndpoint, ds)
	if err := server.Start(); err != nil {
		return err
	}

	// Start the streaming server
	addr := net.JoinHostPort(c.Address, strconv.Itoa(int(c.Port)))
	return http.ListenAndServe(addr, ds)
}

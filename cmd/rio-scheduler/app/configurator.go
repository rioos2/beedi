// Copyright (c) 2018 Rio Advancement Inc.

package app

import (
	"fmt"
	"io/ioutil"
	"math/rand"
	"os"
	"time"

	"gitlab.com/rioos/beedi/cmd/rio-scheduler/app/options"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	extensionsinformers "gitlab.com/rioos/beedi/pkg/client/informers/extensions/v1beta1"

	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"

	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"

	"gitlab.com/rioos/beedi/plugin/pkg/scheduler"
	_ "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithmprovider"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	latestschedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api/latest"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/factory"

	"github.com/golang/glog"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	serviceaccountcontroller "gitlab.com/rioos/beedi/pkg/controller/serviceaccount"
	"gitlab.com/rioos/beedi/pkg/serviceaccount"
	clientbuilder "gitlab.com/rioos/beedi/rio.io/client"
	certutil "gitlab.com/rioos/beedi/rio.io/client-go/util/cert"
)

const (
	saTokenControllerName = "serviceaccount-token"
)

func createRecorder(arancli *clientset.Clientset, s *options.SchedulerServer) record.EventRecorder {
	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(arancli.Core().RESTClient()).Events("")})
	return eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: s.SchedulerName})
}

func createClient(s *options.SchedulerServer) (*clientset.Clientset, clientbuilder.ControllerClientBuilder, error) {
	rioconfig, err := clientcmd.BuildConfigFromFlags(s.APIServer, s.WatchServer, s.RioConfig)
	if err != nil {
		return nil, nil, fmt.Errorf("unable to build config from flags: %v", err)
	}

	rioconfig.ContentType = s.ContentType
	// Override rioconfig qps/burst settings from flags
	rioconfig.QPS = s.RioosAPIQPS
	rioconfig.Burst = int(s.RioosAPIBurst)

	rioosClient, err := clientset.NewForConfig(restclient.AddUserAgent(rioconfig, "leader-election"))
	if err != nil {
		return nil, nil, fmt.Errorf("invalid API configuration: %v", err)
	}

	rootClientBuilder := clientbuilder.SimpleControllerClientBuilder{
		ClientConfig: rioconfig,
	}

	var clientBuilder clientbuilder.ControllerClientBuilder
	if len(s.ServiceAccountKeyFile) > 0 && s.UseServiceAccountCredentials {
		clientBuilder = clientbuilder.SAControllerClientBuilder{
			ClientConfig:         restclient.AnonymousClientConfig(rioconfig),
			CoreClient:           rioosClient.Core(),
			AuthenticationClient: rioosClient.Authentication(),
			Namespace:            "rioos_system",
		}
	} else {
		clientBuilder = rootClientBuilder
	}

	/*saTokenControllerInitFunc := serviceAccountTokenControllerStarter{rootClientBuilder: rootClientBuilder}.startServiceAccountTokenController
	glog.V(1).Infof("started serviceAccount token controllers")

	if _, err := saTokenControllerInitFunc(s, rootClientBuilder); err != nil {
		return nil, nil, err
	}*/

	return rioosClient, clientBuilder, nil
}

// serviceAccountTokenControllerStarter is special because it must run first to set up permissions for other controllers.
// It cannot use the "normal" client builder, so it tracks its own. It must also avoid being included in the "normal"
// init map so that it can always run first.
type serviceAccountTokenControllerStarter struct {
	rootClientBuilder clientbuilder.ControllerClientBuilder
}

// ResyncPeriod returns a function which generates a duration each time it is
// invoked; this is so that multiple controllers don't get into lock-step and all
// hammer the apiserver with list requests simultaneously.
func ResyncPeriod(s *options.SchedulerServer) func() time.Duration {
	return func() time.Duration {
		factor := rand.Float64() + 1
		return time.Duration(float64(s.MinResyncPeriod.Nanoseconds()) * factor)
	}
}

func (c serviceAccountTokenControllerStarter) startServiceAccountTokenController(s *options.SchedulerServer, rootClientBuilder clientbuilder.ControllerClientBuilder) (bool, error) {
	versionedClient := rootClientBuilder.ClientOrDie("shared-informers")
	sharedInformers := informers.NewSharedInformerFactory(versionedClient, ResyncPeriod(s)())

	if len(s.ServiceAccountKeyFile) == 0 {
		glog.Warningf("%q is disabled because there is no private key", saTokenControllerName)
		return false, nil
	}
	privateKey, err := serviceaccount.ReadPrivateKey(s.ServiceAccountKeyFile)
	if err != nil {
		return true, fmt.Errorf("error reading key for service account token controller: %v", err)
	}

	var rootCA []byte
	if s.RootCAFile != "" {
		rootCA, err = ioutil.ReadFile(s.RootCAFile)
		if err != nil {
			return true, fmt.Errorf("error reading root-ca-file at %s: %v", s.RootCAFile, err)
		}
		if _, err := certutil.ParseCertsPEM(rootCA); err != nil {
			return true, fmt.Errorf("error parsing root-ca-file at %s: %v", s.RootCAFile, err)
		}
	} else {
		rootCA = c.rootClientBuilder.ConfigOrDie("tokens-controller").CAData
	}

	controller := serviceaccountcontroller.NewTokensController(
		sharedInformers.Core().V1().ServiceAccounts(),
		sharedInformers.Core().V1().Secrets(),
		c.rootClientBuilder.ClientOrDie("tokens-controller"),
		serviceaccountcontroller.TokensControllerOptions{
			TokenGenerator: serviceaccount.JWTTokenGenerator(privateKey),
			RootCA:         rootCA,
		},
	)
	go controller.Run(int(2), nil)

	// start the first set of informers now so that other controllers can start
	sharedInformers.Start(nil)

	return true, nil
}

// CreateScheduler encapsulates the entire creation of a runnable scheduler.
func CreateScheduler(
	s *options.SchedulerServer,
	arancli *clientset.Clientset,
	nodeInformer coreinformers.NodeInformer,
	assemblyInformer coreinformers.AssemblyInformer,
	pvInformer coreinformers.PersistentVolumeInformer,
	pvcInformer coreinformers.PersistentVolumeClaimInformer,
	replicationControllerInformer coreinformers.ReplicationControllerInformer,
	replicaSetInformer extensionsinformers.ReplicaSetInformer,
	serviceInformer coreinformers.ServiceInformer,
	recorder record.EventRecorder,
) (*scheduler.Scheduler, error) {
	configurator := factory.NewConfigFactory(
		s.SchedulerName,
		arancli,
		nodeInformer,
		assemblyInformer,
		pvInformer,
		pvcInformer,
		replicationControllerInformer,
		replicaSetInformer,
		serviceInformer,
		s.HardAssemblyAffinitySymmetricWeight,
	)

	// Rebuild the configurator with a default Create(...) method.
	configurator = &schedulerConfigurator{
		configurator,
		s.PolicyConfigFile,
		s.AlgorithmProvider,
		s.PolicyConfigMapName,
		s.PolicyConfigMapNamespace,
		s.UseLegacyPolicyConfig,
	}

	return scheduler.NewFromConfigurator(configurator, func(cfg *scheduler.Config) {
		cfg.Recorder = recorder
	})
}

// schedulerConfigurator is an interface wrapper that provides a way to create
// a scheduler from a user provided config file or ConfigMap object.
type schedulerConfigurator struct {
	scheduler.Configurator
	policyFile               string
	algorithmProvider        string
	policyConfigMap          string
	policyConfigMapNamespace string
	useLegacyPolicyConfig    bool
}

// getSchedulerPolicyConfig finds and decodes scheduler's policy config. If no
// such policy is found, it returns nil, nil.
func (sc schedulerConfigurator) getSchedulerPolicyConfig() (*schedulerapi.Policy, error) {
	var configData []byte
	var policyConfigMapFound bool
	var policy schedulerapi.Policy

	// If not in legacy mode, try to find policy ConfigMap.
	if !sc.useLegacyPolicyConfig && len(sc.policyConfigMap) != 0 {
		namespace := sc.policyConfigMapNamespace
		policyConfigMap, err := sc.GetClient().CoreV1().ConfigMaps(namespace).Get(sc.policyConfigMap, metav1.GetOptions{})
		if err != nil {
			return nil, fmt.Errorf("Error getting scheduler policy ConfigMap: %v.", err)
		}
		if policyConfigMap != nil {
			var configString string
			configString, policyConfigMapFound = policyConfigMap.Data[options.SchedulerPolicyConfigMapKey]
			if !policyConfigMapFound {
				return nil, fmt.Errorf("No element with key = '%v' is found in the ConfigMap 'Data'.", options.SchedulerPolicyConfigMapKey)
			}
			glog.V(5).Infof("Scheduler policy ConfigMap: %v", configString)
			configData = []byte(configString)
		}
	}

	// If we are in legacy mode or ConfigMap name is empty, try to use policy
	// config file.
	if !policyConfigMapFound {
		if _, err := os.Stat(sc.policyFile); err != nil {
			// No config file is found.
			return nil, nil
		}
		var err error
		configData, err = ioutil.ReadFile(sc.policyFile)
		if err != nil {
			return nil, fmt.Errorf("unable to read policy config: %v", err)
		}
	}

	if err := runtime.DecodeInto(latestschedulerapi.Codec, configData, &policy); err != nil {
		return nil, fmt.Errorf("invalid configuration: %v", err)
	}
	return &policy, nil
}

// Create implements the interface for the Configurator, hence it is exported
// even though the struct is not.
func (sc schedulerConfigurator) Create() (*scheduler.Config, error) {
	policy, err := sc.getSchedulerPolicyConfig()
	if err != nil {
		return nil, err
	}
	// If no policy is found, create scheduler from algorithm provider.
	if policy == nil {
		if sc.Configurator != nil {
			return sc.Configurator.CreateFromProvider(sc.algorithmProvider)
		}
		return nil, fmt.Errorf("Configurator was nil")
	}

	return sc.CreateFromConfig(*policy)
}

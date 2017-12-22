/*
Copyright 2016 The RioOS authors.
*/

package server
//
// import (
//   "io/ioutil"
//   "fmt"
//   "gitlab.com/rioos/beedi/pkg/apis/core/v1"
//   metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
//   constants "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
//   rioadmapi "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
//   "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
//   "gitlab.com/rioos/beedi/pkg/api/legacyscheme"
//   	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
//     "gitlab.com/rioos/beedi/cmd/rio-admin/discovery"
//   clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
//   rioconfigutil "gitlab.com/rioos/beedi/cmd/rio-admin/util/rioconfig"
// )
//
//
// // NewInit validates given arguments and instantiates Init struct with provided information.
// func NewInit(cfgPath string, cfg *rioadmapi.MasterConfiguration, skipTokenPrint bool) (*Init, error) {
//
//   if cfgPath != "" {
// 		b, err := ioutil.ReadFile(cfgPath)
// 		if err != nil {
// 			return nil, fmt.Errorf("unable to read config from %q [%v]", cfgPath, err)
// 		}
// 		if err := runtime.DecodeInto(legacyscheme.Codecs.UniversalDecoder(), b, cfg); err != nil {
// 			return nil, fmt.Errorf("unable to decode config from %q [%v]", cfgPath, err)
// 		}
// 	}
//   return &Init{cfg: cfg, skipTokenPrint: skipTokenPrint}, nil
//
// }
//
// // Init defines struct used by "rioadm init" command
// type Init struct {
// 	cfg            *rioadmapi.MasterConfiguration
// 	skipTokenPrint bool
// 	dryRun         bool
// }
//
// func (i *Init) LoadOrGenerateSettingsMap(bootstrapPath, configPath, cirDir  string) error {
//   tokenID := i.cfg.Token
//   // tokenID, tokenSecret, err := tokenutil.ParseToken(i.cfg.Token)
//   // if err != nil {
//   //   return  err
//   // }
//
//   // if cfgPath != "" {
//   //   client, err := createClient(cfg, dryRun, cfgPath)
//   // }
//   //
//   // config, err := clientcmd.LoadFromFile(path)
//   // if err != nil {
//   //   return  fmt.Errorf("failed to load admin rioconfig [%v]", err)
//   // }
//
//   // ClientSetFromFile(bootstrapPath)
//
//   endpoint := fmt.Sprintf("%s:%d",i.cfg.API.AdvertiseAddress, i.cfg.API.BindPort)
//
//   insecureBootstrapConfig := buildInsecureBootstrapRioConfig(endpoint)
//   clusterName := insecureBootstrapConfig.Contexts[insecureBootstrapConfig.CurrentContext].Cluster
//
//   insecureClient, err := rioconfigutil.ToClientSet(insecureBootstrapConfig)
//   if err != nil {
//     return  err
//   }
//
//   // Make an initial insecure connection to get the cluster-info ConfigMap
//   var bootstrapSecretInfo *v1.Secret
//   wait.PollImmediateInfinite(constants.DiscoveryRetryInterval, func() (bool, error) {
//     var err error
//     bootstrapSecretInfo, err = insecureClient.CoreV1().Secrets(metav1.NamespaceSystem).Get(tokenID, metav1.GetOptions{})
//     if err != nil {
//       fmt.Printf("[discovery] Failed to request cluster info, will try again: [%s]\n", err)
//       return false, nil
//     }
//     return true, nil
//   })
//
//   fmt.Printf("Secure node %s config using secret : %#v ",clusterName,bootstrapSecretInfo)
// rioadmapi.NodeConfiguration{
//
// }
// discovery.For(nodeCfg)
//   return nil
// }
//
// // buildInsecureBootstrapRioConfig makes a RioConfig object that connects insecurely to the API Server for bootstrapping purposes
// func buildInsecureBootstrapRioConfig(endpoint string) *clientcmdapi.Config {
// 	masterEndpoint := fmt.Sprintf("http://%s", endpoint)
// 	clusterName := "rioos"
// 	bootstrapConfig := rioconfigutil.CreateBasic(masterEndpoint, clusterName, constants.BootstrapUser, []byte{})
// 	bootstrapConfig.Clusters[clusterName].InsecureSkipTLSVerify = true
// 	return bootstrapConfig
// }
//
//
// // // createClient creates a clientset.Interface object
// // func createClient(cfg *rioadmapi.MasterConfiguration, dryRun bool, configPath string) (clientset.Interface, error) {
// // 	if dryRun {
// // 		// If we're dry-running; we should create a faked client that answers some GETs in order to be able to do the full init flow and just logs the rest of requests
// // 		dryRunGetter := apiclient.NewInitDryRunGetter(cfg.NodeName, cfg.Networking.ServiceSubnet)
// // 		return apiclient.NewDryRunClient(dryRunGetter, os.Stdout), nil
// // 	}
// //
// //   if configPath == "" {
// //     configPath = rioadmconstants.GetBootstrapRioConfigPath()
// //   }
// // 	// If we're acting for real, we should create a connection to the API server and wait for it to come up
// // 	return rioconfigutil.ClientSetFromFile(configPath)
// // }

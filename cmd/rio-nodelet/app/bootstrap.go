// Copyright (c) 2017 RioCorp Inc.

package app

import (
	"fmt"
	_ "net/http/pprof"
	"os"
	"path/filepath"

	"github.com/golang/glog"

	// certificates "gitlab.com/rioos/beedi/pkg/client/clientset/typed/certificates/v1beta1"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	// "gitlab.com/rioos/beedi/pkg/nodelet/util/csr"
	rioinit "gitlab.com/rioos/beedi/cmd/rio-admin/server"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
	// "gitlab.com/rioos/beedi/cmd/rio-admin/discovery"
	rioadmapi "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
	// clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
	// certutil "gitlab.com/rioos/beedi/rio.io/client-go/util/cert"
)

const (
	defaultNodeletClientCertificateFile = "nodelet-client.crt"
	defaultNodeletClientKeyFile         = "nodelet-client.key"
)

// bootstrapClientCert requests a client cert for nodelet if the rioconfigPath file does not exist.
// The rioconfig at bootstrapPath is used to request a client certificate from the API server.
// On success, a rioconfig file referencing the generated key and obtained certificate is written to rioconfigPath.
// The certificate and key file are stored in certDir.
func bootstrapClientCert(rioconfigPath string, bootstrapPath string, certDir string, nodeName types.NodeName) error {
	// Short-circuit if the rioconfig file already exists.
	// TODO: inspect the rioconfig, ensure a rest client can be built from it, verify client cert expiration, etc.
	_, err := os.Stat(rioconfigPath)
	if err == nil {
		glog.V(2).Infof("Rioconfig %s exists, skipping bootstrap", rioconfigPath)
		return nil
	}
	if !os.IsNotExist(err) {
		glog.Errorf("Error reading rioconfig %s, skipping bootstrap: %v", rioconfigPath, err)
		return err
	}

	glog.V(2).Info("Using bootstrap rioconfig to generate TLS client cert, key and rioconfig file")
	certPath := filepath.Join(certDir, defaultNodeletClientCertificateFile)
	bcfg := &rioadmapi.NodeConfiguration{
		CACertPath: certPath,
		NodeName:   string(nodeName),
	}
	init, err := rioinit.NewJoin(bootstrapPath, []string{}, bcfg)
	if err != nil {
		return fmt.Errorf("bootstrap token initializing err : %v",err)
	}

	success := false
	err = init.LoadOrGenerateSettingsMap(bootstrapPath, rioconfigPath)
	if err != nil {
		return err
	}

	// btoken := "abcdef.0123456789abcdef" //  os.Getenv("BOOTSTRAP_TOKEN")
	// hostname, _ := os.Hostname()
	// conf := &rioconfigapi.NodeConfiguration{
	// 	DiscoveryTokenAPIServers: []string{"192.168.2.47:9636"}, // os.Getenv("API_SERVER")
	// 	NodeName:                hostname,
	// 	DiscoveryToken: btoken,
	// 	// TLSBootstrapToken:       btoken,
	// 	// Token:                   btoken,
	// }
	//  con, err := discovery.For(conf)
	//
	// bootstrapClientConfig, err := loadRESTClientConfig(bootstrapPath)
	// if err != nil {
	// 	return fmt.Errorf("unable to load bootstrap rioconfig: %v", err)
	// }
	// bootstrapClient, err := certificates.NewForConfig(bootstrapClientConfig)
	// if err != nil {
	// 	return fmt.Errorf("unable to create certificates signing request client: %v", err)
	// }
	//

	//
	// // Get the private key.
	// keyPath, err := filepath.Abs(filepath.Join(certDir, defaultNodeletClientKeyFile))
	// if err != nil {
	// 	return fmt.Errorf("unable to build bootstrap key path: %v", err)
	// }
	// keyData, _, err := certutil.LoadOrGenerateKeyFile(keyPath)
	// if err != nil {
	// 	return err
	// }

	// // Get the cert.
	// certPath, err := filepath.Abs(filepath.Join(certDir, defaultNodeletClientCertificateFile))
	// if err != nil {
	// 	return fmt.Errorf("unable to build bootstrap client cert path: %v", err)
	// }
	// certData, err := csr.RequestNodeCertificate(bootstrapClient.CertificateSigningRequests(), keyData, nodeName)
	// if err != nil {
	// 	return err
	// }
	// if err := certutil.WriteCert(certPath, certData); err != nil {
	// 	return err
	// }
	defer func() {
		if !success {
			if err := os.Remove(certPath); err != nil {
				glog.Warningf("Cannot clean up the cert file %q: %v", certPath, err)
			}
			if err := os.Remove(rioconfigPath); err != nil {
				glog.Warningf("Cannot clean up the config file %q: %v", certPath, err)
			}
		}
	}()
	//
	// // Get the CA data from the bootstrap client config.
	// caFile, caData := bootstrapClientConfig.CAFile, []byte{}
	// if len(caFile) == 0 {
	// 	caData = bootstrapClientConfig.CAData
	// }
	//
	// // Build resulting rioconfig.
	// rioconfigData := clientcmdapi.Config{
	// 	// Define a cluster stanza based on the bootstrap rioconfig.
	// 	Clusters: map[string]*clientcmdapi.Cluster{"default-cluster": {
	// 		Server:                   bootstrapClientConfig.Host,
	// 		InsecureSkipTLSVerify:    bootstrapClientConfig.Insecure,
	// 		CertificateAuthority:     caFile,
	// 		CertificateAuthorityData: caData,
	// 	}},
	// 	// Define auth based on the obtained client cert.
	// 	AuthInfos: map[string]*clientcmdapi.AuthInfo{"default-auth": {
	// 		ClientCertificate: certPath,
	// 		ClientKey:         keyPath,
	// 	}},
	// 	// Define a context that connects the auth info and cluster, and set it as the default
	// 	Contexts: map[string]*clientcmdapi.Context{"default-context": {
	// 		Cluster:   "default-cluster",
	// 		AuthInfo:  "default-auth",
	// 		Namespace: "default",
	// 	}},
	// 	CurrentContext: "default-context",
	// }
	//
	// // Marshal to disk
	// if err := clientcmd.WriteToFile(rioconfigData, rioconfigPath); err != nil {
	// 	return err
	// }

	success = true
	return nil
}

func loadRESTClientConfig(rioconfig string) (*restclient.Config, error) {
	// Load structured rioconfig data from the given path.
	loader := &clientcmd.ClientConfigLoadingRules{ExplicitPath: rioconfig}
	loadedConfig, err := loader.Load()
	if err != nil {
		return nil, err
	}
	// Flatten the loaded data to a particular restclient.Config based on the current context.
	return clientcmd.NewNonInteractiveClientConfig(
		*loadedConfig,
		loadedConfig.CurrentContext,
		&clientcmd.ConfigOverrides{},
		loader,
	).ClientConfig()
}

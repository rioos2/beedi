// Copyright (c) 2018 Rio Advancement Inc.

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
		return fmt.Errorf("bootstrap token initializing err : %v", err)
	}

	success := false
	err = init.LoadOrGenerateSettingsMap(bootstrapPath, rioconfigPath)
	if err != nil {
		return err
	}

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

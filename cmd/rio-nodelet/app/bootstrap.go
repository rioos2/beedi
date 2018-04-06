// Copyright (c) 2018 Rio Advancement Inc.

package app

import (
	_ "net/http/pprof"

	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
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
	// use OTP process instead of bootstrap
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

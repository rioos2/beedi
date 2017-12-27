/*
Copyright 2016 The RioOS Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package discovery

import (
	"fmt"
	"net/url"

	clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
	rioadmapi "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
	"gitlab.com/rioos/beedi/cmd/rio-admin/discovery/file"
	"gitlab.com/rioos/beedi/cmd/rio-admin/discovery/https"
	"gitlab.com/rioos/beedi/cmd/rio-admin/discovery/token"
	// rioconfigutil "gitlab.com/rioos/beedi/cmd/rio-admin/util/rioconfig"
)

// TokenUser defines token user
const TokenUser = "bootstrap-token-user"

// For returns a RioConfig object that can be used for doing the TLS Bootstrap with the right credentials
// Also, before returning anything, it makes sure it can trust the API Server
func For(cfg *rioadmapi.NodeConfiguration) (*clientcmdapi.Config, error) {
	// TODO: Print summary info about the CA certificate, along with the checksum signature
	// we also need an ability for the user to configure the client to validate received CA cert against a checksum
	endpoint := fmt.Sprintf("%s:%d",cfg.API.AdvertiseAddress, cfg.API.BindPort)
	cfg.DiscoveryTokenAPIServers = []string{endpoint}
	clusterinfo, err := GetValidatedSettingsMap(cfg)
	if err != nil {
		return nil, fmt.Errorf("couldn't validate the identity of the API Server: %v", err)
	}

	return clusterinfo, nil
}

// GetValidatedClusterInfoObject returns a validated Cluster object that specifies where the cluster is and the CA cert to trust
func GetValidatedClusterInfoObject(cfg *rioadmapi.NodeConfiguration) (*clientcmdapi.Cluster, error) {
	switch {
	case len(cfg.DiscoveryFile) != 0:
		if isHTTPSURL(cfg.DiscoveryFile) {
			return https.RetrieveValidatedClusterInfo(cfg.DiscoveryFile)
		}
		return file.RetrieveValidatedClusterInfo(cfg.DiscoveryFile)
	case len(cfg.DiscoveryToken) != 0:
		return token.RetrieveValidatedClusterInfo(cfg.API.Protocal, cfg.CurrentContext, cfg.DiscoveryToken, cfg.DiscoveryTokenAPIServers, cfg.DiscoveryTokenCACertHashes)
	default:
		return nil, fmt.Errorf("couldn't find a valid discovery configuration")
	}
}

func GetValidatedSettingsMap(cfg *rioadmapi.NodeConfiguration) (*clientcmdapi.Config, error) {
	switch {
	case len(cfg.Token) != 0:
		return token.RetrieveValidatedSettingsMap(cfg.API.Protocal, cfg.CurrentContext, cfg.Token, cfg.DiscoveryTokenAPIServers, cfg.DiscoveryTokenCACertHashes)
	default:
		return nil, fmt.Errorf("couldn't find a valid discovery configuration")
	}
}

// isHTTPSURL checks whether the string is parsable as an URL and whether the Scheme is https
func isHTTPSURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https"
}

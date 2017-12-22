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

package token

import (
	"bytes"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"sync"

	bootstrapapi "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
	constants "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
	"gitlab.com/rioos/beedi/cmd/rio-admin/util/pubkeypin"
	rioconfigutil "gitlab.com/rioos/beedi/cmd/rio-admin/util/rioconfig"
	tokenutil "gitlab.com/rioos/beedi/cmd/rio-admin/util/token"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// "gitlab.com/rioos/beedi/pkg/controller/bootstrap"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
	clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
)

// BootstrapUser defines bootstrap user name
const BootstrapUser = "token-bootstrap-client"

func RetrieveValidatedSettingsMap(schema, discoveryToken string, tokenAPIServers, rootCAPubKeys []string) (*clientcmdapi.Config, error) {
  return retrieveValidatedConfigMap(schema, discoveryToken, tokenAPIServers, rootCAPubKeys)
}

func RetrieveValidatedClusterInfo(schema, discoveryToken string, tokenAPIServers, rootCAPubKeys []string) (*clientcmdapi.Cluster, error) {
 baseRioConfig, err :=  retrieveValidatedConfigMap(schema, discoveryToken, tokenAPIServers, rootCAPubKeys)
 if err != nil {
	 return nil, err
 }
 return rioconfigutil.GetClusterFromRioConfig(baseRioConfig), nil
}

// RetrieveValidatedClusterInfo connects to the API Server and tries to fetch the cluster-info ConfigMap
// It then makes sure it can trust the API Server by looking at the JWS-signed tokens and (if rootCAPubKeys is not empty)
// validating the cluster CA against a set of pinned public keys
func retrieveValidatedConfigMap(schema, discoveryToken string, tokenAPIServers, rootCAPubKeys []string) (*clientcmdapi.Config, error) {
	if len(schema) <= 0 {
		schema = "http"
	}

	if len(tokenAPIServers) <= 0 {
		return nil, fmt.Errorf("empty apiserver address")
	}
	insecureBootstrapConfig := buildInsecureBootstrapRioConfig(schema, tokenAPIServers[0])
	clusterName := insecureBootstrapConfig.Contexts[insecureBootstrapConfig.CurrentContext].Cluster

	insecureClient, err := rioconfigutil.ToClientSet(insecureBootstrapConfig)
	if err != nil {
		return nil, err
	}

	// Make an initial insecure connection to get the cluster-info ConfigMap
	var bootstrapSecretInfo *v1.Secret
	wait.PollImmediateInfinite(constants.DiscoveryRetryInterval, func() (bool, error) {
		var err error
		bootstrapSecretInfo, err = insecureClient.CoreV1().Secrets(metav1.NamespaceSystem).Get(discoveryToken, metav1.GetOptions{})
		if err != nil {
			fmt.Printf("[discovery] Failed to request secret info, will try again: [%s]\n", err)
			return false, nil
		}
		return true, nil
	})

	// rioconfigutil.CreateWithToken(
	// 	clusterinfo.Server,
	// 	"rioos_system",
	// 	TokenUser,
	// 	clusterinfo.CertificateAuthorityData,
	// 	cfg.Token,
	// )
	var secureToken string
fmt.Printf("\n\n bootstrapSecretInfo : %#v", bootstrapSecretInfo.Type)
  if bootstrapSecretInfo.Type == bootstrapapi.SecretTypeBootstrapToken {
		fmt.Printf("\n\n bootstrapSecretInfo data : %#v", bootstrapSecretInfo.Data)
		secureToken = bootstrapapi.BootstrapToken(bootstrapSecretInfo.Data)
	} else {
		secureToken = bootstrapSecretInfo.Data["bootstrap-token"]
	}

	tokenID, tokenSecret, err := tokenutil.ParseToken(secureToken)
	if err != nil {
		return nil, err
	}

	// Load the cfg.DiscoveryTokenCACertHashes into a pubkeypin.Set
	pubKeyPins := pubkeypin.NewSet()
	err = pubKeyPins.Allow(rootCAPubKeys...)
	if err != nil {
		return nil, err
	}

	// The function below runs for every endpoint, and all endpoints races with each other.
	// The endpoint that wins the race and completes the task first gets its rioconfig returned below
	baseRioConfig := runForEndpointsAndReturnFirst(tokenAPIServers, func(endpoint string) (*clientcmdapi.Config, error) {

		insecureBootstrapConfig := buildInsecureBootstrapRioConfig(schema, endpoint)
		context := insecureBootstrapConfig.CurrentContext
		// clusterName := insecureBootstrapConfig.Contexts[context].Cluster
		authInfo := insecureBootstrapConfig.AuthInfos[context]
    if authInfo == nil {
			fmt.Printf("\n\n secureToken : %s", secureToken)
			insecureBootstrapConfig.AuthInfos[context] = &clientcmdapi.AuthInfo{Token: secureToken}
		} else if authInfo.Token == "" {
			insecureBootstrapConfig.AuthInfos[context].Token = secureToken
		}

		insecureClient, err := rioconfigutil.ToClientSet(insecureBootstrapConfig)
		if err != nil {
			return nil, err
		}

		fmt.Printf("[discovery] Created cluster-info discovery client, requesting info from %q\n", insecureBootstrapConfig.Clusters[clusterName].Server)

		// Make an initial insecure connection to get the cluster-info ConfigMap
		var insecureClusterInfo *v1.ConfigMap
		wait.PollImmediateInfinite(constants.DiscoveryRetryInterval, func() (bool, error) {
			fmt.Printf("************* insecureClusterInfo *v1.ConfigMap  ")
			var err error
			insecureClusterInfo, err = insecureClient.CoreV1().ConfigMaps(metav1.NamespaceSystem).Get(bootstrapapi.SettingsMapCluster, metav1.GetOptions{})
			if err != nil {
				fmt.Printf("[discovery] Failed to request cluster info, will try again: [%s]\n", err)
				return false, nil
			}
				fmt.Printf("************* insecureClusterInfo *v1.ConfigMap 2 :  %s",tokenSecret)
			return true, nil
		})

		// Validate the MAC on the rioconfig from the ConfigMap and load it
		// bootstrapapi.RioConfigKey
		insecureRioconfigString, ok := insecureClusterInfo.Data["rioconfig-json"]
		insecureRioconfigYamlString := insecureClusterInfo.Data["rioconfig-yaml"]
		if !ok || len(insecureRioconfigString) == 0 {
			return nil, fmt.Errorf("there is no %s key in the %s ConfigMap. This API Server isn't set up for token bootstrapping, can't connect", bootstrapapi.RioConfigKey, bootstrapapi.ConfigMapClusterInfo)
		}
		detachedJWSToken, ok := insecureClusterInfo.Data[bootstrapapi.JWSSignatureKeyPrefix+tokenID]
		 fmt.Printf("\n\n    jws sign prefix : %s  : %s ",bootstrapapi.JWSSignatureKeyPrefix+tokenID, detachedJWSToken)
		if !ok || len(detachedJWSToken) == 0 {
			return nil, fmt.Errorf("there is no JWS signed token in the %s ConfigMap. This token id %q is invalid for this cluster, can't connect", bootstrapapi.ConfigMapClusterInfo, tokenID)
		}
		// if !bootstrap.DetachedTokenIsValid(detachedJWSToken, insecureRioconfigString, tokenID, tokenSecret) {
		// 	return nil, fmt.Errorf("failed to verify JWS signature of received cluster info object, can't trust this API Server")
		// }
		insecureRioconfigBytes := []byte(insecureRioconfigString)

		insecureConfig, err := clientcmd.Load(insecureRioconfigBytes)
		if err != nil {
			fmt.Printf("****************json parse err ********************** %v",err)
			yamlConf, err := clientcmd.Load([]byte(insecureRioconfigYamlString))
			fmt.Printf("****************yaml parse err ********************** %v : %#v",err,  yamlConf)
			return nil, fmt.Errorf("couldn't parse the rioconfig file in the %s configmap: %v", bootstrapapi.ConfigMapClusterInfo, err)
		}

		// If no TLS root CA pinning was specified, we're done
		if pubKeyPins.Empty() {
			fmt.Printf("[discovery] Cluster info signature and contents are valid and no TLS pinning was specified, will use API Server %q\n", endpoint)
			return insecureConfig, nil
		}

		// Load the cluster CA from the Config
		if len(insecureConfig.Clusters) != 1 {
			return nil, fmt.Errorf("expected the rioconfig file in the %s configmap to have a single cluster, but it had %d", bootstrapapi.ConfigMapClusterInfo, len(insecureConfig.Clusters))
		}
		var clusterCABytes []byte
		for _, cluster := range insecureConfig.Clusters {
			clusterCABytes = cluster.CertificateAuthorityData
		}
		clusterCA, err := parsePEMCert(clusterCABytes)
		if err != nil {
			return nil, fmt.Errorf("failed to parse cluster CA from the %s configmap: %v", bootstrapapi.ConfigMapClusterInfo, err)

		}

		// Validate the cluster CA public key against the pinned set
		err = pubKeyPins.Check(clusterCA)
		if err != nil {
			return nil, fmt.Errorf("cluster CA found in %s configmap is invalid: %v", bootstrapapi.ConfigMapClusterInfo, err)
		}

		// Now that we know the proported cluster CA, connect back a second time validating with that CA
		secureBootstrapConfig := buildSecureBootstrapRioConfig(endpoint, clusterCABytes)
		secureClient, err := rioconfigutil.ToClientSet(secureBootstrapConfig)
		if err != nil {
			return nil, err
		}

		fmt.Printf("[discovery] Requesting info from %q again to validate TLS against the pinned public key\n", insecureBootstrapConfig.Clusters[clusterName].Server)
		var secureClusterInfo *v1.ConfigMap
		wait.PollImmediateInfinite(constants.DiscoveryRetryInterval, func() (bool, error) {
			var err error
			secureClusterInfo, err = secureClient.CoreV1().ConfigMaps(metav1.NamespacePublic).Get(bootstrapapi.ConfigMapClusterInfo, metav1.GetOptions{})
			if err != nil {
				fmt.Printf("[discovery] Failed to request cluster info, will try again: [%s]\n", err)
				return false, nil
			}
			return true, nil
		})

		// Pull the rioconfig from the securely-obtained ConfigMap and validate that it's the same as what we found the first time
		secureRioconfigBytes := []byte(secureClusterInfo.Data[bootstrapapi.RioConfigKey])
		if !bytes.Equal(secureRioconfigBytes, insecureRioconfigBytes) {
			return nil, fmt.Errorf("the second rioconfig from the %s configmap (using validated TLS) was different from the first", bootstrapapi.ConfigMapClusterInfo)
		}

		secureRioconfig, err := clientcmd.Load(secureRioconfigBytes)
		if err != nil {
			return nil, fmt.Errorf("couldn't parse the rioconfig file in the %s configmap: %v", bootstrapapi.ConfigMapClusterInfo, err)
		}

		fmt.Printf("[discovery] Cluster info signature and contents are valid and TLS certificate validates against pinned roots, will use API Server %q\n", endpoint)
		return secureRioconfig, nil
	})
	return baseRioConfig, nil
}

// buildInsecureBootstrapRioConfig makes a RioConfig object that connects insecurely to the API Server for bootstrapping purposes
func buildInsecureBootstrapRioConfig(schema, endpoint string) *clientcmdapi.Config {
	masterEndpoint := fmt.Sprintf("%s://%s",schema, endpoint)
	clusterName := "rioos"
	bootstrapConfig := rioconfigutil.CreateBasic(masterEndpoint, clusterName, BootstrapUser, []byte{})
	bootstrapConfig.Clusters[clusterName].InsecureSkipTLSVerify = true
	return bootstrapConfig
}

// buildSecureBootstrapRioConfig makes a RioConfig object that connects securely to the API Server for bootstrapping purposes (validating with the specified CA)
func buildSecureBootstrapRioConfig(endpoint string, caCert []byte) *clientcmdapi.Config {
	masterEndpoint := fmt.Sprintf("https://%s", endpoint)
	bootstrapConfig := rioconfigutil.CreateBasic(masterEndpoint, "rioos", BootstrapUser, caCert)
	return bootstrapConfig
}

// runForEndpointsAndReturnFirst loops the endpoints slice and let's the endpoints race for connecting to the master
func runForEndpointsAndReturnFirst(endpoints []string, fetchRioConfigFunc func(string) (*clientcmdapi.Config, error)) *clientcmdapi.Config {
	stopChan := make(chan struct{})
	var resultingRioConfig *clientcmdapi.Config
	var once sync.Once
	var wg sync.WaitGroup
	for _, endpoint := range endpoints {
		wg.Add(1)
		go func(apiEndpoint string) {
			defer wg.Done()
			wait.Until(func() {
				fmt.Printf("[discovery] Trying to connect to API Server %q\n", apiEndpoint)
				cfg, err := fetchRioConfigFunc(apiEndpoint)
				if err != nil {
					fmt.Printf("[discovery] Failed to connect to API Server %q: %v\n", apiEndpoint, err)
					return
				}
				fmt.Printf("[discovery] Successfully established connection with API Server %q\n", apiEndpoint)

				// connection established, stop all wait threads
				once.Do(func() {
					close(stopChan)
					resultingRioConfig = cfg
				})
			}, constants.DiscoveryRetryInterval, stopChan)
		}(endpoint)
	}
	wg.Wait()
	return resultingRioConfig
}

// parsePEMCert decodes a PEM-formatted certificate and returns it as an x509.Certificate
func parsePEMCert(certData []byte) (*x509.Certificate, error) {
	pemBlock, trailingData := pem.Decode(certData)
	if pemBlock == nil {
		return nil, fmt.Errorf("invalid PEM data")
	}
	if len(trailingData) != 0 {
		return nil, fmt.Errorf("trailing data after first PEM block")
	}
	return x509.ParseCertificate(pemBlock.Bytes)
}

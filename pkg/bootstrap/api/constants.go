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

package api

import (
	"fmt"
	"io/ioutil"
	"net"
	"os"
	"path/filepath"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/ipallocator"
	"gitlab.com/rioos/beedi/pkg/util/version"
)

// RioOSDir is the directory rioos owns for storing various configuration files
// This semi-constant MUST NOT be modified during runtime. It's a variable solely for use in unit testing.
var RioOSDir = "/etc/rioos"

const (
	// ManifestsSubDirName defines directory name to store manifests
	ManifestsSubDirName = "manifests"
	// TempDirForRioadm defines temporary directory for rioadm
	TempDirForRioadm = "/etc/rioos/tmp"

	// CACertAndKeyBaseName defines certificate authority base name
	CACertAndKeyBaseName = "ca"
	// CACertName defines certificate name
	CACertName = "ca.crt"
	// CAKeyName defines certificate name
	CAKeyName = "ca.key"

	// APIServerCertAndKeyBaseName defines API's server certificate and key base name
	APIServerCertAndKeyBaseName = "apiserver"
	// APIServerCertName defines API's server certificate name
	APIServerCertName = "apiserver.crt"
	// APIServerKeyName defines API's server key name
	APIServerKeyName = "apiserver.key"
	// APIServerCertCommonName defines API's server certificate common name (CN)
	APIServerCertCommonName = "rioos-apiserver"

	// APIServerNodeletClientCertAndKeyBaseName defines nodelet client certificate and key base name
	APIServerNodeletClientCertAndKeyBaseName = "apiserver-nodelet-client"
	// APIServerNodeletClientCertName defines nodelet client certificate name
	APIServerNodeletClientCertName = "apiserver-nodelet-client.crt"
	// APIServerNodeletClientKeyName defines nodelet client key name
	APIServerNodeletClientKeyName = "apiserver-nodelet-client.key"
	// APIServerNodeletClientCertCommonName defines nodelet client certificate common name (CN)
	APIServerNodeletClientCertCommonName = "rioos-apiserver-nodelet-client"

	// ServiceAccountKeyBaseName defines SA key base name
	ServiceAccountKeyBaseName = "sa"
	// ServiceAccountPublicKeyName defines SA public key base name
	ServiceAccountPublicKeyName = "sa.pub"
	// ServiceAccountPrivateKeyName defines SA private key base name
	ServiceAccountPrivateKeyName = "sa.key"

	// FrontProxyCACertAndKeyBaseName defines front proxy CA certificate and key base name
	FrontProxyCACertAndKeyBaseName = "front-proxy-ca"
	// FrontProxyCACertName defines front proxy CA certificate name
	FrontProxyCACertName = "front-proxy-ca.crt"
	// FrontProxyCAKeyName defines front proxy CA key name
	FrontProxyCAKeyName = "front-proxy-ca.key"

	// FrontProxyClientCertAndKeyBaseName defines front proxy certificate and key base name
	FrontProxyClientCertAndKeyBaseName = "front-proxy-client"
	// FrontProxyClientCertName defines front proxy certificate name
	FrontProxyClientCertName = "front-proxy-client.crt"
	// FrontProxyClientKeyName defines front proxy key name
	FrontProxyClientKeyName = "front-proxy-client.key"
	// FrontProxyClientCertCommonName defines front proxy certificate common name
	FrontProxyClientCertCommonName = "front-proxy-client" //used as subject.commonname attribute (CN)

	// AdminRioConfigFileName defines name for the RioConfig aimed to be used by the superuser/admin of the cluster
	AdminRioConfigFileName = "admin.conf"
	// NodeletBootstrapRioConfigFileName defines the file name for the RioConfig that the nodelet will use to do
	// the TLS bootstrap to get itself an unique credential
	NodeletBootstrapRioConfigFileName = "bootstrap-nodelet.conf"

	// NodeletRioConfigFileName defines the file name for the RioConfig that the master nodelet will use for talking
	// to the API server
	NodeletRioConfigFileName = "nodelet.conf"
	// ControllerManagerRioConfigFileName defines the file name for the controller manager's RioConfig file
	ControllerManagerRioConfigFileName = "controller-manager.conf"
	// SchedulerRioConfigFileName defines the file name for the scheduler's RioConfig file
	SchedulerRioConfigFileName = "scheduler.conf"

	// Some well-known users and groups in the core RioOS authorization system

	// ControllerManagerUser defines the well-known user the controller-manager should be authenticated as
	ControllerManagerUser = "system:rioos-controller-manager"
	// SchedulerUser defines the well-known user the scheduler should be authenticated as
	SchedulerUser = "system:rioos-scheduler"
	// MastersGroup defines the well-known group for the apiservers. This group is also superuser by default
	// (i.e. bound to the cluster-admin ClusterRole)
	MastersGroup = "system:masters"
	// NodesGroup defines the well-known group for all nodes.
	NodesGroup = "system:nodes"
	// NodesClusterRoleBinding defines the well-known ClusterRoleBinding which binds the too permissive system:node
	// ClusterRole to the system:nodes group. Since rioadm is using the Node Authorizer, this ClusterRoleBinding's
	// system:nodes group subject is removed if present.
	NodesClusterRoleBinding = "system:node"

	// NodeletBaseConfigMapRoleName defines the base nodelet configuration ConfigMap.
	NodeletBaseConfigMapRoleName = "rioadm:nodelet-base-configmap"

	// APICallRetryInterval defines how long rioadm should wait before retrying a failed API operation
	APICallRetryInterval = 500 * time.Millisecond
	// DiscoveryRetryInterval specifies how long rioadm should wait before retrying to connect to the master when doing discovery
	DiscoveryRetryInterval = 5 * time.Second
	// MarkMasterTimeout specifies how long rioadm should wait for applying the label and taint on the master before timing out
	MarkMasterTimeout = 2 * time.Minute
	// UpdateNodeTimeout specifies how long rioadm should wait for updating node with the initial remote configuration of nodelet before timing out
	UpdateNodeTimeout = 2 * time.Minute

	// MinimumAddressesInServiceSubnet defines minimum amount of nodes the Service subnet should allow.
	// We need at least ten, because the DNS service is always at the tenth cluster clusterIP
	MinimumAddressesInServiceSubnet = 10

	// DefaultTokenDuration specifies the default amount of time that a bootstrap token will be valid
	// Default behaviour is 24 hours
	DefaultTokenDuration = 24 * time.Hour

	// LabelNodeRoleMaster specifies that a node is a master
	// This is a duplicate definition of the constant in pkg/controller/service/service_controller.go
	LabelNodeRoleMaster = "node-role.rioos.io/master"

	// MasterConfigurationConfigMap specifies in what ConfigMap in the rioos-system namespace the `rioadm init` configuration should be stored
	MasterConfigurationConfigMap = "rioadm-config"

	// MasterConfigurationConfigMapKey specifies in what ConfigMap key the master configuration should be stored
	MasterConfigurationConfigMapKey = "MasterConfiguration"

	// NodeletBaseConfigurationConfigMap specifies in what ConfigMap in the rioos-system namespace the initial remote configuration of nodelet should be stored
	NodeletBaseConfigurationConfigMap = "nodelet-base-config-1.9"

	// NodeletBaseConfigurationConfigMapKey specifies in what ConfigMap key the initial remote configuration of nodelet should be stored
	// TODO: Use the constant ("nodelet.config.k8s.io") defined in pkg/nodelet/nodeletconfig/util/keys/keys.go
	// after https://github.com/rioos/rioos/pull/53833 being merged.
	NodeletBaseConfigurationConfigMapKey = "nodelet"

	// NodeletBaseConfigurationDir specifies the directory on the node where stores the initial remote configuration of nodelet
	NodeletBaseConfigurationDir = "/var/lib/nodelet/config/init"

	// NodeletBaseConfigurationFile specifies the file name on the node which stores initial remote configuration of nodelet
	// TODO: Use the constant ("nodelet.config.k8s.io") defined in pkg/nodelet/nodeletconfig/util/keys/keys.go
	// after https://github.com/rioos/rioos/pull/53833 being merged.
	NodeletBaseConfigurationFile = "nodelet"

	// MinExternalEtcdVersion indicates minimum external etcd version which rioadm supports
	MinExternalEtcdVersion = "3.0.14"

	// DefaultEtcdVersion indicates the default etcd version that rioadm uses
	DefaultEtcdVersion = "3.1.10"

	// Etcd defines variable used internally when referring to etcd component
	Etcd = "etcd"
	// RioAPIServer defines variable used internally when referring to rioos-apiserver component
	RioAPIServer = "rioos-apiserver"
	// RioControllerManager defines variable used internally when referring to rioos-controller-manager component
	RioControllerManager = "rioos-controller-manager"
	// RioScheduler defines variable used internally when referring to rioos-scheduler component
	RioScheduler = "rioos-scheduler"
	// RioProxy defines variable used internally when referring to rioos-proxy component
	RioProxy = "rioos-proxy"

	// SelfHostingPrefix describes the prefix workloads that are self-hosted by rioadm has
	SelfHostingPrefix = "self-hosted-"

	// RioCertificatesVolumeName specifies the name for the Volume that is used for injecting certificates to control plane components (can be both a hostPath volume or a projected, all-in-one volume)
	RioCertificatesVolumeName = "k8s-certs"

	// RioConfigVolumeName specifies the name for the Volume that is used for injecting the rioconfig to talk securely to the api server for a control plane component if applicable
	RioConfigVolumeName = "rioconfig"

	// NodeBootstrapTokenAuthGroup specifies which group a Node Bootstrap Token should be authenticated in
	NodeBootstrapTokenAuthGroup = "system:bootstrappers:rioadm:default-node-token"

	// DefaultCIImageRepository points to image registry where CI uploads images from ci-cross build job
	DefaultCIImageRepository = "gcr.io/rioos-ci-images"

	// CoreDNS defines a variable used internally when referring to the CoreDNS addon for a cluster
	CoreDNS = "coredns"
	// RioDNS defines a variable used internally when referring to the rioos-dns addon for a cluster
	RioDNS = "rioos-dns"
)

var (
	// MasterTaint is the taint to apply on the PodSpec for being able to run that Pod on the master
	MasterTaint = v1.Taint{
		Key:    LabelNodeRoleMaster,
		Effect: v1.TaintEffectNoSchedule,
	}

	// MasterToleration is the toleration to apply on the PodSpec for being able to run that Pod on the master
	MasterToleration = v1.Toleration{
		Key:    LabelNodeRoleMaster,
		Effect: v1.TaintEffectNoSchedule,
	}

	// AuthorizationPolicyPath defines the supported location of authorization policy file
	AuthorizationPolicyPath = filepath.Join(RioOSDir, "abac_policy.json")
	// AuthorizationWebhookConfigPath defines the supported location of webhook config file
	AuthorizationWebhookConfigPath = filepath.Join(RioOSDir, "webhook_authz.conf")

	// DefaultTokenUsages specifies the default functions a token will get
	DefaultTokenUsages = []string{"signing", "authentication"}

	// MasterComponents defines the master component names
	MasterComponents = []string{RioAPIServer, RioControllerManager, RioScheduler}

	// MinimumControlPlaneVersion specifies the minimum control plane version rioadm can deploy
	MinimumControlPlaneVersion = version.MustParseSemantic("v1.8.0")

	// MinimumNodeletVersion specifies the minimum version of nodelet which rioadm supports
	MinimumNodeletVersion = version.MustParseSemantic("v1.8.0")

	// MinimumRioProxyComponentConfigVersion specifies the minimum version for the rioProxyComponent
	MinimumRioProxyComponentConfigVersion = version.MustParseSemantic("v1.9.0-alpha.3")

	// SupportedEtcdVersion lists officially supported etcd versions with corresponding rioos releases
	SupportedEtcdVersion = map[uint8]string{
		8:  "3.0.17",
		9:  "3.1.10",
		10: "3.1.10",
	}
)

// EtcdSupportedVersion returns officially supported version of etcd for a specific rioos release
// if passed version is not listed, the function returns nil and an error
func EtcdSupportedVersion(versionString string) (*version.Version, error) {
	rioosVersion, err := version.ParseSemantic(versionString)
	if err != nil {
		return nil, err
	}

	if etcdStringVersion, ok := SupportedEtcdVersion[uint8(rioosVersion.Minor())]; ok {
		etcdVersion, err := version.ParseSemantic(etcdStringVersion)
		if err != nil {
			return nil, err
		}
		return etcdVersion, nil
	}
	return nil, fmt.Errorf("Unsupported or unknown rioos version")
}

// GetStaticPodDirectory returns the location on the disk where the Static Pod should be present
func GetStaticPodDirectory() string {
	return filepath.Join(RioOSDir, ManifestsSubDirName)
}

// GetStaticPodFilepath returns the location on the disk where the Static Pod should be present
func GetStaticPodFilepath(componentName, manifestsDir string) string {
	return filepath.Join(manifestsDir, componentName+".yaml")
}

// GetAdminRioConfigPath returns the location on the disk where admin rioconfig is located by default
func GetAdminRioConfigPath() string {
	return filepath.Join(RioOSDir, AdminRioConfigFileName)
}

// AddSelfHostedPrefix adds the self-hosted- prefix to the component name
func AddSelfHostedPrefix(componentName string) string {
	return fmt.Sprintf("%s%s", SelfHostingPrefix, componentName)
}

// CreateTempDirForRioadm is a function that creates a temporary directory under /etc/rioos/tmp (not using /tmp as that would potentially be dangerous)
func CreateTempDirForRioadm(dirName string) (string, error) {
	// creates target folder if not already exists
	if err := os.MkdirAll(TempDirForRioadm, 0700); err != nil {
		return "", fmt.Errorf("failed to create directory %q: %v", TempDirForRioadm, err)
	}

	tempDir, err := ioutil.TempDir(TempDirForRioadm, dirName)
	if err != nil {
		return "", fmt.Errorf("couldn't create a temporary directory: %v", err)
	}
	return tempDir, nil
}

// GetDNSIP returns a dnsIP, which is 10th IP in svcSubnet CIDR range
func GetDNSIP(svcSubnet string) (net.IP, error) {
	// Get the service subnet CIDR
	_, svcSubnetCIDR, err := net.ParseCIDR(svcSubnet)
	if err != nil {
		return nil, fmt.Errorf("couldn't parse service subnet CIDR %q: %v", svcSubnet, err)
	}

	// Selects the 10th IP in service subnet CIDR range as dnsIP
	dnsIP, err := ipallocator.GetIndexedIP(svcSubnetCIDR, 10)
	if err != nil {
		return nil, fmt.Errorf("unable to get tenth IP address from service subnet CIDR %s: %v", svcSubnetCIDR.String(), err)
	}

	return dnsIP, nil
}

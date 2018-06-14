/* Copyright (c) 2018 Rio Advancement Inc. */

package fabric

import (
	"bytes"
	"fmt"
	"github.com/golang/glog"
	"os"
	"text/template"
	// "github.com/hyperledger/fabric-sdk-go/pkg/common/providers/fab"
	// "github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"
	// bucketv1 "gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	buildapiv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/bucket"
	rioclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	buildclientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/builder/blockchain/fabric/chaincode"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type SmartContractTool interface {
	Setup(obj interface{}) error
	GetName() string
}

// S2IBuilder performs an STI build given the build object
type FabricChaincodeBuilder struct {
	build         *buildapiv1.Build
	client        buildclientv1.BuildInterface
	aranClient    rioclientset.Interface
	tools         map[string]SmartContractTool
	bucketManager bucket.Manager
}

type NetworkConfig struct {
	ChannelName      string
	NetworkName      string
	OrgName          string
	CryptoConfigPath string
	Organizations    []Organization
	Orderers         []OrdererConfig
	Peers            []PeerConfig
	CertAuthorities  []CertAuthority
}

type Organization struct {
	Name   string
	Domain string
	Peers  []string
	CAs    []string
}

type OrdererConfig struct {
	Name             string
	Url              string
	OrdererOrgDomain string
}

type PeerConfig struct {
	Name          string
	Url           string
	EventUrl      string
	PeerOrgDomain string
}

type CertAuthority struct {
	Name     string
	Url      string
	Username string
	Password string
}

// NewS2IBuilder creates a new newSmartContract instance
func NewChainCodeBuilder(buildsClient buildclientv1.BuildInterface, build *buildapiv1.Build, aranClient rioclientset.Interface) *FabricChaincodeBuilder {
	// delegate to internal implementation passing default implementation of builderFactory and validator
	// just create instance
	tools := map[string]SmartContractTool{
		v1.RioOSFabricChainCodeBuilder: chaincode.New(v1.RioOSFabricChainCodeBuilder),
	}

	return &FabricChaincodeBuilder{
		build:      build,
		client:     buildsClient,
		aranClient: aranClient,
		tools:      tools,
	}
}

// Build executes SmartContract build based on configured builder, SmartContract builder factory
// and SmartContract config validator
func (cb *FabricChaincodeBuilder) Build() error {
	af_id := cb.build.OwnerID(v1.KindAssemblyFactory)
	af, err := cb.aranClient.CoreV1().AssemblyFactorys().Get(af_id, metav1.GetOptions{})
	if err != nil {
		return err
	}

	bf_id := af.Metadata[v1.RioOSBlockChainNetworkId]

	bf, err := cb.aranClient.CoreV1().BlockChainFactorys().Get(bf_id, metav1.GetOptions{})
	if err != nil {
		return err
	}
	err = cb.fabricChainCodeBuilder(bf)

	return err
}

func (cb *FabricChaincodeBuilder) fabricChainCodeBuilder(bf *v1.BlockChainFactory) error {
	asmList, err := cb.aranClient.CoreV1().BlockChainFactorys().Describe(bf.Id)
	if err != nil {
		return err
	}

	var peers []v1.Assembly
	var orderers []v1.Assembly
	var cauths []v1.Assembly
	for _, assembly := range asmList.Items {
		if _, ok := assembly.Metadata[v1.RioOSFabricPeers]; ok {
			peers = append(peers, assembly)
		}
		if _, ok := assembly.Metadata[v1.RioOSFabricOrderer]; ok {
			orderers = append(orderers, assembly)
		}
		if _, ok := assembly.Metadata[v1.RioOSFabricCertificateAuthority]; ok {
			cauths = append(cauths, assembly)
		}

	}
	channelName := "composerchannel"
	orgName := bf.Metadata[v1.RioOSFabricOrgName]
	ordererOrgDomain := bf.Metadata[v1.RioOSFabricOrdererOrgDomainName]
	peerOrgDomain := bf.Metadata[v1.RioOSFabricPeerOrgDomainName]
	orgDomain := ordererOrgDomain
	adminUsername := bf.Metadata[v1.RioOSFabricNetworkAdminName]
	adminPassword := bf.Metadata[v1.RioOSFabricNetworkAdminPassword]

	// loc := bucketv1.DownloadOption{
	// 	Account:    bf.Account,
	// 	BucketName: bf.Metadata[v1.RioOSUserBucketName],
	// 	FileName:   file_name,
	// }

	ordererConfigs := []OrdererConfig{}
	peerConfigs := []PeerConfig{}

	for _, orderer := range orderers {
		// TODO: get port form endpoints match port and its host port
		ordererConfigs = append(ordererConfigs, OrdererConfig{
			Name:             orderer.Name,
			Url:              fmt.Sprintf("grpcs://%s:7050", orderer.Name),
			OrdererOrgDomain: ordererOrgDomain,
		})
	}

	var peerlist, calist []string

	caConfigs := []CertAuthority{}

	// CAConfig defines a CA configuration

	for _, ca := range cauths {
		calist = append(calist, ca.Name)
		caConfigs = append(caConfigs, CertAuthority{
			Name:     ca.Name,
			Url:      fmt.Sprintf("https://%s:7054", ca.Name),
			Username: adminUsername,
			Password: adminPassword,
		})
	}

	for _, peer := range peers {
		peerlist = append(peerlist, peer.Name)
		peerConfigs = append(peerConfigs, PeerConfig{
			Name:          peer.Name,
			Url:           fmt.Sprintf("grpcs://%s:7080", peer.Name),
			EventUrl:      fmt.Sprintf("grpcs://%s:7081", peer.Name),
			PeerOrgDomain: peerOrgDomain,
		})
	}

	networkConfig := NetworkConfig{
		NetworkName:      bf.Name,
		ChannelName:      channelName,
		CryptoConfigPath: "",
		Organizations: []Organization{
			{
				Name:   orgName,
				Domain: orgDomain,
				Peers:  peerlist,
				CAs:    calist,
			},
		},
		Orderers: ordererConfigs,
		Peers:    peerConfigs,
	}

	buff := new(bytes.Buffer)
	t := template.New("Config template")

	t, err = t.Parse(configtmpl)
	if err != nil {
		glog.Errorf("Failed to parse configuration template err:%v ", err)
		return err
	}

	err = t.Execute(buff, networkConfig)
	if err != nil {
		glog.Errorf("Failed to set configuration template err:%v ", err)
		return err
	}

	fSetup := chaincode.FabricSetup{
		// Channel parameters
		ChannelID:     channelName,
		ChannelConfig: os.Getenv("GOPATH") + "/..../" + "chainhero.channel.tx",

		// Chaincode parameters
		ChainCodeID:     "rioos-service",
		ChaincodeGoPath: os.Getenv("GOPATH"),
		ChaincodePath:   "/tmp/src/chaincode/",
		OrgAdmin:        "Admin",
		OrgName:         orgName,
		ConfigData:      buff.Bytes(),
		// User parameters
		UserName: adminUsername,
	}
	tool := cb.tools[v1.RioOSFabricChainCodeBuilder]

	return tool.Setup(fSetup)
}

// func Register(name string, mgr GenTool) {
// 	if _, ok := tools[name]; !ok {
// 		glog.Infof("Register new generator manager", name)
// 		tools[name] = mgr
// 		return
// 	}
// 	tools[name] = mgr
// 	glog.Infof("Update old generator manager(%s) ", name)
// }

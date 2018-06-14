/* Copyright (c) 2018 Rio Advancement Inc. */

package hyperledger

import (
	"fmt"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	bucketv1 "gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/blockchain/api"
	genesisconfig "gitlab.com/rioos/beedi/pkg/blockchain/network/config/hyperledger/configtxgen/localconfig"
	"gitlab.com/rioos/beedi/pkg/bucket"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/tar"
	"gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/util/fs"
)

type GenTool interface {
	Generate(interface{}, string) error
	GetName() string
}

var (
	defaultCompressorExtension = "tar"
	tools                      map[string]GenTool
	defaultUserCount           int = 1
)

// HyperledgerGenerator is the API client used by the generator
type HyperledgerGenerator struct {
	aranClient clientset.Interface
	// factorLister can list/get blockchainfactorys from the shared informer's store
	factorLister corelisters.BlockChainFactoryLister
	// assemblyLister can list/get assembly sets from the shared informer's store
	assemblyLister corelisters.AssemblyLister
	// serviceLister can list/get sevices from the shared informer's store
	serviceLister corelisters.ServiceLister

	defaultTempGeneratorDir string

	bucketManager bucket.Manager
}

// NewHyperledgerGenerator creates a new NewHyperledgerGenerator.
func NewHyperledgerGenerator(
	factoryInformer coreinformers.BlockChainFactoryInformer,
	assemblyInformer coreinformers.AssemblyInformer,
	serviceInformer coreinformers.ServiceInformer,
	client clientset.Interface,
	tempDir string) *HyperledgerGenerator {
	return &HyperledgerGenerator{
		aranClient:              client,
		factorLister:            factoryInformer.Lister(),
		assemblyLister:          assemblyInformer.Lister(),
		serviceLister:           serviceInformer.Lister(),
		defaultTempGeneratorDir: tempDir,
		bucketManager:           bucket.NewManager(client, tempDir),
	}
}

func (h *HyperledgerGenerator) Generate(bf *v1.BlockChainFactory, path string) (string, error) {
	tool, ok := tools[v1.RioOSFabricConfigTx]
	if !ok {
		return "", fmt.Errorf("Crypto gen tool not initialized yet")
	}
	cryptoConfig, err := h.hyperledgerConfig(bf)
	if err != nil {
		return "", fmt.Errorf("Failed to generate crypto config err: %v", err)
	}

	if err := tool.Generate(cryptoConfig, path); err != nil {
		return "", fmt.Errorf("Failed to generate crypto config err: %v", err)
	}

	txConfig, err := h.hyperledgerConfigTx(bf, path, cryptoConfig)
	if err != nil {
		return "", fmt.Errorf("Failed to generate configtx err: %v", err)
	}
	tool, ok = tools[v1.RioOSFabricConfigTx]
	if !ok {
		return "", fmt.Errorf("Crypto gen tool not initialized yet")
	}

	if err := tool.Generate(txConfig, path); err != nil {
		return "", fmt.Errorf("Failed to generate configtx err: %v", err)
	}
	t := tar.New(fs.NewFileSystem())
	fileName, err := t.CreateTarFile("", path)
	if err != nil {
		return fileName, err
	}
	glog.Infof("Generated configarations compressed to (%s)", fileName)
	return fileName, nil
}

func (h *HyperledgerGenerator) hyperledgerConfig(bf *v1.BlockChainFactory) (*api.CryptoConfig, error) {
	allAssemblys, err := h.assemblyLister.Assemblys(bf.Account).List(labels.Everything())
	if err != nil {
		return nil, err
	}

	// Ignore inactive assemblys.
	var peers []*v1.Assembly
	for _, assembly := range allAssemblys {
		if assembly.OwnerID(apihelpers.GetKind(v1.BlockChainFactory{})) == bf.Id {
			if _, ok := assembly.Metadata[v1.RioOSFabricPeers]; ok {
				peers = append(peers, assembly)
			}
		}
	}
	orgName := bf.Metadata[v1.RioOSFabricOrgName]
	ordererName := bf.Metadata[v1.RioOSFabricOrdererName]
	ordererOrgDomain := bf.Metadata[v1.RioOSFabricOrdererOrgDomainName]
	peerOrgDomain := bf.Metadata[v1.RioOSFabricPeerOrgDomainName]

	var peerOrgs []api.OrgSpec
	var orderOrgs []api.OrgSpec

	orderOrgs = append(orderOrgs, api.OrgSpec{
		Name:   ordererName,
		Domain: ordererOrgDomain,
		Specs:  []api.NodeSpec{{Hostname: strings.ToLower(ordererName)}},
		Users:  api.UsersSpec{defaultUserCount},
	})

	peerOrgs = append(peerOrgs, api.OrgSpec{
		Name:     orgName,
		Domain:   peerOrgDomain,
		Template: api.NodeTemplate{Count: len(peers)},
		Users:    api.UsersSpec{defaultUserCount},
	})

	config := &api.CryptoConfig{
		OrdererOrgs: orderOrgs,
		PeerOrgs:    peerOrgs,
	}

	return config, nil
}

func (h *HyperledgerGenerator) hyperledgerConfigTx(bf *v1.BlockChainFactory, path string, cryptConfig *api.CryptoConfig) (*api.ConfigtxOpt, error) {
	config := api.DefaultConfigTxOpt()
	allAssemblys, err := h.assemblyLister.Assemblys(bf.Account).List(labels.Everything())
	if err != nil {
		return nil, err
	}

	// Ignore inactive assemblys.
	var peers []*v1.Assembly
	for _, assembly := range allAssemblys {
		if assembly.OwnerID(apihelpers.GetKind(v1.BlockChainFactory{})) == bf.Id {
			if _, ok := assembly.Metadata[v1.RioOSFabricPeers]; ok {
				peers = append(peers, assembly)
			}
		}
	}
	orgs := make([]*genesisconfig.Organization, 0)
	// TODO: update profile orgs
	// profileOrgs := make([]*genesisconfig.Organization, 0)
	for _, peer := range cryptConfig.PeerOrgs {
		org := &genesisconfig.Organization{
			Name:           peer.Name,
			ID:             fmt.Sprintf("%sMSP", peer.Name),
			AdminPrincipal: genesisconfig.MemberRoleAdminPrincipal,
			AnchorPeers:    []*genesisconfig.AnchorPeer{},
		}
		org.MSPDir = fmt.Sprintf("%s/crypto-config/peerOrganizations/%s/msp", path, peer.Domain)
		for _, peer := range peers {
			org.AnchorPeers = append(org.AnchorPeers, &genesisconfig.AnchorPeer{
				Host: peer.Name,
				Port: 7051,
			})
		}

		orgs = append(orgs, org)
	}

	for _, orderer := range cryptConfig.OrdererOrgs {
		org := &genesisconfig.Organization{
			Name:           orderer.Name,
			ID:             fmt.Sprintf("%sMSP", orderer.Name),
			AdminPrincipal: genesisconfig.MemberRoleAdminPrincipal,
		}
		org.MSPDir = fmt.Sprintf("%s/crypto-config/ordererOrganizations/%s/msp", path, orderer.Domain)
		orgs = append(orgs, org)
	}
	config.ConfigTx.Organizations = orgs
	return config, nil
}

func (h *HyperledgerGenerator) PreOperation(bf *v1.BlockChainFactory, output string) error {
	return fmt.Errorf("HyperledgerGenerator PreOperation Not yet implemented")
}

func (h *HyperledgerGenerator) PostOperation(bf *v1.BlockChainFactory, output string) error {
	glog.Errorf("Start PostOperation upload file (%s) to remote storage")

	bucketName := bf.Metadata[v1.RioOSUserBucketName]
	if len(bucketName) <= 0 {
		return fmt.Errorf("Upload bucket name is empty, check whether user bucket is created or not ?")
	}

	err := h.bucketManager.Upload(bucketv1.UploadOption{
		Account:       bf.Account,
		BucketName:    bucketName,
		FileName:      fmt.Sprintf("%s.%s", bf.Name, defaultCompressorExtension),
		LocalFilePath: output})
	return err
}

func Register(name string, mgr GenTool) {
	if _, ok := tools[name]; !ok {
		glog.Infof("Register new generator manager", name)
		tools[name] = mgr
		return
	}
	tools[name] = mgr
	glog.Infof("Update old generator manager(%s) ", name)
}

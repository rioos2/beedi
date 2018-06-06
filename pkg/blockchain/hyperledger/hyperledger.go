/* Copyright (c) 2018 Rio Advancement Inc. */

package hyperledger

import (
	"fmt"

	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/blockchain/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

type GenTool interface {
	Generate(interface{}, string) error
	GetName() string
}

var (
	tools            map[string]GenTool
	defaultUserCount int = 1
)

// HyperledgerGenerator is the API client used by the generator
type HyperledgerGenerator struct {
	aranClient clientset.Interface
	// factorLister can list/get blockchainfactorys from the shared informer's store
	factorLister corelisters.BlockChainFactoryLister
	// assemblyLister can list/get assembly sets from the shared informer's store
	assemblyLister corelisters.AssemblyLister
	// serviceLister can list/get sevices from the shared informer's store
	serviceLister           corelisters.ServiceLister
	defaultTempGeneratorDir string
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
	}
}

func (h *HyperledgerGenerator) Generate(block *v1.BlockChainFactory, path string) error {
	return fmt.Errorf("Hyperledger not yet implemented")
}

func (h *HyperledgerGenerator) hyperledgerConfig(bf *v1.BlockChainFactory) (*api.CryptoConfig, error) {
	allAssemblys, err := h.assemblyLister.Assemblys(bf.Account).List(labels.Everything())
	if err != nil {
		return nil, err
	}

	// Ignore inactive assemblys.
	var peers []*v1.Assembly
	var orderers []*v1.Assembly
	for _, assembly := range allAssemblys {
		if assembly.OwnerID(apihelpers.GetKind(v1.BlockChainFactory{})) == bf.Id {
			if _, ok := assembly.Metadata["rioos_sh_hyperledger_peer"]; ok {
				peers = append(peers, assembly)
			}
			if _, ok := assembly.Metadata["rioos_sh_hyperledger_orderer"]; ok {
				orderers = append(orderers, assembly)
			}
		}
	}

	var peerOrgs []api.OrgSpec
	var orderOrgs []api.OrgSpec
	for _, orderer := range orderers {
		sortName := strings.Split(orderer.Name, "@")[0]
		orderOrgs = append(orderOrgs, api.OrgSpec{
			Name:   sortName,
			Domain: orderer.Name,
			Users:  api.UsersSpec{defaultUserCount},
		})
	}

	for _, peer := range peers {
		sortName := strings.Split(peer.Name, "@")[0]
		peerOrgs = append(peerOrgs, api.OrgSpec{
			Name:   sortName,
			Domain: peer.Name,
			Users:  api.UsersSpec{defaultUserCount},
		})
	}

	config := &api.CryptoConfig{
		OrdererOrgs: orderOrgs,
		PeerOrgs:    peerOrgs,
	}

	return config, nil
}

func (h *HyperledgerGenerator) PreOperation(blockchain *v1.BlockChainFactory, output string) error {
	return fmt.Errorf("Hyperledger PreOperation not yet implemented")
}
func (h *HyperledgerGenerator) PostOperation(blockchain *v1.BlockChainFactory, output string) error {
	return fmt.Errorf("Hyperledger PostOperation not yet implemented")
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

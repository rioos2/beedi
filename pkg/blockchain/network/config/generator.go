/* Copyright (c) 2018 Rio Advancement Inc. */

package configaration

import (
	"fmt"
	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	utildir "gitlab.com/rioos/beedi/pkg/util/dir"
	"path/filepath"
)

type GenManager interface {
	Generate(blockchain *corev1.BlockChainFactory, output string) (string, error)
	PreOperation(blockchain *corev1.BlockChainFactory, output string) error
	PostOperation(blockchain *corev1.BlockChainFactory, output string) error
}

// GeneratorClient is the API client used by the generator
type GeneratorClient interface {
	ConfigGenerate(blockchain *corev1.BlockChainFactory, postOp, preOp bool) (string, error)
}

// configurationGenerator is the API client used by the generator
type configurationGenerator struct {
	aranClient        clientset.Interface
	defaultNetworkDir string
	managers          map[string]GenManager
}

// NewSecretGenerator creates a new NewSecretGenerator.
func NewConfigurationGenerator(
	client clientset.Interface,
	managers map[string]GenManager,
	networkDir string) GeneratorClient {
	return &configurationGenerator{
		aranClient:        client,
		defaultNetworkDir: networkDir,
	}
}

func (sg *configurationGenerator) ConfigGenerate(blockchain *corev1.BlockChainFactory, postOp, preOp bool) (string, error) {
	glog.Infof("Initiate secret generation for blockchain (%s)", blockchain.Name)
	var output string
	var err error
	networkName := blockchain.Metadata[corev1.RioOSBlockChainNetwork]
	confDir := filepath.Join(sg.defaultNetworkDir, networkName, blockchain.Id)
	manager, ok := sg.managers[networkName]
	if !ok {
		return output, fmt.Errorf("Unsupported blockchain (%s) network (%s), supported networks are %v", blockchain.Name, networkName, corev1.BlockchainNetworks)
	}
	if preOp {
		if err := manager.PreOperation(blockchain, confDir); err != nil {
			return output, err
		}
	}
	ok, _ = utildir.IsExist(output)

	if !ok {
		output, err = manager.Generate(blockchain, confDir)
		if err != nil {
			return output, err
		}
	}

	if preOp {
		if err := manager.PostOperation(blockchain, output); err != nil {
			return output, err
		}
	}

	return output, nil
}

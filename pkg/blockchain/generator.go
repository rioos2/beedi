/* Copyright (c) 2018 Rio Advancement Inc. */

package blockchain

import (
	"fmt"
	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	utildir "gitlab.com/rioos/beedi/pkg/util/dir"
	"path/filepath"
)

type GenManager interface {
	Generate(blockchain *corev1.BlockChainFactory, output string) error
	PreOperation(blockchain *corev1.BlockChainFactory, output string) error
	PostOperation(blockchain *corev1.BlockChainFactory, output string) error
}

// GeneratorClient is the API client used by the generator
type GeneratorClient interface {
	SecretGenerate(blockchain *corev1.BlockChainFactory, postOp, preOp bool) (string, error)
}

// SecretGenerator is the API client used by the generator
type secretGenerator struct {
	aranClient              clientset.Interface
	defaultTempGeneratorDir string
	managers                map[string]GenManager
}

// NewSecretGenerator creates a new NewSecretGenerator.
func NewSecretGenerator(
	client clientset.Interface,
	managers map[string]GenManager) GeneratorClient {
	return &secretGenerator{
		aranClient: client,
	}
}

func (sg *secretGenerator) SecretGenerate(blockchain *corev1.BlockChainFactory, postOp, preOp bool) (string, error) {
	glog.Infof("Initiate secret generation for blockchain (%s)", blockchain.Name)
	output := filepath.Join(sg.defaultTempGeneratorDir, blockchain.Id)
	network := blockchain.Metadata[corev1.RioOSBlockChainNetwork]
	manager, ok := sg.managers[network]
	if !ok {
		return output, fmt.Errorf("Unsupported blockchain (%s) network (%s), supported networks are %v", blockchain.Name, network, corev1.BlockchainNetworks)
	}
	if preOp {
		if err := manager.PreOperation(blockchain, output); err != nil {
			return output, err
		}
	}
	ok, _ = utildir.IsExist(output)
	if !ok {
		err := manager.Generate(blockchain, output)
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

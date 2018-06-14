package builder

import (
	// buildapiv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/builder/blockchain"
)

type ChainCoreBuilder interface {
}

// S2IBuilder performs an STI build given the build object
type SmartContract struct {
	aranClient       clientset.Interface
	chaincodebuilder blockchain.ChainCodeBuilder
}

// NewS2IBuilder creates a new newSmartContract instance
func NewSmartContract(
	aranClient clientset.Interface,
	chaincodebuilder blockchain.ChainCodeBuilder) *SmartContract {
	// delegate to internal implementation passing default implementation of builderFactory and validator
	return &SmartContract{
		aranClient: aranClient,
	}
}

// Build executes SmartContract build based on configured builder, SmartContract builder factory
// and SmartContract config validator
func (s *SmartContract) Build() error {
	err := s.chaincodebuilder.Install()
	if err != nil {
		glog.V(4).Infof("Failed to install SmartContract err: %v", err)
	}
	return err
}

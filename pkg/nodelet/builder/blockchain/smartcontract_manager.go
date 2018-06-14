/*
Copyright (c) 2018 Rio Advancement Inc.
*/
package blockchain

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/bucket"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	_ "gitlab.com/rioos/beedi/pkg/nodelet/builder/blockchain/fabric"
)

type ChainCodeBuilder interface {
	Install() error
}

type SmartContract struct {
	bucketManager bucket.Manager
	aranClient    clientset.Interface
}

// NewS2IBuilder creates a new newSmartContract instance
func NewSmartContract(
	aranClient clientset.Interface,
	bucketManager bucket.Manager) *SmartContract {
	// delegate to internal implementation passing default implementation of builderFactory and validator
	return &SmartContract{
		bucketManager: bucketManager,
		aranClient:    aranClient,
	}
}

// Build executes SmartContract build based on configured builder, SmartContract builder factory
// and SmartContract config validator
func (s *SmartContract) Build() error {
	return fmt.Errorf("Not implemented yet")
}

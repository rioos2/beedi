/*
Copyright (c) 2018 Rio Advancement Inc.
*/
package chaincode

import (
	"fmt"
)

func New(name string) *chainCodeTool {
	return &chainCodeTool{name: name}
}

type chainCodeTool struct {
	name string
}

func (c *chainCodeTool) GetName() string {
	return c.name
}

func (c *chainCodeTool) Setup(obj interface{}) error {
	fSetup := obj.(*FabricSetup)

	// Initialization of the Fabric SDK from the previously set properties
	err := fSetup.Initialize()
	if err != nil {
		fmt.Printf("Unable to initialize the Fabric SDK: %v\n", err)
	}

	// Install and instantiate the chaincode
	err = fSetup.InstallAndInstantiateCC()
	if err != nil {
		fmt.Printf("Unable to install and instantiate the chaincode: %v\n", err)
	}

	return nil
}

// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// The AssemblyFactoryExpansion interface allows manually adding extra methods to the AssemblyFactoryInterface.
type AssemblyFactoryExpansion interface {
	// PatchStatus modifies the status of an existing assemblyfactory. It returns the copy
	// of the assemblyfactory that the server returns, or an error.
	PatchStatus(assemblyfactoryName string, data []byte) (*v1.AssemblyFactory, error)
}

// PatchStatus modifies the status of an existing assemblyfactory. It returns the copy of
// the assemblyfactory that the server returns, or an error.
func (c *assemblyfactorys) PatchStatus(assemblyfactoryName string, data []byte) (*v1.AssemblyFactory, error) {
	result := &v1.AssemblyFactory{}
	err := c.client.Patch(types.StrategicMergePatchType).
		Resource("assemblyfactorys").
		Name(assemblyfactoryName).
		SubResource("status").
		Body(data).
		Do().
		Into(result)
	return result, err
}

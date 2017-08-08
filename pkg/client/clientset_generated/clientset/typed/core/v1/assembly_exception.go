// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
)

// The AssemblyExpansion interface allows manually adding extra methods to the AssemblyInterface.
type AssemblyExpansion interface {
	// PatchStatus modifies the status of an existing assembly. It returns the copy
	// of the assembly that the server returns, or an error.
	PatchStatus(assemblyName string, data []byte) (*v1.Assembly, error)
}

// PatchStatus modifies the status of an existing assembly. It returns the copy of
// the assembly that the server returns, or an error.
func (c *assemblys) PatchStatus(assemblyName string, data []byte) (*v1.Assembly, error) {
	result := &v1.Assembly{}
	err := c.client.Patch(types.StrategicMergePatchType).
		Resource("assemblys").
		Name(assemblyName).
		SubResource("status").
		Body(data).
		Do().
		Into(result)
	return result, err
}

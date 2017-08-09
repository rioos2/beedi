/*
Copyright 2016 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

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

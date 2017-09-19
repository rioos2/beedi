// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/scheme"
	policy "k8s.io/api/policy/v1beta1"
	// restclient "gitlab.com/rioos/beedi/pkg/client/rest"
)

// The AssemblyExpansion interface allows manually adding extra methods to the AssemblyInterface.
type AssemblyExpansion interface {
	// PatchStatus modifies the status of an existing assembly. It returns the copy
	// of the assembly that the server returns, or an error.
	PatchStatus(assemblyName string, data []byte) (*v1.Assembly, error)
	Bind(binding *v1.Binding) error
	Evict(eviction *policy.Eviction) error
	// GetLogs(name string, opts *v1.AssemblyLogOptions) *restclient.Request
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

// Bind applies the provided binding to the named assembly in the current namespace (binding.Namespace is ignored).
func (c *assemblys) Bind(binding *v1.Binding) error {
	return c.client.Post().Namespace(c.ns).Resource("assemblys").Name(binding.Name).SubResource("binding").Body(binding).Do().Error()
}

func (c *assemblys) Evict(eviction *policy.Eviction) error {
	return c.client.Post().Namespace(c.ns).Resource("assemblys").Name(eviction.Name).SubResource("eviction").Body(eviction).Do().Error()
}

// // Get constructs a request for getting the logs for a assembly
// func (c *assemblys) GetLogs(name string, opts *v1.AssemblyLogOptions) *restclient.Request {
// 	return c.client.Get().Namespace(c.ns).Name(name).Resource("assemblys").SubResource("log").VersionedParams(opts, scheme.ParameterCodec)
// }

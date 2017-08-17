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

package fake

import (
	"k8s.io/api/core/v1"
	policy "k8s.io/api/policy/v1beta1"
	core "k8s.io/client-go/testing"
)

func (c *FakeAssemblys) PatchStatus(assemblyName string, data []byte) (*v1.Assembly, error) {
	obj, err := c.Fake.Invokes(
		core.NewRootPatchSubresourceAction(assemblysResource, assemblyName, data, "status"), &v1.Assembly{})
	if obj == nil {
		return nil, err
	}

	return obj.(*v1.Assembly), err
}


func (c *FakeAssemblys) Bind(binding *v1.Binding) error {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = podsResource
	action.Subresource = "bindings"
	action.Object = binding

	_, err := c.Fake.Invokes(action, binding)
	return err
}

func (c *FakeAssemblys) Evict(eviction *policy.Eviction) error {
	action := core.CreateActionImpl{}
	action.Verb = "create"
	action.Resource = podsResource
	action.Subresource = "eviction"
	action.Object = eviction

	_, err := c.Fake.Invokes(action, eviction)
	return err
}

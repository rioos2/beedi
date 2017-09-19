// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	v1alpha1 "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/typed/rbac/v1alpha1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeRbacV1alpha1 struct {
	*testing.Fake
}

func (c *FakeRbacV1alpha1) ClusterRoles() v1alpha1.ClusterRoleInterface {
	return &FakeClusterRoles{c}
}

func (c *FakeRbacV1alpha1) ClusterRoleBindings() v1alpha1.ClusterRoleBindingInterface {
	return &FakeClusterRoleBindings{c}
}

func (c *FakeRbacV1alpha1) Roles(namespace string) v1alpha1.RoleInterface {
	return &FakeRoles{c, namespace}
}

func (c *FakeRbacV1alpha1) RoleBindings(namespace string) v1alpha1.RoleBindingInterface {
	return &FakeRoleBindings{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeRbacV1alpha1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}

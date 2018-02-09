// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/rbac/v1beta1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

type FakeRbacV1beta1 struct {
	*testing.Fake
}

func (c *FakeRbacV1beta1) ClusterRoles() v1beta1.ClusterRoleInterface {
	return &FakeClusterRoles{c}
}

func (c *FakeRbacV1beta1) ClusterRoleBindings() v1beta1.ClusterRoleBindingInterface {
	return &FakeClusterRoleBindings{c}
}

func (c *FakeRbacV1beta1) Roles(namespace string) v1beta1.RoleInterface {
	return &FakeRoles{c, namespace}
}

func (c *FakeRbacV1beta1) RoleBindings(namespace string) v1beta1.RoleBindingInterface {
	return &FakeRoleBindings{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeRbacV1beta1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}

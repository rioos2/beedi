// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	internalversion "gitlab.com/rioos/beedi/pkg/client/clientset_generated/internalclientset/typed/rbac/internalversion"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeRbac struct {
	*testing.Fake
}

func (c *FakeRbac) ClusterRoles() internalversion.ClusterRoleInterface {
	return &FakeClusterRoles{c}
}

func (c *FakeRbac) ClusterRoleBindings() internalversion.ClusterRoleBindingInterface {
	return &FakeClusterRoleBindings{c}
}

func (c *FakeRbac) Roles(namespace string) internalversion.RoleInterface {
	return &FakeRoles{c, namespace}
}

func (c *FakeRbac) RoleBindings(namespace string) internalversion.RoleBindingInterface {
	return &FakeRoleBindings{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeRbac) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}

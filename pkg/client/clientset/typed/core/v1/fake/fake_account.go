// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeAccounts implements AccountInterface
type FakeAccounts struct {
	Fake *FakeCoreV1
}

var accountsResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "accounts"}

var accountsKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Account"}

func (c *FakeAccounts) Create(account *v1.Account) (result *v1.Account, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(accountsResource, account), &v1.Account{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Account), err
}

func (c *FakeAccounts) Update(account *v1.Account) (result *v1.Account, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(accountsResource, account), &v1.Account{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Account), err
}

func (c *FakeAccounts) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(accountsResource, name), &v1.Account{})
	return err
}

func (c *FakeAccounts) Get(name string, options meta_v1.GetOptions) (result *v1.Account, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(accountsResource, name), &v1.Account{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Account), err
}

func (c *FakeAccounts) Authenticate(account *v1.Account) (*v1.Account, error) {
	accountsResource.Resource = "authenticate"

	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(accountsResource, account), &v1.Account{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Account), err
}

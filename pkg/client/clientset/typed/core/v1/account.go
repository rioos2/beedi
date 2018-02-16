// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	// "github.com/golang/glog"
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// AccountsGetter has a method to return a AccountInterface.
// A group's client should implement this interface.
type AccountsGetter interface {
	Accounts() AccountInterface
}

// AccountInterface has methods to work with Account resources.
type AccountInterface interface {
	Create(*v1.Account) (*v1.Account, error)
	Update(*v1.Account) (*v1.Account, error)
	Delete(name string, options *metav1.DeleteOptions) error
	Get(name string, options metav1.GetOptions) (*v1.Account, error)
	Authenticate(*v1.Account) (*v1.Account, error)
	// List(opts metav1.ListOptions) (*v1.AccountList, error)
}

// Accounts implements AccountInterface
type Accounts struct {
	client rest.Interface
	ns     string
}

// newAccounts returns a Accounts
func newAccounts(c *CoreV1Client) *Accounts {
	return &Accounts{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a Account and creates it.  Returns the server's representation of the Account, and an error, if there is any.
func (c *Accounts) Create(Account *v1.Account) (result *v1.Account, err error) {
	result = &v1.Account{}
	err = c.client.Post().
		Resource("accounts").
		Body(Account).
		Do().
		Into(result)
	return
}

// Update takes the representation of a Account and updates it. Returns the server's representation of the Account, and an error, if there is any.
func (c *Accounts) Update(Account *v1.Account) (result *v1.Account, err error) {
	result = &v1.Account{}
	err = c.client.Put().
		Resource("accounts").
		Name(Account.Id).
		Body(Account).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *Accounts) UpdateStatus(Account *v1.Account) (result *v1.Account, err error) {
	result = &v1.Account{}
	err = c.client.Put().
		Resource("accounts").
		Name(Account.Id).
		SubResource("status").
		Body(Account).
		Do().
		Into(result)
	return
}

// Delete takes name of the Account and deletes it. Returns an error if one occurs.
func (c *Accounts) Delete(name string, options *metav1.DeleteOptions) error {
	return c.client.Delete().
		Resource("accounts").
		Name(name).
		Body(options).
		Do().
		Error()
}

// Get takes name of the Account, and returns the corresponding Account object, and an error if there is any.
func (c *Accounts) Get(name string, options metav1.GetOptions) (result *v1.Account, err error) {
	result = &v1.Account{}
	err = c.client.Get().
		Resource("accounts").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// authenticate the account is valid or not
func (c *Accounts) Authenticate(Account *v1.Account) (result *v1.Account, err error) {
	result = &v1.Account{}
	err = c.client.Post().
		Resource("authenticate").
		Body(Account).
		Do().
		Into(result)
	return
}

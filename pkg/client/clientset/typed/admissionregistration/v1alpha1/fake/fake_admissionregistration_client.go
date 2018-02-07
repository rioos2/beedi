// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1alpha1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/admissionregistration/v1alpha1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

type FakeAdmissionregistrationV1alpha1 struct {
	*testing.Fake
}

func (c *FakeAdmissionregistrationV1alpha1) ExternalAdmissionHookConfigurations() v1alpha1.ExternalAdmissionHookConfigurationInterface {
	return &FakeExternalAdmissionHookConfigurations{c}
}

func (c *FakeAdmissionregistrationV1alpha1) InitializerConfigurations() v1alpha1.InitializerConfigurationInterface {
	return &FakeInitializerConfigurations{c}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeAdmissionregistrationV1alpha1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}

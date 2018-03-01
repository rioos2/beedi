package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

type FakeBuildV1 struct {
	*testing.Fake
}

func (c *FakeBuildV1) Builds() v1.BuildInterface {
	return &FakeBuilds{c, ""}
}

func (c *FakeBuildV1) BuildConfigs() v1.BuildConfigInterface {
	return &FakeBuildConfigs{c, ""}
}

func (c *FakeBuildV1) ImageStreams(namespace string) v1.ImageStreamInterface {
	return &FakeImageStreams{c, namespace}
}

func (c *FakeBuildV1) ImageStreamTags(namespace string) v1.ImageStreamTagInterface {
	return &FakeImageStreamTags{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeBuildV1) RESTClient() restclient.Interface {
	var ret *restclient.RESTClient
	return ret
}

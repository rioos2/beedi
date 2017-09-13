/* Copyright (c) 2017 The RioCorp. */

package nodelet

import (
	"k8s.io/api/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	kubecontainer "gitlab.com/rioos/beedi/pkg/nodelet/container/container"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network"
)

// This just exports required functions from nodelet proper, for use by network
// plugins.
// TODO(#35457): get rid of this backchannel to the nodelet. The scope of
// the back channel is restricted to host-ports/testing, and restricted
// to kubenet. No other network plugin wrapper needs it. Other plugins
// only require a way to access namespace information, which they can do
// directly through the methods implemented by criNetworkHost.
type networkHost struct {
	nodelet *Nodelet
}

func (nh *networkHost) GetPodByName(name, namespace string) (*v1.Pod, bool) {
	return nh.nodelet.GetPodByName(name, namespace)
}

func (nh *networkHost) GetKubeClient() clientset.Interface {
	return nh.nodelet.kubeClient
}

func (nh *networkHost) GetRuntime() kubecontainer.Runtime {
	return nh.nodelet.GetRuntime()
}

func (nh *networkHost) SupportsLegacyFeatures() bool {
	return true
}

// criNetworkHost implements the part of network.Host required by the
// cri (NamespaceGetter). It leechs off networkHost for all other
// methods, because networkHost is slated for deletion.
type criNetworkHost struct {
	*networkHost
	// criNetworkHost currently support legacy features. Hence no need to support PortMappingGetter
	*network.NoopPortMappingGetter
}

// GetNetNS returns the network namespace of the given containerID.
// This method satisfies the network.NamespaceGetter interface for
// networkHost. It's only meant to be used from network plugins
// that are directly invoked by the nodelet (aka: legacy, pre-cri).
// Any network plugin invoked by a cri must implement NamespaceGetter
// to talk directly to the runtime instead.
func (c *criNetworkHost) GetNetNS(containerID string) (string, error) {
	return c.nodelet.GetRuntime().GetNetNS(kubecontainer.ContainerID{Type: "", ID: containerID})
}

// noOpLegacyHost implements the network.LegacyHost interface for the remote
// runtime shim by just returning empties. It doesn't support legacy features
// like host port and bandwidth shaping.
type NoOpLegacyHost struct{}

func (n *NoOpLegacyHost) GetPodByName(namespace, name string) (*v1.Pod, bool) {
	return nil, true
}

func (n *NoOpLegacyHost) GetKubeClient() clientset.Interface {
	return nil
}

func (n *NoOpLegacyHost) GetRuntime() kubecontainer.Runtime {
	return nil
}

func (nh *NoOpLegacyHost) SupportsLegacyFeatures() bool {
	return false
}

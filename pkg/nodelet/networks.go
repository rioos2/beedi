/* Copyright (c) 2018 Rio Advancement Inc. */

package nodelet

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

// This just exports required functions from nodelet proper, for use by network
// plugins.
// TODO(#35457): get rid of this backchannel to the nodelet. The scope of
// the back channel is restricted to host-ports/testing, and restricted
// to rionet. No other network plugin wrapper needs it. Other plugins
// only require a way to access namespace information, which they can do
// directly through the methods implemented by criNetworkHost.
type networkHost struct {
	nodelet *Nodelet
}

func (nh *networkHost) GetAssemblyByName(name, namespace string) (*v1.Assembly, bool) {
	return nh.nodelet.GetAssemblyByName(name, namespace)
}

func (nh *networkHost) GetAranClient() clientset.Interface {
	return nh.nodelet.aranClient
}

func (nh *networkHost) GetRuntime() riocontainer.Containers {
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
	// TODO: not yet implemented in dockershim
	// return c.nodelet.GetRuntime().GetNetNS(riocontainer.ContainerID{Type: "", ID: containerID})
	return "", fmt.Errorf("not supported")
}

// noOpLegacyHost implements the network.LegacyHost interface for the remote
// runtime shim by just returning empties. It doesn't support legacy features
// like host port and bandwidth shaping.
type NoOpLegacyHost struct{}

func (n *NoOpLegacyHost) GetAssemblyByName(namespace, name string) (*v1.Assembly, bool) {
	return nil, true
}

func (n *NoOpLegacyHost) GetAranClient() clientset.Interface {
	return nil
}

func (n *NoOpLegacyHost) GetRuntime() riocontainer.Containers {
	return nil
}

func (nh *NoOpLegacyHost) SupportsLegacyFeatures() bool {
	return false
}

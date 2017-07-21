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

package oned

import (
	"errors"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"

	"github.com/megamsys/opennebula-go/api"
)


type Nodes struct {
	compute *api.Rpc
}

// Instances returns an implementation of Instances for OpenStack.
func (on *Opennebula) Nodes() (cloudprovider.Nodes, bool) {
	glog.V(4).Info("openstack.Instances() called")

	err := on.NewCompute(&Config{})
	if err != nil {
		return nil, false
	}

	glog.V(1).Info("Claiming to support Instances")

	return &Nodes{on.client}, true
}

// func (i *Instances) List(name_filter string) ([]types.NodeName, error) {
// 	glog.V(4).Infof("openstack List(%v) called", name_filter)
//
// 	opts := servers.ListOpts{
// 		Name:   name_filter,
// 		Status: "ACTIVE",
// 	}
// 	pager := servers.List(i.compute, opts)
//
// 	ret := make([]types.NodeName, 0)
// 	err := pager.EachPage(func(page pagination.Page) (bool, error) {
// 		sList, err := servers.ExtractServers(page)
// 		if err != nil {
// 			return false, err
// 		}
// 		for i := range sList {
// 			ret = append(ret, mapServerToNodeName(&sList[i]))
// 		}
// 		return true, nil
// 	})
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	glog.V(3).Infof("Found %v instances matching %v: %v",
// 		len(ret), name_filter, ret)
//
// 	return ret, nil
// }

// Implementation of Instances.CurrentNodeName
// Note this is *not* necessarily the same as hostname.
func (i *Nodes) CurrentNodeName(hostname string) (types.NodeName, error) {
	md, err := getMetadata()
	if err != nil {
		return "", err
	}
	return types.NodeName(md.Name), nil
}

// func (i *Instances) AddSSHKeyToAllInstances(user string, keyData []byte) error {
// 	return errors.New("unimplemented")
// }

func (i *Nodes) NodeAddresses(name types.NodeName) ([]v1.NodeAddress, error) {
	glog.V(4).Infof("NodeAddresses(%v) called", name)

	// addrs, err := getAddressesByName(i.compute, name)
	// if err != nil {
	// 	return nil, err
	// }
  addrs := []v1.NodeAddress{}
	glog.V(4).Infof("NodeAddresses(%v) => %v", name, addrs)
	return addrs, nil
}

// NodeAddressesByProviderID returns the node addresses of an instances with the specified unique providerID
// This method will not be called from the node that is requesting this ID. i.e. metadata service
// and other local methods cannot be used here
func (i *Nodes) NodeAddressesByProviderID(providerID string) ([]v1.NodeAddress, error) {
	return []v1.NodeAddress{}, errors.New("unimplemented")
}

// ExternalID returns the cloud provider ID of the specified instance (deprecated).
func (i *Nodes) ExternalID(name types.NodeName) (string, error) {
	// srv, err := getServerByName(i.compute, name)
	// if err != nil {
	// 	if err == ErrNotFound {
	// 		return "", cloudprovider.NodeNotFound
	// 	}
	// 	return "", err
	// }
	return "srv.ID", nil
}

// InstanceID returns the kubelet's cloud provider ID.
func (on *Opennebula) NodeServerID() (string, error) {
	return "", nil
}


// NodeServerID returns the cloud provider ID of the specified Node.
func (i *Nodes) NodeServerID(name types.NodeName) (string, error) {
	// srv, err := getServerByName(i.compute, name)
	// if err != nil {
	// 	return "", err
	// }
	// In the future it is possible to also return an endpoint as:
	// <endpoint>/<instanceid>
	return "/" + "srv.ID", nil
}

// InstanceTypeByProviderID returns the cloudprovider instance type of the node with the specified unique providerID
// This method will not be called from the node that is requesting this ID. i.e. metadata service
// and other local methods cannot be used here
func (i *Nodes) InstanceTypeByProviderID(providerID string) (string, error) {
	return "", errors.New("unimplemented")
}

// InstanceType returns the type of the specified instance.
func (i *Nodes) InstanceType(name types.NodeName) (string, error) {
	return "", nil
}

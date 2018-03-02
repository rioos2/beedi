/* Copyright (c) 2018 Rio Advancement Inc. */

package storagehandshake

import (
	"fmt"
	dockertypes "github.com/docker/docker/api/types"
	dockernetwork "github.com/docker/docker/api/types/network"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	"gitlab.com/rioos/beedi/pkg/util"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	errors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	"net"
)

func (v *StorageHandshakeManager) listDockerNetwork() ([]dockertypes.NetworkResource, error) {
	nets, err := v.dockerClient.ListNetwork(dockertypes.NetworkListOptions{})
	if err != nil {
		glog.Infof("error while get docker network :  %v", err)
		return nets, err
	}
	return nets, nil
}

func (v *StorageHandshakeManager) createDockerNetwork(name string, nc dockertypes.NetworkCreate) (string, error) {
	resp, err := v.dockerClient.CreateNetwork(name, nc)
	if err != nil {
		glog.Infof("error while creating docker network (%s) :  %v", name, err)
		return "", err
	}

	return resp.ID, nil
}

func (ctrl *StorageHandshakeManager) isNetworkExist(netSrc []dockertypes.NetworkResource, name string) bool {
	for _, nsrc := range netSrc {
		if nsrc.Name == name {
			return true
		}
	}
	return false
}

func (ctrl *StorageHandshakeManager) dockerNetworksCreate(node *v1.Node, dc *dcv1.Datacenter) error {
	var needToProceed *bool
	brgName := make(map[string]string, 0)
	var gatewayIP string
	allErrs := []error{}
	allIPsInNode := make(map[string][]net.IP, 0)
	for _, cond := range node.Status.Conditions {
		if cond.Type == v1.NodeDockerNetworkReady && cond.Status == v1.ConditionFalse {
			ok := true
			needToProceed = &ok
			break
		}
	}
	if needToProceed != nil {
		glog.V(4).Infof("node network already created (%s) ", node.Name)
		return nil
	}

	netSrcs, err := ctrl.listDockerNetwork()
	if err != nil {
		return err
	}
	if allIPsInNode, err = nodelet.AllLocalIPsWithoutLoopback(); err != nil {
		return fmt.Errorf("Node doesn't have bridge with IPs %s", err)
	}
	networks, bridges, err := ctrl.creatableNetworkBridges(node, dc)
	if err != nil {
		return err
	}
	if len(networks) == 0 || len(bridges) == 0 {
		return fmt.Errorf("doesn't have node supported network bridges")
	}
	for i, network := range networks {
		brName := bridges[i].Name
		IPs := allIPsInNode[brName]
		if IPs != nil {
			for _, IP := range IPs {
				IPtype := util.FindNetworkType(IP)
				if IPtype == network.NetworkType {
					gatewayIP = IP.String()
					break
				}
			}
		} else {
			allErrs = append(allErrs, fmt.Errorf("Bridge doesn't have any IPaddress %s", IPs))
			continue
		}
		if ctrl.isNetworkExist(netSrcs, brName) {
			glog.Infof("docker network (%s) already exist ", brName)
			continue
		}
		brgName[nv1.DockerNetworkBridgeName] = brName
		nc := dockertypes.NetworkCreate{
			CheckDuplicate: true,
			Driver:         "bridge",
			Internal:       false,
			EnableIPv6:     false,
			Options:        brgName,
			Labels:         map[string]string{},
			IPAM: &dockernetwork.IPAM{
				Config: []dockernetwork.IPAMConfig{
					{
						Subnet:     network.SubnetIP,
						Gateway:    gatewayIP,
						AuxAddress: map[string]string{},
					},
				},
			},
		}
		name, err := ctrl.createDockerNetwork(brName, nc)
		if err != nil {
			glog.V(4).Infof("error : %v", err)
		}
		glog.Infof("network successfully created with bridge name (%s)", name)
	}
	return errors.NewAggregate(allErrs)
}

func (v *StorageHandshakeManager) creatableNetworkBridges(node *v1.Node, dm *dcv1.Datacenter) ([]*nv1.Network, []*v1.Bridge, error) {
	networks := make([]*nv1.Network, 0)
	bridges := make([]*v1.Bridge, 0)
	nodeBridges := node.GetBrides()

	netList, err := v.ensureNetworks(dm.Networks)
	if err != nil {
		return networks, bridges, err
	}
	for _, dn := range netList {
		if brs := networkVerify(nodeBridges, dn.NetworkType); len(brs) > 0 {
			for _, br := range brs {
				if dn.BridgeHostsMap[node.Id] == br.Name {
					networks = append(networks, dn)
					bridges = append(bridges, &br)
				}
			}
		}
	}

	return networks, bridges, nil
}

func networkVerify(bridges []v1.Bridge, nettype string) []v1.Bridge {
	brs := make([]v1.Bridge, 0)
	for _, br := range bridges {
		if slice.ContainsString(br.NetworkTypes, nettype) {
			brs = append(brs, br)
		}
	}
	return brs
}

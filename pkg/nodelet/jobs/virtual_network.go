/* Copyright (c) 2018 Rio Advancement Inc. */

package jobs

import (
	"fmt"
	// "strconv"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	"gitlab.com/rioos/beedi/pkg/nodelet/bridge"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/portallocator"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
)

const (
	defaultBridge = "riocorp.io/linux"
)

type vnetAllocator struct {
	nodeID          string
	apiclient       clientset.Interface
	assemblyVnetMgr vnet.AssemblyNetworkManager
	bridgeMgr       *bridge.BridgeManager
}

func NewVirtualNetworkAllocator(apiclient clientset.Interface, nodeID string, bridgeMgr *bridge.BridgeManager) VnetManager {
	return &vnetAllocator{
		nodeID:          nodeID,
		apiclient:       apiclient,
		bridgeMgr:       bridgeMgr,
		assemblyVnetMgr: vnet.NewAssemblyNetworkManager(apiclient),
	}
}

type VnetManager interface {
	SetNodeID(id string)
	AddVirtualNetworkInAssembly(assembly *v1.Assembly) ([]rioruntime.Network, error)
	AddVirtualNetworkInService(service *v1.Service) error
	RemoveNetworks(networks []rioruntime.Network) error
}

func (va *vnetAllocator) SetNodeID(id string) {
	va.nodeID = id
}

func (va *vnetAllocator) AddVirtualNetworkInAssembly(assembly *v1.Assembly) ([]rioruntime.Network, error) {
	glog.Infof("add new virtual network to instance %s/%s ", assembly.Namespace, assembly.Name)
	networkMaps := make([]rioruntime.Network, 0)
	bridges, err := va.getBridges()
	if err != nil {
		return networkMaps, err
	}
	bridges = nodelet.SetNetworkTypes(bridges)
	vn := vnet.NewVirtualNetwork(assembly.Region(), va.nodeID, bridges, va.apiclient)
	if err := vn.Get(); err != nil {
		return networkMaps, err
	}
	cond := &v1.AssemblyCondition{
		ConditionType: v1.BluePrintReady,
	}
	netMappping, err := vnet.ConvertToAssemblyNetworkMapping(vn, assembly)
	if len(netMappping.NetworkMappings) <= 0 {
		cond.Status = v1.ConditionFalse
		err = va.updateAssemblyStatus(assembly, cond)
		return networkMaps, fmt.Errorf("no network is available for assembly (%s) ", assembly.Id)
	} else {
		erro := va.updateAssemblyStatus(assembly, cond)
		if erro != nil {
			return networkMaps, err
		}
	}
	cond.ConditionType = v1.NetworkBridgeReady
	if err != nil {
		cond.Status = v1.ConditionFalse
		_ = va.updateAssemblyStatus(assembly, cond)
		return networkMaps, err
	} else {
		erro := va.updateAssemblyStatus(assembly, cond)
		if erro != nil {
			return networkMaps, err
		}
	}
	err = va.assemblyVnetMgr.MatchAndAdd(netMappping, assembly)

	if err != nil {
		return networkMaps, err
	}
	networkMaps = netMappping.NetworkMap()

	return networkMaps, nil
}

func (va *vnetAllocator) updateAssemblyStatus(assembly *v1.Assembly, cond *v1.AssemblyCondition) error {
	if cond != nil {
		assembly.RemoveOldCondition(cond.ConditionType)
		assembly.Status.Conditions = append(assembly.Status.Conditions, *cond)
	}
	_, err := va.apiclient.CoreV1().Assemblys().UpdateStatus(assembly)
	return err
}

func (va *vnetAllocator) AddVirtualNetworkInService(service *v1.Service) error {
	return fmt.Errorf("not yet implemented")
}

func (va *vnetAllocator) RemoveNetworks(networks []rioruntime.Network) error {
	return va.assemblyVnetMgr.MatchAndRemove(networks)
}

func (va *vnetAllocator) getBridges() ([]v1.Bridge, error) {
	brPlugin, err := va.bridgeMgr.GetProvisionablePluginByName(defaultBridge)
	if err != nil {
		return nil, err
	}
	return brPlugin.NewBridgeGetter().GetBridges()
}

type PortManager interface {
	GetNewVNCPort() (int, error)
}

type portAllocator struct {
	hostIP      string
	vncProtocal string
	apiclient   clientset.Interface
	portRange   utilnet.PortRange
	alloc       *portallocator.PortAllocator
}

func NewPortAllocator(prange utilnet.PortRange, apiclient clientset.Interface) PortManager {
	return &portAllocator{
		apiclient: apiclient,
		portRange: prange,
		alloc:     portallocator.NewPortAllocator(prange),
	}
}

func (pa *portAllocator) GetNewVNCPort() (int, error) {
	return pa.alloc.AllocateNext()
}

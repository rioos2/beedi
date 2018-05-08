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
	riostatus "gitlab.com/rioos/beedi/pkg/nodelet/status"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	"gitlab.com/rioos/beedi/pkg/registry/core/service/portallocator"
	utilnet "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/net"
)

const (
	defaultBridge = "rioos_sh/linux"
)

type vnetAllocator struct {
	nodeID          string
	apiclient       clientset.Interface
	assemblyVnetMgr vnet.AssemblyNetworkManager
	bridgeMgr       *bridge.BridgeManager
	statusManager   riostatus.Manager
}

func NewVirtualNetworkAllocator(apiclient clientset.Interface, nodeID string, bridgeMgr *bridge.BridgeManager, statusManager riostatus.Manager) VnetManager {
	return &vnetAllocator{
		nodeID:          nodeID,
		apiclient:       apiclient,
		statusManager:   statusManager,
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
		ConditionType: v1.NetworkBridgeReady,
	}

	netMappping, err := vnet.ConvertToAssemblyNetworkMapping(vn, assembly)
	if err != nil {
		cond.Status = v1.ConditionFalse
		cond.Message = err.Error()
		va.updateAssemblyStatus(assembly, cond)
		return networkMaps, err
	} else {
		cond.Status = v1.ConditionTrue
		networkMaps = netMappping.NetworkMap()
	}

	va.updateAssemblyStatus(assembly, cond)
	err = va.assemblyVnetMgr.MatchAndAdd(netMappping, assembly)
	return networkMaps, err
}

func (va *vnetAllocator) updateAssemblyStatus(assembly *v1.Assembly, cond *v1.AssemblyCondition) {
	if cond != nil {
		assembly.Status.UpdateAssemblyCondition(cond)
	}
	va.statusManager.SetAssemblyStatus(assembly, assembly.Status)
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
	RangeSize() int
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

func (pa *portAllocator) RangeSize() int {
	return pa.portRange.Size
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package assembly

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet"
	events "gitlab.com/rioos/beedi/pkg/nodelet/events"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"

	"net"
	"strconv"
)

const (
	maxPortRetry  = 5
	defaultBridge = "rioos_sh/linux"
)

func (aj *AssemblyJob) updateNetwork(assembly *v1.Assembly) ([]rioruntime.Network, error) {
	if len(assembly.Spec.Endpoints.Subsets.Addresses) > 0 {
		return aj.assemblyToNetworkMap(assembly)
	}
	networkMap := make([]rioruntime.Network, 0)
	cond := &v1.AssemblyCondition{
		ConditionType: v1.NetworkAddressReady,
	}
	networks, err := aj.vnetMgr.AddVirtualNetworkInAssembly(assembly)
	if err != nil {
		//handle error
		cond.Status = v1.ConditionFalse
		cond.Reason = v1.NetworkFullReason
		cond.Message = fmt.Sprintf("No IPs available for the %s. Hence rescheduling to a different node. err: (%v)", assembly.ProvisionerType(assembly.Metadata[v1.RioOSPlanName]), err)
		glog.V(4).Infof("Cannot add network to assembly (%s) Virtlet : %v", assembly.Name, err)
	} else {
		cond.Status = v1.ConditionTrue
		cond.Reason = v1.NetworkReady
		cond.Message = "Network IPs available."
		glog.V(4).Infof("Network successfully updated for assembly (%s)", assembly.Name)
		networkMap = networks
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("Failed to update assembly %s network address %s : %v", assembly.Name, err)
		}
		aj.eventRecorder.Eventf(assembly, nil, v1.EventTypeNormal, events.AddNewNetwork, "An ipaddress %s added for digital cloud %s", networkMap[0].IP, assembly.Name)
	}
	aj.updateAssemblyStatus(assembly, cond)

	return networkMap, err
}

func (aj *AssemblyJob) removeNetworks(assembly *v1.Assembly, networks []rioruntime.Network) error {
	if assembly.IsConditionTrue(v1.NetworkAddressReady) && !assembly.IsConditionTrue(v1.NetworkAddressRemove) {
		cond := &v1.AssemblyCondition{
			ConditionType: v1.NetworkAddressRemove,
			Status:        v1.ConditionTrue,
		}
		err := aj.vnetMgr.RemoveNetworks(networks)
		if err != nil {
			cond.Message = err.Error()
		} else {
			cond.Status = v1.ConditionTrue
		}
		//TODO: network endpoints record remove
		// removeEndpoints()
		aj.updateAssemblyStatus(assembly, cond)
		return err
	}
	return nil
}

func (aj *AssemblyJob) removeEndpoints(id string) error {
	return aj.aranClient.CoreV1().Endpoints("").Delete(id, &metav1.DeleteOptions{})
}

func (aj *AssemblyJob) setNewVNCPortInAssembly(assembly *v1.Assembly) error {
	glog.V(4).Infof("Allocate newvnc port for assembly (%s) ", assembly.Name)

	var port int
	var err error
	if assembly.Metadata == nil {
		assembly.Metadata = map[string]string{}
	}
	if vport, found := assembly.Metadata[v1.RioosMachineVNCPort]; found && vport != "" {
		return nil
	}
	for i := 0; i < aj.portMgr.RangeSize(); i++ {
		if port, err = aj.portMgr.GetNewVNCPort(); err == nil {
			if port != 0 && !aj.checkIsLivePort(port) {
				break
			}
			glog.V(4).Infof("Port already inprogress assembly (%s/%d) ", assembly.Name, port)
			continue
		} else {
			glog.V(4).Infof("Cannot add new vnc port to assembly (%s) Virtlet : %v", assembly.Name, err)
		}
	}
	if port == 0 {
		err = fmt.Errorf("Maximum retry exceeds for fetching vnc port ")
		return err
	}

	assembly.Metadata[v1.RioosMachineVNCPort] = strconv.Itoa(port)
	assembly.Metadata[v1.RioosMachineVNCProtocal] = defaultVncProtocal
	assembly.Metadata[v1.RioosMachineVNCHost] = aj.nodeIP

	if err = aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("Failed to update assembly %s  VNC port %d : %v", assembly.Name, port, err)
	}
	return nil
}

func (aj *AssemblyJob) checkIsLivePort(port int) bool {
	conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%v", port))
	if err != nil {
		return false
	} else {
		defer conn.Close()
	}
	return true
}

func (aj *AssemblyJob) assemblyToNetworkMap(assembly *v1.Assembly) ([]rioruntime.Network, error) {
	networkLabels := make([]rioruntime.Network, 0)
	bridges, err := aj.getBridges()
	if err != nil {
		return networkLabels, err
	}
	bridges = nodelet.SetNetworkTypes(bridges)
	vn := vnet.NewVirtualNetwork(assembly.Region(), aj.nodeID, bridges, aj.aranClient)
	if err := vn.Get(); err != nil {
		return networkLabels, err
	}

	netMappping, err := vn.ConvertToEndpointNetworkMapping(assembly)
	if err != nil {
		return networkLabels, err
	}
	networkLabels = netMappping.NetworkMap()
	return networkLabels, nil
}

func (va *AssemblyJob) getBridges() ([]v1.Bridge, error) {
	brPlugin, err := va.bridgeMgr.GetProvisionablePluginByName(defaultBridge)
	if err != nil {
		return nil, err
	}
	return brPlugin.NewBridgeGetter().GetBridges()
}

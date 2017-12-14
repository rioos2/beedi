/* Copyright (c) 2017 RioCorp Inc. */

package assembly

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"strconv"
	// "gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	"github.com/golang/glog"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
)

func (aj *AssemblyJob) addNewNetwork(assembly *v1.Assembly) ([]rioruntime.Network, error) {

	networkMap := make([]rioruntime.Network, 0)

	if networks, err := aj.vnetMgr.AddVirtualNetworkInAssembly(assembly); err != nil {
		//handle error
		glog.V(4).Infof("cannot add network to assembly (%s) Virtlet : %v", assembly.Name, err)
		return networkMap, err
	} else {
		networkMap = networks
	}

	if err := aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("failed to update assembly %s network address %s : %v", assembly.Name, err)
	}
	return networkMap, nil
}

func (aj *AssemblyJob) setNewVNCPortInAssembly(assembly *v1.Assembly) error {
	if port, found := assembly.ObjectMeta.Labels[v1.RioosMachineVNCPort]; found && port != "" {
		return nil
	}

	port, err := aj.portMgr.GetNewVNCPort()
	if err != nil {
		glog.V(4).Infof("cannot add new vnc port to assembly (%s) Virtlet : %v", assembly.Name, err)
		return err
	}

	// if assembly.Selector == nil {
	// 	assembly.Selector = []string{}
	// }
	//
	// 	assembly.Selector = append(assembly.Selector, "vncport:"+strconv.Itoa(port))
	// 	assembly.Selector = append(assembly.Selector, "vnchost:"+aj.nodeIP)

	assembly.Metadata[v1.RioosMachineVNCPort] = strconv.Itoa(port)
	assembly.Metadata[v1.RioosMachineVNCProtocal] = defaultVncProtocal
	assembly.Metadata[v1.RioosMachineVNCHost] = aj.nodeIP

	if err := aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("failed to update assembly %s  VNC port %d : %v", assembly.Name, port, err)
	}
	return nil
}

func (aj *AssemblyJob) assemblyToNetworkMap(assembly *v1.Assembly) ([]rioruntime.Network, error) {
	networkLabels := make([]rioruntime.Network, 0)
	vn := vnet.NewVirtualNetwork(assembly.Region(), aj.nodeID, aj.aranClient)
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

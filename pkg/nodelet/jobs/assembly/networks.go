/* Copyright (c) 2017 RioCorp Inc. */

package assembly

import (
		"strconv"
		"gitlab.com/rioos/beedi/pkg/apis/core/v1"
		// "gitlab.com/rioos/beedi/pkg/nodelet/jobs"
		"github.com/golang/glog"
)

func (aj *AssemblyJob) addNewNetwork(assembly *v1.Assembly) (map[string]string, error) {
	netLabels := map[string]string{}
	if labels, err := aj.vnetMgr.AddVirtualNetworkInAssembly(assembly); err != nil {
		//handle error
		return netLabels, err
		glog.V(4).Infof("cannot add network to assembly (%s) Virtlet : %v", assembly.Name, err)
	} else {
		netLabels = labels
	}

	if err := aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("failed to update assembly %s network address %s : %v", assembly.Name, err)
	}
	return netLabels, nil
}



func (aj *AssemblyJob) setNewVNCPortInAssembly(assembly *v1.Assembly) error {
	if assembly.Endpoints.Subsets.EndpointPorts == nil {
		assembly.Endpoints.Subsets.EndpointPorts = []v1.EndpointPort{}
	}

	for _, port := range assembly.Endpoints.Subsets.EndpointPorts {
		if port.Name ==  v1.RioosMachineVNCPort && port.Port != "" {
			return nil
		}
	}

	port, err := aj.portMgr.GetNewVNCPort()
	if err != nil {
		glog.V(4).Infof("cannot add new vnc port to assembly (%s) Virtlet : %v", assembly.Name, err)
		return err
	}

	vncport := v1.EndpointPort{
		Name:     v1.RioosMachineVNCPort,
		Protocol: defaultVncProtocal,
		Port:     strconv.Itoa(port),
	}

	assembly.Endpoints.Subsets.EndpointPorts = append(assembly.Endpoints.Subsets.EndpointPorts, vncport)
	if err := aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("failed to update assembly %s  VNC port %d : %v", assembly.Name,port, err)
	}
	return nil
}

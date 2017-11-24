/* Copyright (c) 2017 RioCorp Inc. */

package assembly

import (
		"strconv"
		"gitlab.com/rioos/beedi/pkg/apis/core/v1"
		"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
		"github.com/golang/glog"
)

func (aj *AssemblyJob) addNewNetwork(assembly *v1.Assembly) error {
	if err := jobs.AddVirtualNetworkInAssembly(assembly, aj.aranClient); err != nil {
		//handle error
		return err
		glog.V(4).Infof("cannot add network to assembly (%s) Virtlet : %v", assembly.Name, err)
	}
	return nil
}

func (aj *AssemblyJob) setNewVNCPortInAssembly(assembly *v1.Assembly) error {
	port, err := aj.portMgr.GetNewVNCPort()
	if err != nil {
		glog.V(4).Infof("cannot add new vnc port to assembly (%s) Virtlet : %v", assembly.Name, err)
		return err
	}

	if assembly.Endpoints.Subsets.EndpointPorts == nil {
		assembly.Endpoints.Subsets.EndpointPorts = []v1.EndpointPort{}
	}

	vncport := v1.EndpointPort{
		Name:     v1.RioosMachineVNCPort,
		Protocol: defaultVncProtocal,
		Port:     strconv.Itoa(port),
	}

	assembly.Endpoints.Subsets.EndpointPorts = append(assembly.Endpoints.Subsets.EndpointPorts, vncport)

	return nil
}

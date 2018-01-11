/* Copyright (c) 2017 RioCorp Inc. */

package assembly

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"strconv"
	"net"
	"fmt"
	"github.com/golang/glog"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/vnet"
)

const (
	maxPortRetry = 5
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
  glog.Infof("*************** assembly works  : %#v", networkMap)
	if err := aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("failed to update assembly %s network address %s : %v", assembly.Name, err)
	}
	return networkMap, nil
}

func (aj *AssemblyJob) setNewVNCPortInAssembly(assembly *v1.Assembly) (err error) {
	var port int
	if vport, found := assembly.ObjectMeta.Labels[v1.RioosMachineVNCPort]; found && vport != "" {
		return nil
	}
  for i := 0; i < maxPortRetry; i++ {
		if port, err = aj.portMgr.GetNewVNCPort(); err == nil {
			if port != 0 && !aj.checkIsLivePort(port) {
				break
			}
			glog.V(4).Infof("port already inprogress assembly (%s/%d) ", assembly.Name, port)
			continue
		} else {
			glog.V(4).Infof("cannot add new vnc port to assembly (%s) Virtlet : %v", assembly.Name, err)
			return
		}
	}

	if port == 0 {
		err = fmt.Errorf("maximum retry exceeds for fetching vnc port ")
		return
	}


	if assembly.Metadata == nil {
		assembly.Metadata = map[string]string{}
	}
	assembly.Metadata[v1.RioosMachineVNCPort] = strconv.Itoa(port)
	assembly.Metadata[v1.RioosMachineVNCProtocal] = defaultVncProtocal
	assembly.Metadata[v1.RioosMachineVNCHost] = aj.nodeIP

	if err = aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("failed to update assembly %s  VNC port %d : %v", assembly.Name, port, err)
	}
	return
}



func (aj *AssemblyJob) checkIsLivePort(port int) bool {
        conn, err := net.Dial("tcp", fmt.Sprintf("127.0.0.1:%v",port))
        if err != nil {
                return false
        } else {
            defer conn.Close()
        }
  return true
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

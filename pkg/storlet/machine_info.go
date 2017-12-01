/* Copyright (c) 2017 RioCorp Inc. */

package storlet

import (
  cadvisorapi "github.com/google/cadvisor/info/v1"
  "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
  // "gitlab.com/rioos/beedi/pkg/cadvisor"
  "github.com/golang/glog"
  "gitlab.com/rioos/beedi/pkg/version"
  	goruntime "runtime"
  cadvisorapiv2 "github.com/google/cadvisor/info/v2"
)


func (scs *StorletConnectorServer) setNodeStatusMachineInfo(node *v1.Storage) {

	// TODO: Post NotReady if we cannot get MachineInfo from cAdvisor. This needs to start
	// cAdvisor locally, e.g. for test-cmd.sh, and in integration test.
	info, err := scs.GetCachedMachineInfo()
	if err != nil {
		glog.Errorf("Error getting machine info: %v", err)
	} else {
		node.NodeInfo.MachineID = info.MachineID
		node.NodeInfo.SystemUUID = info.SystemUUID

		// for rName, rCap := range cadvisor.CapacityFromMachineInfo(info) {
		// 	node.Capacity[rName] = rCap
		// }

		if node.NodeInfo.BootID != "" &&
			node.NodeInfo.BootID != info.BootID {
			// // TODO: This requires a transaction, either both node status is updated
			// // and event is recorded or neither should happen, see issue #6055.
			// scs.recorder.Eventf(scs.nodeRef, v1.EventTypeWarning, events.NodeRebooted,
			// 	"Node %s has been rebooted, boot id: %s", scs.nodeName, info.BootID)
		}
		node.NodeInfo.BootID = info.BootID

	}
}

// Set versioninfo for the node.
func (scs *StorletConnectorServer) setNodeStatusVersionInfo(node *v1.Storage) {
	verinfo, err := scs.cAdvisor.VersionInfo()
	if err != nil {
		glog.Errorf("Error getting version info: %v", err)
	} else {
		node.NodeInfo.KernelVersion = verinfo.KernelVersion
		node.NodeInfo.OSImage = verinfo.ContainerOsVersion
		node.NodeInfo.StorletVersion = version.Get().String()

	}
}

// Set the GOOS and GOARCH for this node
func (scs *StorletConnectorServer)setNodeStatusGoRuntime(node *v1.Storage) {
	node.NodeInfo.OperatingSystem = goruntime.GOOS
	node.NodeInfo.Architecture = goruntime.GOARCH
}

// GetCachedMachineInfo assumes that the machine info can't change without a reboot
func (scs *StorletConnectorServer) GetCachedMachineInfo() (*cadvisorapi.MachineInfo, error) {
	if scs.machineInfo == nil {
		info, err := scs.cAdvisor.MachineInfo()
		if err != nil {
			return nil, err
		}
	  scs.machineInfo = info
	}

	return scs.machineInfo, nil
}

// GetCachedRootFsInfo assumes that the rootfs info can't change without a reboot
func (scs *StorletConnectorServer) GetCachedRootFsInfo() (*cadvisorapiv2.FsInfo, error) {
	// if scs.rootfsInfo == nil {
		info, err := scs.cAdvisor.RootFsInfo()
		if err != nil {
			return &cadvisorapiv2.FsInfo{}, err
		}
		// scs.rootfsInfo = info
	// }
	return &info, nil
}

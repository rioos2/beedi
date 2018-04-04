/* Copyright (c) 2018 Rio Advancement Inc. */

package baremetal

import (
	"encoding/json"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/rio.io/install/packages/ceph"
	"gitlab.com/rioos/beedi/rio.io/install/packages/lvm"
	"strconv"
)

func digLvmFormat(data []byte) (*lvm.Lvminstall, bool, error) {
	l := &lvm.Lvminstall{}
	// jserr := json.Unmarshal(data, l)
	// if jserr != nil {
	// 	return nil,false,jserr
	// }
	// ins := &apihelpers.Installer{}
	// err := json.Unmarshal(data, ins)
	// if err != nil {
	// 	return nil,false, err
	// }
	//
	// var disks apihelpers.MapFlag
	// for i, k := range *ins.Disks {
	// 	if k.Type == "disk" {
	// 		s := strconv.Itoa(i)
	// 		disks[s]= k.Disk
	// 	}
	// }
	// l.Disks = disks
	// if ins.IsExist == "true" {
	// 	return l,false,nil
	// }

	return l, false, nil
}

func digLvm(data []byte) (*lvm.Lvminstall, error) {
	ins := &apihelpers.Installer{}
	err := json.Unmarshal(data, ins)
	if err != nil {
		return nil, err
	}
	l := &lvm.Lvminstall{}
	jserr := json.Unmarshal(data, l)
	if jserr != nil {
		return nil, jserr
	}

	disks, err := getDisks(ins)
	if err != nil {
		return nil, err
	}

	l.Disks = disks
	l.Inputs = map[string]string{}
	return l, nil
}

func digCeph(data []byte, ins *apihelpers.Installer) (*ceph.Cephinstall, error) {
	c := &ceph.Cephinstall{}
	jserr := json.Unmarshal(data, c)
	if jserr != nil {
		return nil, jserr
	}
	disks, err := getDisks(ins)
	if err != nil {
		return nil, err
	}

	c.Osds = disks
	c.Inputs = map[string]string{}
	return c, nil
}

func getDisks(ins *apihelpers.Installer) (apihelpers.MapFlag, error) {
	var disks apihelpers.MapFlag
	for i, k := range ins.Storages[0].Disks {
		disks[strconv.Itoa(i)] = k.Disk
	}

	return disks, nil
}

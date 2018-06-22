/* Copyright (c) 2018 Rio Advancement Inc. */

package baremetal

import (
	"encoding/json"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/install/packages/ceph"
	"gitlab.com/rioos/beedi/rio.io/install/packages/common"
	"strconv"
)

const (
	PARTITION            = "part"
	DISK                 = "disk"
	CEPH_CLIENT          = "ceph_client"
	CEPH_MASTER          = "ceph_master"
	CEPH_MASTER_PACKAGES = "ceph-deploy ceph-deploy ceph-common ceph-mds ceph"
	CEPH_CLIENT_PACKAGES = "ceph-common ceph ceph-mds"
)

func (m hostManager) deployCephCluster(ins *apihelpers.Installer) error {
	data, jserr := json.Marshal(ins)
	if jserr != nil {
		return jserr
	}
	c, err := digCeph(data, ins)
	if err != nil {
		return err
	}

	// input := map[string]string{} //constants.HOST_ID: ins.HostId
	actions := []*action.Action{
		&CephClusterInstall,
	}

	pipeline := action.NewPipeline(actions...)

	c.ClientHostName = ins.HostName
	args := runActionsArgs{
		ceph:    c,
		outputs: map[string]string{CEPH_MASTER: CEPH_MASTER_PACKAGES},
	}

	err = pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
		return err
	}

	return nil
}

func (m hostManager) handshakeClustertoNode(ins *apihelpers.Installer) error {
	data, jserr := json.Marshal(ins)
	if jserr != nil {
		return jserr
	}
	c, err := digCeph(data, ins)
	if err != nil {
		return err
	}

	// input := map[string]string{} //constants.HOST_ID: ins.HostId
	actions := []*action.Action{
		&RioOSDatastoreConnWithCeph,
	}

	pipeline := action.NewPipeline(actions...)

	c.ClientHostName = ins.HostName
	args := runActionsArgs{
		ceph:    c,
		outputs: map[string]string{CEPH_MASTER: CEPH_MASTER_PACKAGES},
	}

	err = pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
		return err
	}

	return nil
}

func (m hostManager) addCephOSDtoCluster(ins *apihelpers.Installer, aranClient clientset.Interface) error {
	// data, jserr := json.Marshal(ins)
	// if jserr != nil {
	// 	return jserr
	// }
	// c, err := digCeph(data, ins)
	// if err != nil {
	// 	return err
	// }

	var OsdCount int
	actions := make([]*action.Action, 0)

	hostIPAddress := ins.Host
	hostUsername := ins.Username
	clusterId := ins.ClusterId

	for _, stg := range ins.Storages {
		rstorage, err := aranClient.StorageV1().Storages().Get(stg.Id, metav1.GetOptions{})
		if err != nil {
			return err
		}
		poolDisks := stg.DiskToSlice()
		var disks, diskparts apihelpers.MapFlag
		for i, d := range rstorage.StorageInfo.Disks {
			if slice.ContainsString(poolDisks, d.Disk) {
				s := strconv.Itoa(i)
				if d.Type == DISK {
					disks[s] = d.Disk
				} else if d.Type == PARTITION {
					diskparts[s] = d.Disk
				}
			}
		}

		c := &ceph.Cephinstall{}

		if rstorage.Type == sv1.StorageCephOSD {
			secret, err := aranClient.CoreV1().Secrets("").Get(rstorage.Parameters[v1.RioosCephSecretId], metav1.GetOptions{})
			if err != nil {
				glog.V(4).Infof("Secret creation failure (%v) ", err)
				return err
			}
			c.Host = hostIPAddress
			c.Username = hostUsername
			// TODO: have to check without password or key because we dont store localsystem password
			// c.Password = hostPassword

			c.ClientIP = rstorage.HostIP
			c.ClientUser = rstorage.Parameters[sv1.RioosCephUsername]
			c.ClientPrivatKey = secret.PrivateKey()
			c.ClientHostName = rstorage.Parameters[sv1.RioosHostname]
			c.ClusterId = clusterId
			c.Osds = disks
			c.DiskParts = diskparts
			c.OsdsCount = OsdCount

			actions = append(actions, &SshPasswdAccessToClient)
			if len(c.Osds) > 0 {
				actions = append(actions, &ZapDisksAction, &AddOsdsAction)
			}
			if len(c.DiskParts) > 0 {
				actions = append(actions, &ZapDiskPartsAction, &AddDiskPartOsds)
			}
		}
		pipeline := action.NewPipeline(actions...)
		args := runActionsArgs{
			ceph: c,
		}

		err = pipeline.Execute(args)
		if err != nil {
			glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
			return err
		}
		OsdCount = c.OsdsCount
	}

	return nil
}

func (m hostManager) deployCephClient(data []byte) error {
	ins := &apihelpers.Installer{}
	jserr := json.Unmarshal(data, ins)
	if jserr != nil {
		return jserr
	}
	c, err := digCeph(data, ins)
	if err != nil {
		return err
	}

	rep := &common.UrknallTemplates{
		Host:       ins.Host,
		Password:   ins.Password,
		Username:   ins.Username,
		PrivateKey: ins.PrivateKey,
		Repos:      ins.Repos["ceph"],
		Inputs:     c.Inputs,
	}

	c.ClientHostName = ins.HostName
	actions := make([]*action.Action, 0)
	actions = append(actions, &AddReposAction, &InstallCephclientAction)

	//install.Clear(i)

	pipeline := action.NewPipeline(actions...)

	args := runActionsArgs{
		ceph:    c,
		common:  rep,
		outputs: map[string]string{CEPH_CLIENT: CEPH_CLIENT_PACKAGES},
	}

	err = pipeline.Execute(args)
	if err != nil {
		glog.Errorf("error on execute status pipeline for host %s - %s", c.Host, err)
		return err
	}
	return nil

}

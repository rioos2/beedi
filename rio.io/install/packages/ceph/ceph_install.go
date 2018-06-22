/* Copyright (c) 2018 Rio Advancement Inc. */

package ceph

import (
	cmd "gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/rio.io/communicator"
	"gitlab.com/rioos/beedi/rio.io/handler"
)

const (
	StatusError    = "ERROR"
	StatusWarning  = "WARNING"
	StatusHealthOK = "HEALTH_OK"
)

var CEPH_TEMPLATES = []string{"CephClientInstall", "CephClusterInstall", "CephDatastore", "ZapDisks", "AddPartitionOsds", "AddOsds", "AddMonitor", "IncreasePGs"}

type Cephinstall struct {
	CephClientInstall  bool              `json:"cephclientinstall"`
	CephClusterInstall bool              `json:"cephclusterinstall"`
	CephDatastore      bool              `json:"cephdatastore"`
	CephAdminKeyring   bool              `json:"cephadminkeyring"`
	EnableCephAccess   bool              `json:"enablecephaccess"`
	ZapDisks           bool              `json:"zapdisks"`
	ZapDiskPartitions  bool              `json:"zapdiskpartitions"`
	AddOsds            bool              `json:"addosds"`
	AddPartitionOsds   bool              `json:"adddiskosds"`
	AddMonitor         bool              `json:"addmonitor"`
	IncreasePGs        bool              `json:"increasepgs"`
	RemoveCeph         bool              `json:"removeceph"`
	Osds               cmd.MapFlag       `json:"osds"`
	OsdsCount          int               `json:"osds_count"`
	DiskParts          cmd.MapFlag       `json:"diskparts"`
	ClientHostName     string            `json:"client_hostname"`
	ClientIP           string            `json:"client_ip"`
	ClientUser         string            `json:"clientuser"`
	ClientPassword     string            `json:"clientpassword"`
	ClientPrivatKey    string            `json:"clientprivatekey"`
	PhyDev             string            `json:"phydev"`
	Host               string            `json:"ipaddress"`
	Username           string            `json:"username"`
	Password           string            `json:"password"`
	ClusterId          string            `json:"cluster_id"`
	PrivateKey         string            `json:"privatekey"`
	Inputs             map[string]string `json:"inputs"`
	UserMail           string            `json:"email"`
}

func (i *Cephinstall) CephInstall() error {
	runner, _ := communicator.NewUrkRunner()
	if runner != nil {
		if r, ok := runner.(*communicator.UrkRunner); ok {
			f := handler.NewWrap(i)
			_, err := r.Run(CEPH_TEMPLATES, f)
			if err != nil {
				return err
			}
		}
	}

	return nil
}

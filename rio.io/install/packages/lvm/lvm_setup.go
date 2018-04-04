package lvm

import (
	cmd "gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/rio.io/communicator"
	"gitlab.com/rioos/beedi/rio.io/handler"
)

var INSTALL_PACKAGES = []string{"LvmInstall", "FormatDisk"}

type Lvminstall struct {
	All              bool              `json:"all"`
	LvmInstall       bool              `json:"lvminstall"`
	FormatPartitions bool              `json:"formatfartiontions"`
	DeletePartitions bool              `json:"deletepartitions"`
	ParseExistLvm    bool              `json:"parseexistlvm"`
	LvmRemove        bool              `json:"lvmremove"`
	PrivateKey       string            `json:"privatekey"`
	Host             string            `json:"ipaddress"`
	Disks            cmd.MapFlag       `json:"osds"`
	Mount            cmd.MapFlag       `json:"mount"`
	LvPaths          cmd.MapFlag       `json:"lvpaths"`
	Inputs           map[string]string `json:"inputs"`
	VgName           string            `json:"vgname"`
	PvName           string            `json:"pvname"`
	Username         string            `json:"username"`
	Password         string            `json:"password"`
	UserMail         string            `json:"email"`
}

func (i *Lvminstall) LvmDeploy() error {
	runner, _ := communicator.NewUrkRunner()
	if runner != nil {
		if r, ok := runner.(communicator.UrkRunner); ok {
			f := handler.NewWrap(i)
			_, err := r.Run(INSTALL_PACKAGES, f)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

func (i *Lvminstall) LvmInfo() error {
	runner, _ := communicator.NewUrkRunner()
	if runner != nil {
		if r, ok := runner.(communicator.UrkRunner); ok {
			f := handler.NewWrap(i)
			_, err := r.Run(INSTALL_PACKAGES, f)
			if err != nil {
				return err
			}
		}
	}
	return nil
}

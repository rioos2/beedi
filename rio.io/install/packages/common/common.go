/* Copyright (c) 2018 Rio Advancement Inc. */

package common

import (
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/rio.io/communicator"
	"gitlab.com/rioos/beedi/rio.io/handler"
)

var RUN_TEMPLATES = []string{"AddRepos", "CustomPackagesInstall", "CustomPackagesUnInstall", "ApplicationStatus", "ApplicationLifeCycle", "RunCustomScripts", "CreateConfig", "GetNodeInfo", "ApplicationLifeCycle"}

type CustomSetup struct {
	AddRepos                bool               `json:"addrepos"`
	CustomPackagesInstall   bool               `json:"custompackagesinstall"`
	RunCustomScripts        bool               `json:"runcustomscripts"`
	ApplicationLifeCycle    bool               `json:"applicationlifecycle"`
	ApplicationStatus       bool               `json:"applicationstatus"`
	HostInfo                bool               `json:"host_info"`
	CreateConfig            bool               `json:"create_config"`
	LifeCycleAction         bool               `json:"lifecycle"`
	CustomPackagesUnInstall bool               `json:"custompackagesuninstall"`
	Host                    string             `json:"ipaddress"`
	Username                string             `json:"username"`
	Password                string             `json:"password"`
	ApplicationType         string             `json:"applicationtype"`
	Repos                   string             `json:"repos"`
	MasterId                string             `json:"master_id"`
	Inputs                  map[string]string  `json:"inputs"`
	Packages                apihelpers.MapFlag `json:"packages"`
	Actions                 string             `json:"actions"`
	ConfigPath              string             `json:config_path`
	ConfigContent           string             `json:config_content`
	PrivateKey              string             `json:"private_key"`
	Scripts                 apihelpers.MapFlag `json:"scripts"`
	UserMail                string             `json:"email"`
	Output                  string             `json:"output"`
}

func (i *CustomSetup) GeneralSetup() error {
	runner, _ := communicator.NewUrkRunner()
	if runner != nil {
		if r, ok := runner.(communicator.UrkRunner); ok {
			f := handler.NewWrap(i)
			_, err := r.Run(RUN_TEMPLATES, f)
			if err != nil {
				return err
			}
			i.Output = r.String()
		}
	}
	return nil
}

func (i *CustomSetup) OutputString() string {
	return i.Output
}

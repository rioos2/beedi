/* Copyright (c) 2018 Rio Advancement Inc. */

package common

import (
	"errors"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/rio.io/communicator"
	"gitlab.com/rioos/beedi/rio.io/handler"
)

const (
	REPOS          = "addrepos"
	CUSTOMSCRIPTS  = "scripts"
	CUSTOMPACKAGES = "packages"
	ALL            = "all"
)

var credentialsMissing error = errors.New("Credentials missing")

var RUN_TEMPLATES = []string{"AddRepos", "CustomPackagesInstall", "CustomPackagesUnInstall", "ApplicationStatus", "ApplicationLifeCycle", "RunCustomScripts", "RubyInstall", "JavaInstall"}

type CustomSetup struct {
	AddRepos                bool               `json:"addrepos"`
	CustomPackagesInstall   bool               `json:"custompackagesinstall"`
	RunCustomScripts        bool               `json:"runcustomscripts"`
	ApplicationLifeCycle    bool               `json:"applicationlifecycle"`
	ApplicationStatus       bool               `json:"applicationstatus"`
	CustomPackagesUnInstall bool               `json:"custompackagesuninstall"`
	RubyInstall             bool               `json:"rubyinstall"`
	JavaInstall             bool               `json:"javainstall"`
	Host                    string             `json:"ipaddress"`
	Username                string             `json:"username"`
	Password                string             `json:"password"`
	ApplicationType         string             `json:"applicationtype"`
	Repos                   string             `json:"repos"`
	MasterId                string             `json:"master_id"`
	Inputs                  map[string]string  `json:"inputs"`
	Packages                apihelpers.MapFlag `json:"packages"`
	ConfigFile              string             `json:config_file`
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

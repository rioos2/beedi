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

var RUN_TEMPLATES = []string{"AddRepos", "CustomPackagesInstall", "RunCustomScripts", "RubyInstall", "JavaInstall"}

type JsonCustomSetup struct {
	AddRepos              bool                       `json:"addrepos"`
	CustomPackagesInstall bool                       `json:"custompackagesinstall"`
	RunCustomScripts      bool                       `json:"runcustomscripts"`
	Host                  string                     `json:"ipaddress"`
	ApplicationType       apihelpers.ApplicationType `json:"applicationtype"`
	Username              string                     `json:"username"`
	Password              string                     `json:"password"`
	Repos                 string                     `json:"repos"`
	MasterId              string                     `json:"master_id"`
	Inputs                map[string]string          `json:"inputs"`
	Actions               []string                   `json:"actions"`
	Packages              string                     `json:"packages"`
	Scripts               []string                   `json:"commands"`
	UserMail              string                     `json:"email"`
}

type CustomSetup struct {
	AddRepos              bool               `json:"addrepos"`
	CustomPackagesInstall bool               `json:"custompackagesinstall"`
	RunCustomScripts      bool               `json:"runcustomscripts"`
	ApplicationLifeCycle  bool               `json:"applicationlifecycle"`
	RubyInstall           bool               `json:"rubyinstall"`
	JavaInstall           bool               `json:"javainstall"`
	Host                  string             `json:"ipaddress"`
	Username              string             `json:"username"`
	Password              string             `json:"password"`
	ApplicationType       string             `json:"applicationtype"`
	Repos                 string             `json:"repos"`
	MasterId              string             `json:"master_id"`
	Inputs                map[string]string  `json:"inputs"`
	Packages              string             `json:"packages"`
	ConfigFile            string             `json:config_file`
	ConfigContent         string             `json:config_content`
	PrivateKey            string             `json:"private_key"`
	Scripts               apihelpers.MapFlag `json:"scripts"`
	UserMail              string             `json:"email"`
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
		}
	}
	return nil
}

func (i *JsonCustomSetup) FindTemplate(temp string) error {
	switch temp {
	case REPOS:
		if i.Repos != "" {
			i.AddRepos = true
		} else {
			return credentialsMissing
		}
	case CUSTOMSCRIPTS:
		if len(i.Scripts) > 0 {
			i.RunCustomScripts = true
		} else {
			return credentialsMissing
		}
	case CUSTOMPACKAGES:
		if i.Packages != "" {
			i.CustomPackagesInstall = true
		} else {
			return credentialsMissing
		}
	default:
		if i.Repos != "" && i.Packages != "" && len(i.Scripts) > 0 {

		} else {
			return credentialsMissing
		}
	}
	return nil
}

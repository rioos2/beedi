/* Copyright (c) 2018 Rio Advancement Inc. */

package common

import (
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/rio.io/communicator"
	"gitlab.com/rioos/beedi/rio.io/handler"
)

var RUN_TEMPLATES = []string{"AddRepos", "CustomPackagesInstall", "CustomPackagesUnInstall", "ApplicationStatus", "ApplicationLifeCycle", "RunCustomScripts", "CreateConfig", "GetNodeInfo"}

// The RUN_TEMPLATES contains the static names of the templates invoked by Urknall.

//UrknallTemplates is struct which contains the supported template turned on by
//a boolean variable.
//Example to use the AddRepos struct
// AddRepos : true
// & the variables needed for the template
type UrknallTemplates struct {
	// AddRepos - This is used to add the repo and update system
	AddRepos bool `json:"addrepos"`
	// CustomPackagesInstall - This is used to install application in system
	CustomPackagesInstall bool `json:"custompackagesinstall"`
	// CustomPackagesInstall - This is used to install applications in system
	// that is provided in Packages one by one
	RunCustomScripts bool `json:"runcustomscripts"`
	// ApplicationLifeCycle - This is used to control applications in lifecycle operations
	// that stop, start
	ApplicationLifeCycle bool `json:"applicationlifecycle"`
	// ApplicationStatus - This is used to get applications current state in system
	// whether is running, dead Installed or not
	ApplicationStatus bool `json:"applicationstatus"`
	// GetNodeInfo - This is used to get system basic information like Hostname
	// Cpu, memory, disks, distro , architecture and machineid and etc.
	GetNodeInfo bool `json:"getnodeinfo"`
	// CreateConfig - This is used to write configuration file to remote system
	// that is provied in ConfigContent to file ConfigPath
	CreateConfig bool `json:"create_config"`
	// CustomPackagesUnInstall  This is used to remove applications in system
	// that is provided in Packages one by one
	CustomPackagesUnInstall bool `json:"custompackagesuninstall"`
	// Host - Ipaddress / DNS of target host to run the templates
	Host string `json:"ipaddress"`
	// Username - used to access the target system as user
	Username string `json:"username"`
	// Username - used to access the target system as user with credential of Password
	Password string `json:"password"`
	// PrivateKey - used to access the target system as user with credential of RSA privatekey
	PrivateKey string `json:"private_key"`
	// Repos - used to input argument for AddRepos template
	Repos string `json:"repos"`
	// Custom - input argument for Urknall template handlers
	Inputs map[string]string `json:"inputs"`
	// Packages -input argument for all application based templates like CustomPackagesInstall, CustomPackagesUnInstall
	Packages apihelpers.MapFlag `json:"packages"`
	// Packages -input argument for application lifecycle template that ApplicationLifeCycle
	Actions apihelpers.MapFlag `json:"actions"`
	// ConfigPath - input argument for CreateConfig template where the ConfigContent to write
	ConfigPath string `json:config_path`
	// ConfigContent - input argument for CreateConfig template what the content to write at ConfigPath
	ConfigContent string `json:config_content`
	// Scripts -  input arguments to RunCustomScripts to run shell scripts one by one
	Scripts apihelpers.MapFlag `json:"scripts"`
	// Output - used to store StdOut output
	Output string `json:"output"`
}

// GeneralSetup run all the templates that enabled true
func (i *UrknallTemplates) GeneralSetup() error {
	runner, _ := communicator.NewUrkRunner()
	if runner != nil {
		if r, ok := runner.(*communicator.UrkRunner); ok {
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

// OutputString return output response while run Urknall
func (i *UrknallTemplates) OutputString() string {
	return i.Output
}

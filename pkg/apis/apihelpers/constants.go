/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package apihelpers

const (
	RioOSAdminReferenceURL = "https://bit.ly/rioos_sh_adminguide"
	RioOSUserReferenceURL  = "https://bit.ly/rioos_sh_userguide"
	RioOSLabel             = "rioos_sh"
	NoRecordFoundError     = "No Record Found"
	KindBuild              = "Build"
	KindBuildConfig        = "BuildConfig"
	KindAssembly           = "Assembly"
	KindService            = "Service"
	RioOSRegistryRepos     = `sudo apt-add-repository "deb [arch=%s] https://get.rioos.xyz/repo/rioos/aventura/%s/%s  aventura %s"`
)

// Events
const (
	LaunchFailed               = "LaunchFailed"
	SecurityKryptoEnabled      = "KryptoniteAccessGranted"
	SecurityKryptoEnableFailed = "KyrptoniteAccessFailed"
	SecuritySshEnableFailed    = "SSHAccessFailed"
	SecuritySshEnabled         = "SSHAccessGranted"
	DigitalCloudRunning        = "DigitalCloudRunning"
	ContainerRunning           = "ContainerRunning"
	DigitalCloud               = "digitalcloud"
)

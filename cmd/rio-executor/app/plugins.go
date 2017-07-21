/*
Copyright 2014 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package app

import (
	// This file exists to force the desired plugin implementations to be linked.
	// This should probably be part of some configuration fed into the build for a
	// given binary target.

	// "fmt"

	// Cloud providers
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	_ "gitlab.com/rioos/beedi/pkg/cloudprovider/providers"

	// Instance plugins
	//"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/instance"
	"gitlab.com/rioos/beedi/pkg/instance/one"
	// cloudutil "gitlab.com/rioos/beedi/pkg/instance/util"
)

// ProbeDeploymentPlugins collects all instance plugins for the attach/
// detach controller. InstanceConfiguration is used ot get FlexInstancePluginDir
// which specifies the directory to search for additional third party instance
// plugins.
// The list of plugins is manually compiled. This code and the plugin
// initialization code for kubelet really, really need a through refactor.
func ProbeDeploymentPlugins(config componentconfig.InstanceConfiguration) []instance.CloudPlugin {
	allPlugins := []instance.CloudPlugin{}
	allPlugins = append(allPlugins, one.ProbeInstancePlugins()...)
	return allPlugins
}

// ProbeControllerInstancePlugins collects all persistent instance plugins into an
// easy to use list. Only instance plugins that implement any of
// provisioner/recycler/deleter interface should be returned.
func ProbeControllerInstancePlugins(cloud cloudprovider.Interface, config componentconfig.InstanceConfiguration) []instance.CloudPlugin {
	allPlugins := []instance.CloudPlugin{}

	// // The list of plugins to probe is decided by this binary, not
	// // by dynamic linking or other "magic".  Plugins will be analyzed and
	// // initialized later.
  //
	// // Each plugin can make use of InstanceConfig.  The single arg to this func contains *all* enumerated
	// // options meant to configure instance plugins.  From that single config, create an instance of instance.InstanceConfig
	// // for a specific plugin and pass that instance to the plugin's ProbeInstancePlugins(config) func.
  //
	// // HostPath recycling is for testing and development purposes only!
	// hostPathConfig := instance.InstanceConfig{
	// 	RecyclerMinimumTimeout:   int(config.PersistentInstanceRecyclerConfiguration.MinimumTimeoutHostPath),
	// 	RecyclerTimeoutIncrement: int(config.PersistentInstanceRecyclerConfiguration.IncrementTimeoutHostPath),
	// 	RecyclerAssemblyTemplate:      instance.NewPersistentInstanceRecyclerAssemblyTemplate(),
	// 	ProvisioningEnabled:      config.EnableHostPathProvisioning,
	// }
	// if err := AttemptToLoadRecycler(config.PersistentInstanceRecyclerConfiguration.AssemblyTemplateFilePathHostPath, &hostPathConfig); err != nil {
	// 	glog.Fatalf("Could not create hostpath recycler pod from file %s: %+v", config.PersistentInstanceRecyclerConfiguration.AssemblyTemplateFilePathHostPath, err)
	// }
	// allPlugins = append(allPlugins, host_path.ProbeInstancePlugins(hostPathConfig)...)
  //
	// nfsConfig := instance.InstanceConfig{
	// 	RecyclerMinimumTimeout:   int(config.PersistentInstanceRecyclerConfiguration.MinimumTimeoutNFS),
	// 	RecyclerTimeoutIncrement: int(config.PersistentInstanceRecyclerConfiguration.IncrementTimeoutNFS),
	// 	RecyclerAssemblyTemplate:      instance.NewPersistentInstanceRecyclerAssemblyTemplate(),
	// }
	// if err := AttemptToLoadRecycler(config.PersistentInstanceRecyclerConfiguration.AssemblyTemplateFilePathNFS, &nfsConfig); err != nil {
	// 	glog.Fatalf("Could not create NFS recycler pod from file %s: %+v", config.PersistentInstanceRecyclerConfiguration.AssemblyTemplateFilePathNFS, err)
	// }
  //
	// if cloud != nil {
	// 	switch {
	// 	case aws.ProviderName == cloud.ProviderName():
	// 		allPlugins = append(allPlugins, aws_ebs.ProbeInstancePlugins()...)
	// 	case openstack.ProviderName == cloud.ProviderName():
	// 		allPlugins = append(allPlugins, cinder.ProbeInstancePlugins()...)
	// 	}
	// }

	return allPlugins
}

// AttemptToLoadRecycler tries decoding a pod from a filepath for use as a recycler for a instance.
// If successful, this method will set the recycler on the config.
// If unsuccessful, an error is returned. Function is exported for reuse downstream.
func AttemptToLoadRecycler(path string, config *instance.InstanceConfig) error {
	// if path != "" {
	// 	recyclerAssembly, err := cloudutil.LoadAssemblyFromFile(path)
	// 	if err != nil {
	// 		return err
	// 	}
	// 	if err = cloud.ValidateRecyclerAssemblyTemplate(recyclerAssembly); err != nil {
	// 		return fmt.Errorf("Assembly specification (%v): %v", path, err)
	// 	}
	// 	config.RecyclerAssemblyTemplate = recyclerAssembly
	// }
	return nil
}
// */

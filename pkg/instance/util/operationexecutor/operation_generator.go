/*
Copyright 2016 The Kubernetes Authors.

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

package operationexecutor

import (
	//"fmt"
	// "time"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
//	"k8s.io/apimachinery/pkg/api/errors"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
//	utilfeature "k8s.io/apiserver/pkg/util/feature"
	"k8s.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
//	"gitlab.com/rioos/beedi/pkg/features"
	kevents "gitlab.com/rioos/beedi/pkg/kubelet/events"
	 "gitlab.com/rioos/beedi/pkg/instance"
	// "gitlab.com/rioos/beedi/pkg/instance/util"
	 "gitlab.com/rioos/beedi/pkg/instance/util/cloudhelper"
)

var _ OperationGenerator = &operationGenerator{}

type operationGenerator struct {
	// Used to fetch objects from the API server like Node in the
	// VerifyControllerDeployedInstance operation.
	aranClient clientset.Interface

	// cloudPluginMgr is the instance plugin manager used to create instance
	// plugin objects.
	cloudPluginMgr *instance.CloudPluginMgr

	// recorder is used to record events in the API server
	recorder record.EventRecorder

	// checkNodeCapabilitiesBeforeMount, if set, enables the CanMount check,
	// which verifies that the components (binaries, etc.) required to mount
	// the instance are available on the underlying node before attempting mount.
	checkNodeCapabilitiesBeforeMount bool
}

// NewOperationGenerator is returns instance of operationGenerator
func NewOperationGenerator(aranClient clientset.Interface,
	cloudPluginMgr *instance.CloudPluginMgr,
	recorder record.EventRecorder,
	checkNodeCapabilitiesBeforeMount bool) OperationGenerator {

	return &operationGenerator{
		aranClient:      aranClient,
		cloudPluginMgr: cloudPluginMgr,
		recorder:        recorder,
		checkNodeCapabilitiesBeforeMount: checkNodeCapabilitiesBeforeMount,
	}
}

// OperationGenerator interface that extracts out the functions from operation_executor to make it dependency injectable
type OperationGenerator interface {
	// Generates the DeployInstance function needed to perform deploy of a instance plugin
	GenerateDeployInstanceFunc(instanceToDeploy InstanceToDeploy, actualStateOfWorld ActualStateOfWorldDeployerUpdater) (func() error, error)

	// Generates the DestroyInstance function needed to perform the destroy of a instance plugin
	GenerateDestroyInstanceFunc(instanceToDestroy DeployedInstance, verifySafeToDestroy bool, actualStateOfWorld ActualStateOfWorldDeployerUpdater) (func() error, error)

	// Generates the InstancesAreDeployed function needed to verify if instance plugins are deployed
	GenerateInstancesAreDeployedFunc(deployedInstances []DeployedInstance, nodeName types.NodeName, actualStateOfWorld ActualStateOfWorldDeployerUpdater) (func() error, error)

	// GetInstancePluginMgr returns instance plugin manager
	GetInstancePluginMgr() *instance.CloudPluginMgr

	// GenerateBulkInstanceVerifyFunc(
	// 	map[types.NodeName][]*instance.Spec,
	// 	string,
	// 	map[*instance.Spec]v1.UniqueInstanceName, ActualStateOfWorldDeployerUpdater) (func() error, error)
}

func (og *operationGenerator) GenerateInstancesAreDeployedFunc(
	deployedInstances []DeployedInstance,
	nodeName types.NodeName,
	actualStateOfWorld ActualStateOfWorldDeployerUpdater) (func() error, error) {

	// instancesPerPlugin maps from a instance plugin to a list of instance specs which belong
	// to this type of plugin
	instancesPerPlugin := make(map[string][]*instance.Spec)
	// instanceSpecMap maps from a instance spec to its unique instanceName which will be used
	// when calling MarkInstanceAsDestroyed
	instanceSpecMap := make(map[*instance.Spec]v1.UniqueInstanceName)
	// Iterate each instance spec and put them into a map index by the pluginName
	for _, instanceDeployed := range deployedInstances {
		instancePlugin, err :=
			og.cloudPluginMgr.FindPluginBySpec(instanceDeployed.InstanceSpec)
		if err != nil || instancePlugin == nil {
			glog.Errorf(instanceDeployed.GenerateErrorDetailed("InstancesAreDeployed.FindPluginBySpec failed", err).Error())
		}
		instanceSpecList, pluginExists := instancesPerPlugin[instancePlugin.GetPluginName()]
		if !pluginExists {
			instanceSpecList = []*instance.Spec{}
		}
		instanceSpecList = append(instanceSpecList, instanceDeployed.InstanceSpec)
		instancesPerPlugin[instancePlugin.GetPluginName()] = instanceSpecList
		instanceSpecMap[instanceDeployed.InstanceSpec] = instanceDeployed.InstanceName
	}

	return func() error {

		// For each instance plugin, pass the list of instance specs to InstancesAreDeployed to check
		// whether the instances are still deployed.
		for pluginName, instancesSepcs := range instancesPerPlugin {
			deployableInstancePlugin, err :=
				og.cloudPluginMgr.FindDeployablePluginByName(pluginName)
			if err != nil || deployableInstancePlugin == nil {
				glog.Errorf(
					"InstanceAreDeployed.FindDeployablePluginBySpec failed for plugin %q with: %v",
					pluginName,
					err)
				continue
			}

			instanceDeployer, newDeployerErr := deployableInstancePlugin.NewDeployer()
			if newDeployerErr != nil {
				glog.Errorf(
					"InstancesAreDeployed.NewDeployer failed for getting plugin %q with: %v",
					pluginName,
					newDeployerErr)
				continue
			}

			deployed, areDeployedErr := instanceDeployer.InstancesAreDeployed(instancesSepcs, nodeName)
			if areDeployedErr != nil {
				glog.Errorf(
					"InstancesAreDeployed failed for checking on node %q with: %v",
					nodeName,
					areDeployedErr)
				continue
			}

			for spec, check := range deployed {
				if !check {
					actualStateOfWorld.MarkInstanceAsDestroyed(instanceSpecMap[spec], nodeName)
					glog.V(1).Infof("VerifyInstancesAreDeployed determined instance %q (spec.Name: %q) is no longer deployed to node %q, therefore it was marked as destroyed.",
						instanceSpecMap[spec], spec.Name(), nodeName)
				}
			}
		}
		return nil
	}, nil
}

// func (og *operationGenerator) GenerateBulkInstanceVerifyFunc(
// 	pluginNodeInstances map[types.NodeName][]*instance.Spec,
// 	pluginName string,
// 	instanceSpecMap map[*instance.Spec]v1.UniqueInstanceName,
// 	actualStateOfWorld ActualStateOfWorldDeployerUpdater) (func() error, error) {
//
// 	return func() error {
// 		deployableInstancePlugin, err :=
// 			og.cloudPluginMgr.FindDeployablePluginByName(pluginName)
// 		if err != nil || deployableInstancePlugin == nil {
// 			glog.Errorf(
// 				"BulkVerifyInstance.FindDeployablePluginBySpec failed for plugin %q with: %v",
// 				pluginName,
// 				err)
// 			return nil
// 		}
//
// 		instanceDeployer, newDeployerErr := deployableInstancePlugin.NewDeployer()
//
// 		if newDeployerErr != nil {
// 			glog.Errorf(
// 				"BulkVerifyInstance.NewDeployer failed for getting plugin %q with: %v",
// 				deployableInstancePlugin,
// 				newDeployerErr)
// 			return nil
// 		}
// 		bulkInstanceVerifier, ok := instanceDeployer.(instance.BulkInstanceVerifier)
//
// 		if !ok {
// 			glog.Errorf("BulkVerifyInstance failed to type assert deployer %q", bulkInstanceVerifier)
// 			return nil
// 		}
//
// 		deployed, bulkDeployErr := bulkInstanceVerifier.BulkVerifyInstances(pluginNodeInstances)
// 		if bulkDeployErr != nil {
// 			glog.Errorf("BulkVerifyInstance.BulkVerifyInstances Error checking instances are deployed with %v", bulkDeployErr)
// 			return nil
// 		}
//
// 		for nodeName, instanceSpecs := range pluginNodeInstances {
// 			for _, instanceSpec := range instanceSpecs {
// 				nodeInstanceSpecs, nodeChecked := deployed[nodeName]
//
// 				if !nodeChecked {
// 					glog.V(2).Infof("VerifyInstancesAreDeployed.BulkVerifyInstances failed for node %q and leaving instance %q as deployed",
// 						nodeName,
// 						instanceSpec.Name())
// 					continue
// 				}
//
// 				check := nodeInstanceSpecs[instanceSpec]
//
// 				if !check {
// 					glog.V(2).Infof("VerifyInstancesAreDeployed.BulkVerifyInstances failed for node %q and instance %q",
// 						nodeName,
// 						instanceSpec.Name())
// 					actualStateOfWorld.MarkInstanceAsDestroyed(instanceSpecMap[instanceSpec], nodeName)
// 				}
// 			}
// 		}
//
// 		return nil
// 	}, nil
// }

func (og *operationGenerator) GenerateDeployInstanceFunc(
	instanceToDeploy InstanceToDeploy,
	actualStateOfWorld ActualStateOfWorldDeployerUpdater) (func() error, error) {
	// Get deployer plugin
	deployableInstancePlugin, err :=
		og.cloudPluginMgr.FindDeployablePluginBySpec(instanceToDeploy.InstanceSpec)
	if err != nil || deployableInstancePlugin == nil {
		return nil, instanceToDeploy.GenerateErrorDetailed("DeployInstance.FindDeployablePluginBySpec failed", err)
	}

	instanceDeployer, newDeployerErr := deployableInstancePlugin.NewDeployer()
	if newDeployerErr != nil {
		return nil, instanceToDeploy.GenerateErrorDetailed("DeployInstance.NewDeployer failed", newDeployerErr)
	}

	return func() error {
		// Execute deploy
		devicePath, deployErr := instanceDeployer.Deploy(
			instanceToDeploy.InstanceSpec, instanceToDeploy.NodeName)

		if deployErr != nil {
			// On failure, return error. Caller will log and retry.
			eventErr, detailedErr := instanceToDeploy.GenerateError("DeployInstance.Deploy failed", deployErr)
			 for _, asm := range instanceToDeploy.ScheduledAssemblys {
			 	og.recorder.Eventf(asm, v1.EventTypeWarning, kevents.FailedDeployInstance, eventErr.Error())
			 }
			return detailedErr
		}

		glog.Infof(instanceToDeploy.GenerateMsgDetailed("DeployInstance.Deploy succeeded", ""))

		// Update actual state of world
		addInstanceNodeErr := actualStateOfWorld.MarkInstanceAsDeployed(
			v1.UniqueInstanceName(""), instanceToDeploy.InstanceSpec, instanceToDeploy.NodeName, devicePath)
		if addInstanceNodeErr != nil {
			// On failure, return error. Caller will log and retry.
			return instanceToDeploy.GenerateErrorDetailed("DeployInstance.MarkInstanceAsDeployed failed", addInstanceNodeErr)
		}

		return nil
	}, nil
}

func (og *operationGenerator) GetInstancePluginMgr() *instance.CloudPluginMgr {
	return og.cloudPluginMgr
}

func (og *operationGenerator) GenerateDestroyInstanceFunc(
	instanceToDestroy DeployedInstance,
	verifySafeToDestroy bool,
	actualStateOfWorld ActualStateOfWorldDeployerUpdater) (func() error, error) {
	var instanceName string
	var deployableInstancePlugin instance.DeployableInstancePlugin
	var err error

	if instanceToDestroy.InstanceSpec != nil {
		// Get deployer plugin
		deployableInstancePlugin, err =
			og.cloudPluginMgr.FindDeployablePluginBySpec(instanceToDestroy.InstanceSpec)
		if err != nil || deployableInstancePlugin == nil {
			return nil, instanceToDestroy.GenerateErrorDetailed("DestroyInstance.FindDeployablePluginBySpec failed", err)
		}

		instanceName, err =
			deployableInstancePlugin.GetInstanceName(instanceToDestroy.InstanceSpec)
		if err != nil {
			return nil, instanceToDestroy.GenerateErrorDetailed("DestroyInstance.GetInstanceName failed", err)
		}
	} else {
		var pluginName string
		// Get deployer plugin and the instanceName by splitting the instance unique name in case
		// there's no InstanceSpec: this happens only on deploy/destroy controller crash recovery
		// when a pod has been deleted during the controller downtime
		pluginName, instanceName, err = cloudhelper.SplitUniqueName(instanceToDestroy.InstanceName)
		if err != nil {
			return nil, instanceToDestroy.GenerateErrorDetailed("DestroyInstance.SplitUniqueName failed", err)
		}
		deployableInstancePlugin, err = og.cloudPluginMgr.FindDeployablePluginByName(pluginName)
		if err != nil {
			return nil, instanceToDestroy.GenerateErrorDetailed("DestroyInstance.FindDeployablePluginBySpec failed", err)
		}
	}
	instanceDestroyer, err := deployableInstancePlugin.NewDestroyer()
	if err != nil {
		return nil, instanceToDestroy.GenerateErrorDetailed("DestroyInstance.NewDestroyer failed", err)
	}

	return func() error {
		var err error
		// if verifySafeToDestroy {
		// 	err = og.verifyInstanceIsSafeToDestroy(instanceToDestroy)
		// }
		if err == nil {
			err = instanceDestroyer.Destroy(instanceName, instanceToDestroy.NodeName)
		}
		if err != nil {
			// On failure, add instance back to ReportAsDeployed list
			actualStateOfWorld.AddInstanceToReportAsDeployed(
				instanceToDestroy.InstanceName, instanceToDestroy.NodeName)
			return instanceToDestroy.GenerateErrorDetailed("DestroyInstance.Destroy failed", err)
		}

		glog.Infof(instanceToDestroy.GenerateMsgDetailed("DestroyInstance.Destroy succeeded", ""))

		// Update actual state of world
		actualStateOfWorld.MarkInstanceAsDestroyed(
			instanceToDestroy.InstanceName, instanceToDestroy.NodeName)

		return nil
	}, nil
}

// func (og *operationGenerator) verifyInstanceIsSafeToDestroy(
// 	instanceToDestroy DeployedInstance) error {
// 	// Fetch current node object
// 	node, fetchErr := og.aranClient.Core().Nodes().Get(string(instanceToDestroy.NodeName), metav1.GetOptions{})
// 	if fetchErr != nil {
// 		// if errors.IsNotFound(fetchErr) {
// 		// 	glog.Warningf(instanceToDestroy.GenerateMsgDetailed("Node not found on API server. DestroyInstance will skip safe to destroy check", ""))
// 		// 	return nil
// 		// }
//
// 		// On failure, return error. Caller will log and retry.
// 		return instanceToDestroy.GenerateErrorDetailed("DestroyInstance failed fetching node from API server", fetchErr)
// 	}
//
// 	if node == nil {
// 		// On failure, return error. Caller will log and retry.
// 		return instanceToDestroy.GenerateErrorDetailed(
// 			"DestroyInstance failed fetching node from API server",
// 			fmt.Errorf("node object retrieved from API server is nil"))
// 	}
//
// 	for _, inUseInstance := range node.Status.InstancesInUse {
// 		if inUseInstance == instanceToDestroy.InstanceName {
// 			return instanceToDestroy.GenerateErrorDetailed(
// 				"DestroyInstance failed",
// 				fmt.Errorf("instance is still in use by node, according to Node status"))
// 		}
// 	}
//
// 	// Instance is not marked as in use by node
// 	glog.Infof(instanceToDestroy.GenerateMsgDetailed("Verified instance is safe to destroy", ""))
// 	return nil
// }
//
//
// // checkNodeAffinity looks at the PV node affinity, and checks if the node has the same corresponding labels
// // This ensures that we don't mount a instance that doesn't belong to this node
// func checkNodeAffinity(og *operationGenerator, instanceToMount InstanceToMount, plugin instance.InstancePlugin) error {
// 	if !utilfeature.DefaultFeatureGate.Enabled(features.PersistentLocalInstances) {
// 		return nil
// 	}
//
// 	pv := instanceToMount.InstanceSpec.PersistentInstance
// 	if pv != nil {
// 		nodeLabels, err := og.cloudPluginMgr.Host.GetNodeLabels()
// 		if err != nil {
// 			return instanceToMount.GenerateErrorDetailed("Error getting node labels", err)
// 		}
//
// 		err = util.CheckNodeAffinity(pv, nodeLabels)
// 		if err != nil {
// 			eventErr, detailedErr := instanceToMount.GenerateError("Storage node affinity check failed", err)
// 			og.recorder.Eventf(instanceToMount.Assembly, v1.EventTypeWarning, kevents.FailedDeployInstance, eventErr.Error())
// 			return detailedErr
// 		}
// 	}
// 	return nil
// }

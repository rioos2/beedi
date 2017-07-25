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

// Package operationexecutor implements interfaces that enable execution of
// deploy, destroy, mount, and unmount operations with a
// nestedpendingoperations so that more than one operation is never triggered
// on the same volume for the same pod.
package operationexecutor

import (
	"fmt"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/instance"
	"gitlab.com/rioos/beedi/pkg/instance/util/nestedpendingoperations"
	cloudtypes "gitlab.com/rioos/beedi/pkg/instance/util/types"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
)

// OperationExecutor defines a set of operations for deploying, destroying,
// mounting, or unmounting a volume that are executed with a NewNestedPendingOperations which
// prevents more than one operation from being triggered on the same cloud.
//
// These operations should be idempotent (for example, DeployInstance should
// still succeed if the volume is already deployed to the node, etc.). However,
// they depend on the volume plugins to implement this behavior.
//
// Once an operation completes successfully, the actualStateOfWorld is updated
// to indicate the volume is deployed/destroyed/mounted/unmounted.
//
// If the OperationExecutor fails to start the operation because, for example,
// an operation with the same UniqueInstanceName is already pending, a non-nil
// error is returned.
//
// Once the operation is started, since it is executed asynchronously,
// errors are simply logged and the goroutine is terminated without updating
// actualStateOfWorld (callers are responsible for retrying as needed).
//
// Some of these operations may result in calls to the API server; callers are
// responsible for rate limiting on errors.
type OperationExecutor interface {
	// DeployInstance deployes the volume to the node specified in instanceToDeploy.
	// It then updates the actual state of the world to reflect that.
	DeployInstance(instanceToDeploy InstanceToDeploy, actualStateOfWorld ActualStateOfWorldDeployerUpdater) error

	// VerifyInstancesAreDeployedPerNode verifies the given list of volumes to see whether they are still deployed to the node.
	// If any volume is not deployed right now, it will update the actual state of the world to reflect that.
	// Note that this operation could be operated concurrently with other deploy/destroy operations.
	// In theory (but very unlikely in practise), race condition among these operations might mark volume as destroyed
	// even if it is deployed. But reconciler can correct this in a short period of time.
	VerifyInstancesAreDeployedPerNode(DeployedInstances []DeployedInstance, nodeName types.NodeName, actualStateOfWorld ActualStateOfWorldDeployerUpdater) error

	// VerifyInstancesAreDeployed verifies volumes being used in entire cluster and if they are still deployed to the node
	// If any volume is not deployed right now, it will update actual state of world to reflect that.
	VerifyInstancesAreDeployed(volumesToVerify map[types.NodeName][]DeployedInstance, actualStateOfWorld ActualStateOfWorldDeployerUpdater)

	// DestroyInstance destroyes the volume from the node specified in
	// instanceToDestroy, and updates the actual state of the world to reflect
	// that. If verifySafeToDestroy is set, a call is made to the fetch the node
	// object and it is used to verify that the volume does not exist in Node's
	// Status.InstancesInUse list (operation fails with error if it is).
	DestroyInstance(instanceToDestroy DeployedInstance, verifySafeToDestroy bool, actualStateOfWorld ActualStateOfWorldDeployerUpdater) error

	// VerifyControllerDeployedInstance checks if the specified volume is present
	// in the specified nodes DeployedInstances Status field. It uses kubeClient
	// to fetch the node object.
	// If the volume is found, the actual state of the world is updated to mark
	// the volume as deployed.
	// If the volume does not implement the deployer interface, it is assumed to
	// be deployed and the actual state of the world is updated accordingly.
	// If the volume is not found or there is an error (fetching the node
	// object, for example) then an error is returned which triggers exponential
	// back off on retries.
	// VerifyControllerDeployedInstance(instanceToMount InstanceToMount, nodeName types.NodeName, actualStateOfWorld ActualStateOfWorldDeployerUpdater) error

	// IsOperationPending returns true if an operation for the given instanceName and assemblyName is pending,
	// otherwise it returns false
	IsOperationPending(instanceName v1.UniqueInstanceName, assemblyfacName cloudtypes.UniqueAssemblyFactoryName) bool
}

// NewOperationExecutor returns a new instance of OperationExecutor.
func NewOperationExecutor(
	operationGenerator OperationGenerator) OperationExecutor {

	return &operationExecutor{
		pendingOperations: nestedpendingoperations.NewNestedPendingOperations(
			true /* exponentialBackOffOnError */),
		operationGenerator: operationGenerator,
	}
}

// // ActualStateOfWorldMounterUpdater defines a set of operations updating the actual
// // state of the world cache after successful mount/unmount.
// type ActualStateOfWorldMounterUpdater interface {
// 	// Marks the specified volume as mounted to the specified pod
// 	MarkInstanceAsMounted(assemblyName cloudtypes.UniqueAssemblyName, podUID types.UID, instanceName v1.UniqueInstanceName, mounter cloud.Mounter, outerInstanceSpecName string, volumeGidValue string) error
//
// 	// Marks the specified volume as unmounted from the specified pod
// 	MarkInstanceAsUnmounted(assemblyName cloudtypes.UniqueAssemblyName, instanceName v1.UniqueInstanceName) error
//
// 	// Marks the specified volume as having been globally mounted.
// 	MarkDeviceAsMounted(instanceName v1.UniqueInstanceName) error
//
// 	// Marks the specified volume as having its global mount unmounted.
// 	MarkDeviceAsUnmounted(instanceName v1.UniqueInstanceName) error
// }

// ActualStateOfWorldDeployerUpdater defines a set of operations updating the
// actual state of the world cache after successful deploy/destroy/mount/unmount.
type ActualStateOfWorldDeployerUpdater interface {
	// Marks the specified volume as deployed to the specified node.  If the
	// volume name is supplied, that volume name will be used.  If not, the
	// volume name is computed using the result from querying the plugin.
	//
	// TODO: in the future, we should be able to remove the instanceName
	// argument to this method -- since it is used only for deployable
	// volumes.  See issue 29695.
	MarkInstanceAsDeployed(instanceName v1.UniqueInstanceName, instanceSpec *instance.Spec, nodeName types.NodeName, devicePath string) error

	// Marks the specified volume as destroyed from the specified node
	MarkInstanceAsDestroyed(instanceName v1.UniqueInstanceName, nodeName types.NodeName)

	// Marks desire to destroy the specified volume (remove the volume from the node's
	// volumesToReportAsDeployed list)
	RemoveInstanceFromReportAsDeployed(instanceName v1.UniqueInstanceName, nodeName types.NodeName) error

	// Unmarks the desire to destroy for the specified volume (add the volume back to
	// the node's volumesToReportAsDeployed list)
	AddInstanceToReportAsDeployed(instanceName v1.UniqueInstanceName, nodeName types.NodeName)
}

// InstanceLogger defines a set of operations for generating volume-related logging and error msgs
type InstanceLogger interface {
	// Creates a detailed msg that can be used in logs
	// The msg format follows the pattern "<prefixMsg> <volume details> <suffixMsg>",
	// where each implementation provides the volume details
	GenerateMsgDetailed(prefixMsg, suffixMsg string) (detailedMsg string)

	// Creates a detailed error that can be used in logs.
	// The msg format follows the pattern "<prefixMsg> <volume details>: <err> ",
	GenerateErrorDetailed(prefixMsg string, err error) (detailedErr error)

	// Creates a simple msg that is user friendly and a detailed msg that can be used in logs
	// The msg format follows the pattern "<prefixMsg> <volume details> <suffixMsg>",
	// where each implementation provides the volume details
	GenerateMsg(prefixMsg, suffixMsg string) (simpleMsg, detailedMsg string)

	// Creates a simple error that is user friendly and a detailed error that can be used in logs.
	// The msg format follows the pattern "<prefixMsg> <volume details>: <err> ",
	GenerateError(prefixMsg string, err error) (simpleErr, detailedErr error)
}

// Generates an error string with the format ": <err>" if err exists
func errSuffix(err error) string {
	errStr := ""
	if err != nil {
		errStr = fmt.Sprintf(": %v", err)
	}
	return errStr
}

// Generate a detailed error msg for logs
func generateInstanceMsgDetailed(prefixMsg, suffixMsg, instanceName, details string) (detailedMsg string) {
	return fmt.Sprintf("%v for volume %q %v %v", prefixMsg, instanceName, details, suffixMsg)
}

// Generate a simplified error msg for events and a detailed error msg for logs
func generateInstanceMsg(prefixMsg, suffixMsg, instanceName, details string) (simpleMsg, detailedMsg string) {
	simpleMsg = fmt.Sprintf("%v for volume %q %v", prefixMsg, instanceName, suffixMsg)
	return simpleMsg, generateInstanceMsgDetailed(prefixMsg, suffixMsg, instanceName, details)
}

// InstanceToDeploy represents a volume that should be deployed to a node.
type InstanceToDeploy struct {
	// MultiDeployErrorReported indicates whether the multi-deploy error has been reported for the given cloud.
	// It is used to to prevent reporting the error from being reported more than once for a given cloud.
	MultiDeployErrorReported bool

	// InstanceName is the unique identifier for the volume that should be
	// deployed.
	InstanceName v1.UniqueInstanceName

	// InstanceSpec is a volume spec containing the specification for the volume
	// that should be deployed.
	InstanceSpec *instance.Spec

	// NodeName is the identifier for the node that the volume should be
	// deployed to.
	NodeName types.NodeName

	// scheduledAssemblys is a map containing the set of pods that reference this
	// volume and are scheduled to the underlying node. The key in the map is
	// the name of the pod and the value is a pod object containing more
	// information about the pod.
	ScheduledAssemblyFacs []*v1.AssemblyFactory
}

// GenerateMsgDetailed returns detailed msgs for volumes to deploy
func (ins *InstanceToDeploy) GenerateMsgDetailed(prefixMsg, suffixMsg string) (detailedMsg string) {
	detailedStr := fmt.Sprintf("(UniqueName: %q) from node %q", ins.InstanceName, ins.NodeName)
	instanceSpecName := "nil"
	if ins.InstanceSpec != nil {
		instanceSpecName = ins.InstanceSpec.Name()
	}
	return generateInstanceMsgDetailed(prefixMsg, suffixMsg, instanceSpecName, detailedStr)
}

// GenerateMsg returns simple and detailed msgs for volumes to deploy
func (ins *InstanceToDeploy) GenerateMsg(prefixMsg, suffixMsg string) (simpleMsg, detailedMsg string) {
	detailedStr := fmt.Sprintf("(UniqueName: %q) from node %q", ins.InstanceName, ins.NodeName)
	instanceSpecName := "nil"
	if ins.InstanceSpec != nil {
		instanceSpecName = ins.InstanceSpec.Name()
	}
	return generateInstanceMsg(prefixMsg, suffixMsg, instanceSpecName, detailedStr)
}

// GenerateErrorDetailed returns detailed errors for volumes to deploy
func (ins *InstanceToDeploy) GenerateErrorDetailed(prefixMsg string, err error) (detailedErr error) {
	return fmt.Errorf(ins.GenerateMsgDetailed(prefixMsg, errSuffix(err)))
}

// GenerateError returns simple and detailed errors for volumes to deploy
func (ins *InstanceToDeploy) GenerateError(prefixMsg string, err error) (simpleErr, detailedErr error) {
	simpleMsg, detailedMsg := ins.GenerateMsg(prefixMsg, errSuffix(err))
	return fmt.Errorf(simpleMsg), fmt.Errorf(detailedMsg)
}

// DeployedInstance represents a volume that is deployed to a node.
type DeployedInstance struct {
	// InstanceName is the unique identifier for the volume that is deployed.
	InstanceName v1.UniqueInstanceName

	// InstanceSpec is the volume spec containing the specification for the
	// volume that is deployed.
	InstanceSpec *instance.Spec

	// NodeName is the identifier for the node that the volume is deployed to.
	NodeName types.NodeName

	// PluginIsDeployable indicates that the plugin for this volume implements
	// the instance.Deployer interface
	PluginIsDeployable bool

	// DevicePath contains the path on the node where the volume is deployed.
	// For non-deployable volumes this is empty.
	DevicePath string
}

// GenerateMsgDetailed returns detailed msgs for deployed volumes
func (ins *DeployedInstance) GenerateMsgDetailed(prefixMsg, suffixMsg string) (detailedMsg string) {
	detailedStr := fmt.Sprintf("(UniqueName: %q) on node %q", ins.InstanceName, ins.NodeName)
	instanceSpecName := "nil"
	if ins.InstanceSpec != nil {
		instanceSpecName = ins.InstanceSpec.Name()
	}
	return generateInstanceMsgDetailed(prefixMsg, suffixMsg, instanceSpecName, detailedStr)
}

// GenerateMsg returns simple and detailed msgs for deployed volumes
func (ins *DeployedInstance) GenerateMsg(prefixMsg, suffixMsg string) (simpleMsg, detailedMsg string) {
	detailedStr := fmt.Sprintf("(UniqueName: %q) on node %q", ins.InstanceName, ins.NodeName)
	instanceSpecName := "nil"
	if ins.InstanceSpec != nil {
		instanceSpecName = ins.InstanceSpec.Name()
	}
	return generateInstanceMsg(prefixMsg, suffixMsg, instanceSpecName, detailedStr)
}

// GenerateErrorDetailed returns detailed errors for deployed volumes
func (ins *DeployedInstance) GenerateErrorDetailed(prefixMsg string, err error) (detailedErr error) {
	return fmt.Errorf(ins.GenerateMsgDetailed(prefixMsg, errSuffix(err)))
}

// GenerateError returns simple and detailed errors for deployed volumes
func (ins *DeployedInstance) GenerateError(prefixMsg string, err error) (simpleErr, detailedErr error) {
	simpleMsg, detailedMsg := ins.GenerateMsg(prefixMsg, errSuffix(err))
	return fmt.Errorf(simpleMsg), fmt.Errorf(detailedMsg)
}

type operationExecutor struct {
	// pendingOperations keeps track of pending deploy and destroy operations so
	// multiple operations are not started on the same volume
	pendingOperations nestedpendingoperations.NestedPendingOperations

	// operationGenerator is an interface that provides implementations for
	// generating volume function
	operationGenerator OperationGenerator
}

func (oe *operationExecutor) IsOperationPending(instanceName v1.UniqueInstanceName, assemblyFacName cloudtypes.UniqueAssemblyFactoryName) bool {
	return oe.pendingOperations.IsOperationPending(instanceName, assemblyFacName)
}

func (oe *operationExecutor) DeployInstance(
	instanceToDeploy InstanceToDeploy,
	actualStateOfWorld ActualStateOfWorldDeployerUpdater) error {
	deployFunc, err :=
		oe.operationGenerator.GenerateDeployInstanceFunc(instanceToDeploy, actualStateOfWorld)
	if err != nil {
		return err
	}

	return oe.pendingOperations.Run(
		instanceToDeploy.InstanceName, "" /* assemblyFac	Name */, deployFunc)
}

func (oe *operationExecutor) DestroyInstance(
	instanceToDestroy DeployedInstance,
	verifySafeToDestroy bool,
	actualStateOfWorld ActualStateOfWorldDeployerUpdater) error {
	destroyFunc, err :=
		oe.operationGenerator.GenerateDestroyInstanceFunc(instanceToDestroy, verifySafeToDestroy, actualStateOfWorld)
	if err != nil {
		return err
	}

	return oe.pendingOperations.Run(
		instanceToDestroy.InstanceName, "" /* assemblyName */, destroyFunc)
}
func (oe *operationExecutor) VerifyInstancesAreDeployed(
	deployedInstances map[types.NodeName][]DeployedInstance,
	actualStateOfWorld ActualStateOfWorldDeployerUpdater) {

	// A map of plugin names and nodes on which they exist with volumes they manage
	// bulkVerifyPluginsByNode := make(map[string]map[types.NodeName][]*instance.Spec)
	// instanceSpecMapByPlugin := make(map[string]map[*instance.Spec]v1.UniqueInstanceName)

	for node, nodeDeployedInstances := range deployedInstances {
		for _, instanceDeployed := range nodeDeployedInstances {
			if instanceDeployed.InstanceSpec == nil {
				glog.Errorf("VerifyInstancesAreDeployed: nil spec for volume %s", instanceDeployed.InstanceName)
				continue
			}
			instancePlugin, err :=
				oe.operationGenerator.GetInstancePluginMgr().FindPluginBySpec(instanceDeployed.InstanceSpec)

			if err != nil || instancePlugin == nil {
				glog.Errorf(
					"InstancesAreDeployed.FindPluginBySpec failed for volume %q (spec.Name: %q) on node %q with error: %v",
					instanceDeployed.InstanceName,
					instanceDeployed.InstanceSpec.Name(),
					instanceDeployed.NodeName,
					err)
				continue
			}

			pluginName := instancePlugin.GetPluginName()
			fmt.Println("******************************", pluginName)
			// if instancePlugin.SupportsBulkInstanceVerification() {
			// 	pluginNodes, pluginNodesExist := bulkVerifyPluginsByNode[pluginName]
			//
			// 	if !pluginNodesExist {
			// 		pluginNodes = make(map[types.NodeName][]*instance.Spec)
			// 	}
			//
			// 	instanceSpecList, nodeExists := pluginNodes[node]
			// 	if !nodeExists {
			// 		instanceSpecList = []*instance.Spec{}
			// 	}
			// 	instanceSpecList = append(instanceSpecList, instanceDeployed.InstanceSpec)
			// 	pluginNodes[node] = instanceSpecList
			//
			// 	bulkVerifyPluginsByNode[pluginName] = pluginNodes
			// 	instanceSpecMap, mapExists := instanceSpecMapByPlugin[pluginName]
			//
			// 	if !mapExists {
			// 		instanceSpecMap = make(map[*instance.Spec]v1.UniqueInstanceName)
			// 	}
			// 	instanceSpecMap[instanceDeployed.InstanceSpec] = instanceDeployed.InstanceName
			// 	instanceSpecMapByPlugin[pluginName] = instanceSpecMap
			// 	continue
			// }

			// If node doesn't support Bulk volume polling it is best to poll individually
			nodeError := oe.VerifyInstancesAreDeployedPerNode(nodeDeployedInstances, node, actualStateOfWorld)
			if nodeError != nil {
				glog.Errorf("BulkVerifyInstances.VerifyInstancesAreDeployed verifying volumes on node %q with %v", node, nodeError)
			}
			break
		}
	}

	// for pluginName, pluginNodeInstances := range bulkVerifyPluginsByNode {
	// 	bulkVerifyInstanceFunc, err := oe.operationGenerator.GenerateBulkInstanceVerifyFunc(
	// 		pluginNodeInstances,
	// 		pluginName,
	// 		instanceSpecMapByPlugin[pluginName],
	// 		actualStateOfWorld)
	// 	if err != nil {
	// 		glog.Errorf("BulkVerifyInstances.GenerateBulkInstanceVerifyFunc error bulk verifying volumes for plugin %q with  %v", pluginName, err)
	// 	}
	// 	// Ugly hack to ensure - we don't do parallel bulk polling of same volume plugin
	// 	uniquePluginName := v1.UniqueInstanceName(pluginName)
	// 	err = oe.pendingOperations.Run(uniquePluginName, "" /* Assembly Name */, bulkVerifyInstanceFunc)
	// 	if err != nil {
	// 		glog.Errorf("BulkVerifyInstances.Run Error bulk volume verification for plugin %q  with %v", pluginName, err)
	// 	}
	// }
}

func (oe *operationExecutor) VerifyInstancesAreDeployedPerNode(
	deployedInstances []DeployedInstance,
	nodeName types.NodeName,
	actualStateOfWorld ActualStateOfWorldDeployerUpdater) error {
	instancesAreDeployedFunc, err :=
		oe.operationGenerator.GenerateInstancesAreDeployedFunc(deployedInstances, nodeName, actualStateOfWorld)
	if err != nil {
		return err
	}
	// Give an empty UniqueInstanceName so that this operation could be executed concurrently.
	return oe.pendingOperations.Run("" /* instanceName */, "" /* assemblyName */, instancesAreDeployedFunc)
}

//
// func (oe *operationExecutor) VerifyControllerDeployedInstance(
// 	instanceToMount InstanceToMount,
// 	nodeName types.NodeName,
// 	actualStateOfWorld ActualStateOfWorldDeployerUpdater) error {
// 	verifyControllerDeployedInstanceFunc, err :=
// 		oe.operationGenerator.GenerateVerifyControllerDeployedInstanceFunc(instanceToMount, nodeName, actualStateOfWorld)
// 	if err != nil {
// 		return err
// 	}
//
// 	return oe.pendingOperations.Run(
// 		instanceToMount.InstanceName, "" /* assemblyName */, verifyControllerDeployedInstanceFunc)
// }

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

// Package instance implements a controller to manage instance deploy and detach
// operations.
package deployment

import (
	"fmt"
	"net"
	"time"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	clientv1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
  "k8s.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/cache"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/populator"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/reconciler"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/statusupdater"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/util"
	"k8s.io/apimachinery/pkg/util/runtime"
	v1core "k8s.io/client-go/kubernetes/typed/core/v1"
	kcache "k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/pkg/instance"
	"gitlab.com/rioos/beedi/pkg/instance/util/operationexecutor"
  "gitlab.com/rioos/beedi/pkg/instance/util/cloudhelper"
)

// TimerConfig contains configuration of internal deploy/detach timers and
// should be used only to speed up tests. DefaultTimerConfig is the suggested
// timer configuration for production.
type TimerConfig struct {
	// ReconcilerLoopPeriod is the amount of time the reconciler loop waits
	// between successive executions
	ReconcilerLoopPeriod time.Duration

	// ReconcilerMaxWaitForUnmountDuration is the maximum amount of time the
	// deploy detach controller will wait for a instance to be safely unmounted
	// from its node. Once this time has expired, the controller will assume the
	// node or kubelet are unresponsive and will detach the instance anyway.
	ReconcilerMaxWaitForRollbackDuration time.Duration

	// DesiredStateOfWorldPopulatorLoopSleepPeriod is the amount of time the
	// DesiredStateOfWorldPopulator loop waits between successive executions
	DesiredStateOfWorldPopulatorLoopSleepPeriod time.Duration

	// DesiredStateOfWorldPopulatorListAssemblysRetryDuration is the amount of
	// time the DesiredStateOfWorldPopulator loop waits between list pods
	// calls.
	DesiredStateOfWorldPopulatorListAssemblysRetryDuration time.Duration
}

// DefaultTimerConfig is the default configuration of DeploymentService
// timers.
var DefaultTimerConfig TimerConfig = TimerConfig{
	ReconcilerLoopPeriod:                                   100 * time.Millisecond,
	ReconcilerMaxWaitForRollbackDuration:                   6 * time.Minute,
	DesiredStateOfWorldPopulatorLoopSleepPeriod:            1 * time.Minute,
	DesiredStateOfWorldPopulatorListAssemblysRetryDuration: 3 * time.Minute,
}

// DeploymentService defines the operations supported by this controller.
type DeploymentService interface {
	Run(stopCh <-chan struct{})
	GetDesiredStateOfWorld() cache.DesiredStateOfWorld
}

// NewDeploymentService returns a new instance of DeploymentService.
func NewDeploymentService(
	aranClient clientset.Interface,
	assemblyInformer coreinformers.AssemblyInformer,
	assemblyfactoryInformer coreinformers.AssemblyFactoryInformer,
	nodeInformer coreinformers.NodeInformer,
	cloud cloudprovider.Interface,
	plugins []instance.CloudPlugin,
	disableReconciliationSync bool,
	reconcilerSyncDuration time.Duration,
	timerConfig TimerConfig) (DeploymentService, error) {
	// TODO: The default resyncPeriod for shared informers is 12 hours, this is
	// unacceptable for the deployment service. For example, if a assembly is
	// skipped because the node it is scheduled to didn't set its annotation in
	// time, we don't want to have to wait 12hrs before processing the pod
	// again.
	// Luckily https://github.com/kubernetes/kubernetes/issues/23394 is being
	// worked on and will split resync in to resync and relist. Once that
	// happens the resync period can be set to something much faster (30
	// seconds).
	// If that issue is not resolved in time, then this controller will have to
	// consider some unappealing alternate options: use a non-shared informer
	// and set a faster resync period even if it causes relist, or requeue
	// dropped pods so they are continuously processed until it is accepted or
	// deleted (probably can't do this with sharedInformer), etc.
	adc := &deploymentService{
		aranClient:             aranClient,
		assemblyLister:         assemblyInformer.Lister(),
		assemblysSynced:        assemblyInformer.Informer().HasSynced,
		assemblyfactoryLister:  assemblyfactoryInformer.Lister(),
		assemblyfactorysSynced: assemblyfactoryInformer.Informer().HasSynced,
		nodeLister:             nodeInformer.Lister(),
		nodesSynced:            nodeInformer.Informer().HasSynced,
		cloud:                  cloud,
	}

	if err := adc.cloudPluginMgr.InitPlugins(plugins, adc); err != nil {
		return nil, fmt.Errorf("Could not initialize instance plugins for Deployment Controller: %+v", err)
	}

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})
	recorder := eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "deployment"})

	adc.desiredStateOfWorld = cache.NewDesiredStateOfWorld(&adc.cloudPluginMgr)
	adc.actualStateOfWorld = cache.NewActualStateOfWorld(&adc.cloudPluginMgr)
	adc.deployer =
		operationexecutor.NewOperationExecutor(operationexecutor.NewOperationGenerator(
			aranClient,
			&adc.cloudPluginMgr,
			recorder,
			false)) // flag for experimental binary check for instance mount
	// adc.nodeStatusUpdater = statusupdater.NewNodeStatusUpdater(
	// 	aranClient, nodeInformer.Lister(), adc.actualStateOfWorld)

	// Default these to values in options
	adc.reconciler = reconciler.NewReconciler(
		timerConfig.ReconcilerLoopPeriod,
		reconcilerSyncDuration,
		disableReconciliationSync,
		adc.desiredStateOfWorld,
		adc.actualStateOfWorld,
		adc.deployer,
		adc.nodeStatusUpdater,
		recorder)

	adc.desiredStateOfWorldPopulator = populator.NewDesiredStateOfWorldPopulator(
		timerConfig.DesiredStateOfWorldPopulatorLoopSleepPeriod,
		timerConfig.DesiredStateOfWorldPopulatorListAssemblysRetryDuration,
		assemblyfactoryInformer.Lister(),
		adc.desiredStateOfWorld,
		&adc.cloudPluginMgr)

	assemblyInformer.Informer().AddEventHandler(kcache.ResourceEventHandlerFuncs{
		AddFunc:    adc.assemblyFactoryAdd,
		UpdateFunc: adc.assemblyFactoryUpdate,
		DeleteFunc: adc.assemblyFactoryDelete,
	})

	// nodeInformer.Informer().AddEventHandler(kcache.ResourceEventHandlerFuncs{
	// 	AddFunc:    adc.nodeAdd,
	// 	UpdateFunc: adc.nodeUpdate,
	// 	DeleteFunc: adc.nodeDelete,
	// })

	return adc, nil
}

type deploymentService struct {
	// aranClient is the rio API client used by instancehost to communicate with
	// the API server.
	aranClient clientset.Interface

	assemblyLister corelisters.AssemblyLister

	assemblysSynced kcache.InformerSynced

	assemblyfactoryLister corelisters.AssemblyFactoryLister

	assemblyfactorysSynced kcache.InformerSynced

	nodeLister corelisters.NodeLister

	nodesSynced kcache.InformerSynced

	// cloud provider used by instance host
	cloud cloudprovider.Interface

	// cloudPluginMgr used to initialize and fetch cloud plugins
	cloudPluginMgr instance.CloudPluginMgr

	// desiredStateOfWorld is a data structure containing the desired state of
	// the world according to this controller: i.e. what nodes the controller
	// is managing, what instances it wants be deployed to these nodes, and which
	// pods are scheduled to those nodes referencing the instances.
	// The data structure is populated by the controller using a stream of node
	// and pod API server objects fetched by the informers.
	desiredStateOfWorld cache.DesiredStateOfWorld

	// actualStateOfWorld is a data structure containing the actual state of
	// the world according to this controller: i.e. which instances are deployed
	// to which nodes.
	// The data structure is populated upon successful completion of deploy and
	// detach actions triggered by the controller and a periodic sync with
	// storage providers for the "true" state of the world.
	actualStateOfWorld cache.ActualStateOfWorld

	// deployer is used to start asynchronous deploy and operations
	deployer operationexecutor.OperationExecutor

	// reconciler is used to run an asynchronous periodic loop to reconcile the
	// desiredStateOfWorld with the actualStateOfWorld by triggering deploy
	// operation using the deployer.
	reconciler reconciler.Reconciler

	// nodeStatusUpdater is used to update node status with the list of Instance launched
	// instances
	nodeStatusUpdater statusupdater.NodeStatusUpdater

	// desiredStateOfWorldPopulator runs an asynchronous periodic loop to
	// populate the current assemblys using asmInformer.
	desiredStateOfWorldPopulator populator.DesiredStateOfWorldPopulator

	// recorder is used to record events in the API server
	recorder record.EventRecorder
}

func (adc *deploymentService) Run(stopCh <-chan struct{}) {
	defer runtime.HandleCrash()

	glog.Infof("Starting deployment service")
	defer glog.Infof("Shutting down deployment service")

	if !controller.WaitForCacheSync("deployment", stopCh, adc.assemblysSynced, adc.nodesSynced, adc.assemblyfactorysSynced) {
		return
	}

	err := adc.populateActualStateOfWorld()
	if err != nil {
		glog.Errorf("Error populating the actual state of world: %v", err)
	}
	err = adc.populateDesiredStateOfWorld()
	if err != nil {
		glog.Errorf("Error populating the desired state of world: %v", err)
	}
	go adc.reconciler.Run(stopCh)
	go adc.desiredStateOfWorldPopulator.Run(stopCh)

	<-stopCh
}

// GetDesiredStateOfWorld returns desired state of world associated with controller
func (adc *deploymentService) GetDesiredStateOfWorld() cache.DesiredStateOfWorld {
	return adc.desiredStateOfWorld
}

func (adc *deploymentService) populateActualStateOfWorld() error {
	glog.V(5).Infof("Populating ActualStateOfworld")
	// nodes, err := adc.nodeLister.List(labels.Everything())
	// if err != nil {
	// 	return err
	// }
	//
	// for _, node := range nodes {
	// 	nodeName := types.NodeName(node.Name)
	// 	for _, deployedInstance := range node.Status.InstancesAttached {
	// 		uniqueName := deployedInstance.Name
	// 		// The nil InstanceSpec is safe only in the case the instance is not in use by any pod.
	// 		// In such a case it should be detached in the first reconciliation cycle and the
	// 		// instance spec is not needed to detach a instance. If the instance is used by a pod, it
	// 		// its spec can be: this would happen during in the populateDesiredStateOfWorld which
	// 		// scans the pods and updates their instances in the ActualStateOfWorld too.
	// 		err = adc.actualStateOfWorld.MarkInstanceAsAttached(uniqueName, nil /* InstanceSpec */, nodeName, deployedInstance.DevicePath)
	// 		if err != nil {
	// 			glog.Errorf("Failed to mark the instance as deployed: %v", err)
	// 			continue
	// 		}
	// 		adc.processInstancesInUse(nodeName, node.Status.InstancesInUse, true /* forceUnmount */)
	// 		adc.addNodeToDswp(node, types.NodeName(node.Name))
	// 	}
	// }
	return nil
}

func (adc *deploymentService) getNodeInstanceId(
	instanceName v1.UniqueInstanceName, nodeName types.NodeName) (string, error) {
	var devicePath string
	// var found bool
	// node, err := adc.nodeLister.Get(string(nodeName))
	// if err != nil {
	// 	return devicePath, err
	// }
	// for _, deployedInstance := range node.Status.InstancesAttached {
	// 	if instanceName == deployedInstance.Name {
	// 		devicePath = deployedInstance.DevicePath
	// 		found = true
	// 		break
	// 	}
	// }
	// if !found {
	// 	err = fmt.Errorf("Instance %s not found on node %s", instanceName, nodeName)
	// }

	return devicePath, nil
}

func (adc *deploymentService) populateDesiredStateOfWorld() error {
	glog.V(5).Infof("Populating DesiredStateOfworld")
		asmFactorys, err := adc.assemblyfactoryLister.List(labels.Everything())
		if err != nil {
			return err
		}

	for _, asmfactory := range asmFactorys {
		asmFactoryToAdd := asmfactory
		adc.assemblyFactoryAdd(&asmFactoryToAdd)
		for _, assembly := range asmFactoryToAdd.Spec.Assemblys {
			// The instance specs present in the ActualStateOfWorld are nil, let's replace those
			// with the correct ones found on pods. The present in the ASW with no corresponding
			// pod will be detached and the spec is irrelevant.
			instanceSpec, err := util.CreateInstanceSpec(assembly, asmFactoryToAdd.Namespace /* listers*/)
			if err != nil {
				glog.Errorf(
					"Error creating spec for instance %q, pod %q/%q: %v",
					assembly.Name,
					asmFactoryToAdd.Namespace,
					asmFactoryToAdd.Name,
					err)
				continue
			}
			nodeName := types.NodeName(asmFactoryToAdd.Spec.NodeName)
			plugin, err := adc.cloudPluginMgr.FindDeployablePluginBySpec(instanceSpec)
			if err != nil || plugin == nil {
				glog.V(10).Infof(
					"Skipping instance %q for pod %q/%q: it does not implement deployer interface. err=%v",
					assembly.Name,
					asmFactoryToAdd.Namespace,
					asmFactoryToAdd.Name,
					err)
				continue
			}
			//give name as pluginName/instanceName as UniqueInstanceName type
			instanceName, err := cloudhelper.GetUniqueInstanceNameFromSpec(plugin, instanceSpec)
			if err != nil {
				glog.Errorf(
					"Failed to find unique name for instance %q, pod %q/%q: %v",
					assembly.Name,
					asmFactoryToAdd.Namespace,
					asmFactoryToAdd.Name,
					err)
				continue
			}
			if adc.actualStateOfWorld.InstanceNodeExists(instanceName, nodeName) {
				vmId, err := adc.getNodeInstanceId(instanceName, nodeName)
				if err != nil {
					glog.Errorf("Failed to find vm id : %v", err)
					continue
				}
				err = adc.actualStateOfWorld.MarkInstanceAsDeployed(instanceName, instanceSpec, nodeName, vmId)
				if err != nil {
					glog.Errorf("Failed to update instance spec for node %s: %v", nodeName, err)
				}
			}
		}
	}

	return nil
}

// // have to move to comman assembly factory List method
// func (adc *deploymentService) getAsmFactorys() (*[]v1.AssemblyFactory, error){
// 	asmFactorys, err := adc.assemblyfactoryLister.List(labels.Everything())
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	assemblys, err := adc.assemblyLister.List(labels.Everything())
// 	if err != nil {
// 		return nil, err
// 	}
// 	asms := make(map[types.UID]v1.Assembly)
//   for asm, _ := range assemblys {
//     asms[asm.UID] = asm
// 	}
//   for asmFac, _ := range asmFactorys {
// 		i_asms := make([]v1.Assembly,0)
//     for item, _ := range asmFac.Items {
// 			if asm, ok := asms[item.UID]; ok {
// 				  i_asms = append(i_asms, asm)
// 			}
// 		}
// 		asmFac.Spec.Assemblys = i_asms
// 	}
// 	return asmFactorys, nil
// }

func (adc *deploymentService) assemblyFactoryAdd(obj interface{}) {
	assemblyFactory, ok := obj.(*v1.AssemblyFactory)
	if assemblyFactory == nil || !ok {
		return
	}
	if assemblyFactory.Spec.NodeName == "" {
		// Ignore pods without NodeName, indicating they are not scheduled.
		return
	}

	instanceActionFlag := util.DetermineInstanceAction(
		assemblyFactory,
		adc.desiredStateOfWorld,
		true /* default instance action */)

	util.ProcessAssemblyFactoryInstances(assemblyFactory, instanceActionFlag, /* addInstances */
		adc.desiredStateOfWorld, &adc.cloudPluginMgr)
}

func (adc *deploymentService) assemblyFactoryUpdate(oldObj, newObj interface{}) {
	assemblyFactory, ok := newObj.(*v1.AssemblyFactory)
	if assemblyFactory == nil || !ok {
		return
	}
	if assemblyFactory.Spec.NodeName == "" {
		// Ignore pods without NodeName, indicating they are not scheduled.
		return
	}

	instanceActionFlag := util.DetermineInstanceAction(
		assemblyFactory,
		adc.desiredStateOfWorld,
		true /* default instance action */)

	util.ProcessAssemblyFactoryInstances(assemblyFactory, instanceActionFlag, /* addInstances */
		adc.desiredStateOfWorld, &adc.cloudPluginMgr)
}

func (adc *deploymentService) assemblyFactoryDelete(obj interface{}) {
	assemblyFactory, ok := obj.(*v1.AssemblyFactory)
	if assemblyFactory == nil || !ok {
		return
	}

	util.ProcessAssemblyFactoryInstances(assemblyFactory, false, /* addInstances */
		adc.desiredStateOfWorld, &adc.cloudPluginMgr)
}

// func (adc *deploymentService) nodeAdd(obj interface{}) {
// 	node, ok := obj.(*v1.Node)
// 	// TODO: investigate if nodeName is empty then if we can return
// 	// kubernetes/kubernetes/issues/37777
// 	if node == nil || !ok {
// 		return
// 	}
// 	nodeName := types.NodeName(node.Name)
// 	adc.nodeUpdate(nil, obj)
// 	// kubernetes/kubernetes/issues/37586
// 	// This is to workaround the case when a node add causes to wipe out
// 	// the deployed instances field. This function ensures that we sync with
// 	// the actual status.
// 	adc.actualStateOfWorld.SetNodeStatusUpdateNeeded(nodeName)
// }

// func (adc *deploymentService) nodeUpdate(oldObj, newObj interface{}) {
// 	node, ok := newObj.(*v1.Node)
// 	// TODO: investigate if nodeName is empty then if we can return
// 	if node == nil || !ok {
// 		return
// 	}
//
// 	nodeName := types.NodeName(node.Name)
// 	adc.addNodeToDswp(node, nodeName)
// 	adc.processInstancesInUse(nodeName, node.Status.InstancesInUse, false /* forceUnmount */)
// }
//
// func (adc *deploymentService) nodeDelete(obj interface{}) {
// 	node, ok := obj.(*v1.Node)
// 	if node == nil || !ok {
// 		return
// 	}
//
// 	nodeName := types.NodeName(node.Name)
// 	if err := adc.desiredStateOfWorld.DeleteNode(nodeName); err != nil {
// 		// This might happen during drain, but we still want it to appear in our logs
// 		glog.Infof("error removing node %q from desired-state-of-world: %v", nodeName, err)
// 	}
//
// 	adc.processInstancesInUse(nodeName, node.Status.InstancesInUse, false /* forceUnmount */)
// }

// // processInstancesInUse processes the list of instances marked as "in-use"
// // according to the specified Node's Status.InstancesInUse and updates the
// // corresponding instance in the actual state of the world to indicate that it is
// // mounted.
// func (adc *deploymentService) processInstancesInUse(
// 	nodeName types.NodeName, instancesInUse []v1.UniqueInstanceName, forceUnmount bool) {
// 	glog.V(4).Infof("processInstancesInUse for node %q", nodeName)
// 	for _, deployedInstance := range adc.actualStateOfWorld.GetAttachedInstancesForNode(nodeName) {
// 		mounted := false
// 		for _, instanceInUse := range instancesInUse {
// 			if deployedInstance.InstanceName == instanceInUse {
// 				mounted = true
// 				break
// 			}
// 		}
// 		err := adc.actualStateOfWorld.SetInstanceMountedByNode(
// 			deployedInstance.InstanceName, nodeName, mounted, forceUnmount)
// 		if err != nil {
// 			glog.Warningf(
// 				"SetInstanceMountedByNode(%q, %q, %q) returned an error: %v",
// 				deployedInstance.InstanceName, nodeName, mounted, err)
// 		}
// 	}
// }

// InstanceHost implementation
// This is an unfortunate requirement of the current factoring of instance plugin
// initializing code. It requires kubelet specific methods used by the mounting
// code to be implemented by all initializers even if the initializer does not
// do mounting (like this deploy/detach controller).
// Issue kubernetes/kubernetes/issues/14217 to fix this.
// func (adc *deploymentService) GetPluginDir(podUID string) string {
// 	return ""
// }
//
// func (adc *deploymentService) GetPodInstanceDir(podUID types.UID, pluginName, instanceName string) string {
// 	return ""
// }
//
// func (adc *deploymentService) GetPodPluginDir(podUID types.UID, pluginName string) string {
// 	return ""
// }

func (adc *deploymentService) GetAranClient() clientset.Interface {
	return adc.aranClient
}

func (adc *deploymentService) GetCloudProvider() cloudprovider.Interface {
	return adc.cloud
}

func (adc *deploymentService) GetHostName() string {
	return ""
}

func (adc *deploymentService) GetHostIP() (net.IP, error) {
	return nil, fmt.Errorf("GetHostIP() not supported by Deployment controller's InstanceHost implementation")
}

func (adc *deploymentService) GetNodeAllocatable() (v1.ResourceList, error) {
	return v1.ResourceList{}, nil
}

// func (adc *deploymentService) addNodeToDswp(node *v1.Node, nodeName types.NodeName) {
// 	if _, exists := node.Annotations[instancehelper.ControllerManagedAttachAnnotation]; exists {
// 		keepTerminatedPodInstances := false
//
// 		if t, ok := node.Annotations[instancehelper.KeepTerminatedPodInstancesAnnotation]; ok {
// 			keepTerminatedPodInstances = (t == "true")
// 		}
//
// 		// Node specifies annotation indicating it should be managed by deploy
// 		// detach controller. Add it to desired state of world.
// 		adc.desiredStateOfWorld.AddNode(nodeName, keepTerminatedPodInstances)
// 	}
// }

func (adc *deploymentService) GetNodeLabels() (map[string]string, error) {
	return nil, fmt.Errorf("GetNodeLabels() unsupported in Deployment controller")
}

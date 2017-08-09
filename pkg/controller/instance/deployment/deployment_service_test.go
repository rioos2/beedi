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

package deployment

//
// import (
// 	"fmt"
// 	"testing"
// 	"time"
//
// 	"k8s.io/api/core/v1"
// 	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
// 	"k8s.io/apimachinery/pkg/labels"
// 	"k8s.io/apimachinery/pkg/types"
// 	informers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions"
// 	"gitlab.com/rioos/beedi/pkg/controller"
// 	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/cache"
// 	controllerinstancetesting "gitlab.com/rioos/beedi/pkg/controller/instance/deployment/testing"
// )
//
// func Test_NewDeploymentService_Positive(t *testing.T) {
// 	// Arrange
// 	fakeKubeClient := controllerinstancetesting.CreateTestClient()
// 	informerFactory := informers.NewSharedInformerFactory(fakeKubeClient, controller.NoResyncPeriodFunc())
//
// 	// Act
// 	_, err := NewDeploymentService(
// 		fakeKubeClient,
// 		informerFactory.Core().V1().Assemblys(),
// 		informerFactory.Core().V1().Nodes(),
// 		informerFactory.Core().V1().PersistentInstanceClaims(),
// 		informerFactory.Core().V1().PersistentInstances(),
// 		nil, /* cloud */
// 		nil, /* plugins */
// 		false,
// 		5*time.Second,
// 		DefaultTimerConfig)
//
// 	// Assert
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: <%v>", err)
// 	}
// }
//
// func Test_DeploymentServiceStateOfWolrdPopulators_Positive(t *testing.T) {
// 	// Arrange
// 	fakeKubeClient := controllerinstancetesting.CreateTestClient()
// 	informerFactory := informers.NewSharedInformerFactory(fakeKubeClient, controller.NoResyncPeriodFunc())
// 	assemblyInformer := informerFactory.Core().V1().Assemblys()
// 	nodeInformer := informerFactory.Core().V1().Nodes()
// 	pvcInformer := informerFactory.Core().V1().PersistentInstanceClaims()
// 	pvInformer := informerFactory.Core().V1().PersistentInstances()
//
// 	adc := &deploymentService{
// 		aranClient:  fakeKubeClient,
// 		pvcLister:   pvcInformer.Lister(),
// 		pvcsSynced:  pvcInformer.Informer().HasSynced,
// 		pvLister:    pvInformer.Lister(),
// 		pvsSynced:   pvInformer.Informer().HasSynced,
// 		assemblyLister:   assemblyInformer.Lister(),
// 		assemblysSynced:  assemblyInformer.Informer().HasSynced,
// 		nodeLister:  nodeInformer.Lister(),
// 		nodesSynced: nodeInformer.Informer().HasSynced,
// 		cloud:       nil,
// 	}
//
// 	// Act
// 	plugins := controllerinstancetesting.CreateTestPlugin()
//
// 	if err := adc.instancePluginMgr.InitPlugins(plugins, adc); err != nil {
// 		t.Fatalf("Could not initialize instance plugins for Deploy/Detach Controller: %+v", err)
// 	}
//
// 	adc.actualStateOfWorld = cache.NewActualStateOfWorld(&adc.instancePluginMgr)
// 	adc.desiredStateOfWorld = cache.NewDesiredStateOfWorld(&adc.instancePluginMgr)
//
// 	err := adc.populateActualStateOfWorld()
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: <%v>", err)
// 	}
//
// 	err = adc.populateDesiredStateOfWorld()
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: %v", err)
// 	}
//
// 	// Test the ActualStateOfWorld contains all the node instances
// 	nodes, err := adc.nodeLister.List(labels.Everything())
// 	for _, node := range nodes {
// 		nodeName := types.NodeName(node.Name)
// 		for _, deployedInstance := range node.Status.InstancesDeployed {
// 			found := adc.actualStateOfWorld.InstanceNodeExists(deployedInstance.Name, nodeName)
// 			if !found {
// 				t.Fatalf("Run failed with error. Node %s, instance %s not found", nodeName, deployedInstance.Name)
// 			}
// 		}
// 	}
//
// 	assemblys, err := adc.assemblyLister.List(labels.Everything())
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: %v", err)
// 	}
// 	for _, assembly := range assemblys {
// 		uniqueName := fmt.Sprintf("%s/%s", controllerinstancetesting.TestPluginName, assembly.Spec.Instances[0].Name)
// 		nodeName := types.NodeName(assembly.Spec.NodeName)
// 		found := adc.desiredStateOfWorld.InstanceExists(v1.UniqueInstanceName(uniqueName), nodeName)
// 		if !found {
// 			t.Fatalf("Run failed with error. Instance %s, node %s not found in DesiredStateOfWorld",
// 				assembly.Spec.Instances[0].Name,
// 				assembly.Spec.NodeName)
// 		}
// 	}
// }
//
// func Test_DeploymentServiceRecovery(t *testing.T) {
// 	deploymentServiceRecoveryTestCase(t, []*v1.Assembly{}, []*v1.Assembly{})
// 	newAssembly1 := controllerinstancetesting.NewAssemblyWithInstance("newassembly-1", "instanceName2", "mynode-1")
// 	deploymentServiceRecoveryTestCase(t, []*v1.Assembly{newAssembly1}, []*v1.Assembly{})
// 	newAssembly1 = controllerinstancetesting.NewAssemblyWithInstance("newassembly-1", "instanceName2", "mynode-1")
// 	deploymentServiceRecoveryTestCase(t, []*v1.Assembly{}, []*v1.Assembly{newAssembly1})
// 	newAssembly1 = controllerinstancetesting.NewAssemblyWithInstance("newassembly-1", "instanceName2", "mynode-1")
// 	newAssembly2 := controllerinstancetesting.NewAssemblyWithInstance("newassembly-2", "instanceName3", "mynode-1")
// 	deploymentServiceRecoveryTestCase(t, []*v1.Assembly{newAssembly1}, []*v1.Assembly{newAssembly2})
// }
//
// func deploymentServiceRecoveryTestCase(t *testing.T, extraAssemblys1 []*v1.Assembly, extraAssemblys2 []*v1.Assembly) {
// 	fakeKubeClient := controllerinstancetesting.CreateTestClient()
// 	informerFactory := informers.NewSharedInformerFactory(fakeKubeClient, time.Second*1)
// 	//informerFactory := informers.NewSharedInformerFactory(fakeKubeClient, time.Second*1)
// 	plugins := controllerinstancetesting.CreateTestPlugin()
// 	nodeInformer := informerFactory.Core().V1().Nodes().Informer()
// 	assemblyInformer := informerFactory.Core().V1().Assemblys().Informer()
// 	var assemblysNum, extraAssemblysNum, nodesNum, i int
//
// 	stopCh := make(chan struct{})
//
// 	assemblys, err := fakeKubeClient.Core().Assemblys(v1.NamespaceAll).List(metav1.ListOptions{})
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: %v", err)
// 	}
//
// 	for _, assembly := range assemblys.Items {
// 		assemblyToAdd := assembly
// 		assemblyInformer.GetIndexer().Add(&assemblyToAdd)
// 		assemblysNum++
// 	}
// 	nodes, err := fakeKubeClient.Core().Nodes().List(metav1.ListOptions{})
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: %v", err)
// 	}
// 	for _, node := range nodes.Items {
// 		nodeToAdd := node
// 		nodeInformer.GetIndexer().Add(&nodeToAdd)
// 		nodesNum++
// 	}
//
// 	informerFactory.Start(stopCh)
//
// 	if !controller.WaitForCacheSync("deploy detach", stopCh,
// 		informerFactory.Core().V1().Assemblys().Informer().HasSynced,
// 		informerFactory.Core().V1().Nodes().Informer().HasSynced) {
// 		t.Fatalf("Error waiting for the informer caches to sync")
// 	}
//
// 	// Make sure the nodes and assemblys are in the inforer cache
// 	i = 0
// 	nodeList, err := informerFactory.Core().V1().Nodes().Lister().List(labels.Everything())
// 	for len(nodeList) < nodesNum {
// 		if err != nil {
// 			t.Fatalf("Error getting list of nodes %v", err)
// 		}
// 		if i > 100 {
// 			t.Fatalf("Time out while waiting for the node informer sync: found %d nodes, expected %d nodes", len(nodeList), nodesNum)
// 		}
// 		time.Sleep(100 * time.Millisecond)
// 		nodeList, err = informerFactory.Core().V1().Nodes().Lister().List(labels.Everything())
// 		i++
// 	}
// 	i = 0
// 	assemblyList, err := informerFactory.Core().V1().Assemblys().Lister().List(labels.Everything())
// 	for len(assemblyList) < assemblysNum {
// 		if err != nil {
// 			t.Fatalf("Error getting list of nodes %v", err)
// 		}
// 		if i > 100 {
// 			t.Fatalf("Time out while waiting for the assembly informer sync: found %d assemblys, expected %d assemblys", len(assemblyList), assemblysNum)
// 		}
// 		time.Sleep(100 * time.Millisecond)
// 		assemblyList, err = informerFactory.Core().V1().Assemblys().Lister().List(labels.Everything())
// 		i++
// 	}
//
// 	// Create the controller
// 	adcObj, err := NewDeploymentService(
// 		fakeKubeClient,
// 		informerFactory.Core().V1().Assemblys(),
// 		informerFactory.Core().V1().Nodes(),
// 		informerFactory.Core().V1().PersistentInstanceClaims(),
// 		informerFactory.Core().V1().PersistentInstances(),
// 		nil, /* cloud */
// 		plugins,
// 		false,
// 		1*time.Second,
// 		DefaultTimerConfig)
//
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: <%v>", err)
// 	}
//
// 	adc := adcObj.(*deploymentService)
//
// 	// Populate ASW
// 	err = adc.populateActualStateOfWorld()
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: <%v>", err)
// 	}
//
// 	for _, newAssembly := range extraAssemblys1 {
// 		// Add a new assembly between ASW and DSW ppoulators
// 		_, err = adc.aranClient.Core().Assemblys(newAssembly.ObjectMeta.Namespace).Create(newAssembly)
// 		if err != nil {
// 			t.Fatalf("Run failed with error. Failed to create a new assembly: <%v>", err)
// 		}
// 		extraAssemblysNum++
// 		assemblyInformer.GetIndexer().Add(newAssembly)
//
// 	}
//
// 	// Populate DSW
// 	err = adc.populateDesiredStateOfWorld()
// 	if err != nil {
// 		t.Fatalf("Run failed with error. Expected: <no error> Actual: %v", err)
// 	}
//
// 	for _, newAssembly := range extraAssemblys2 {
// 		// Add a new assembly between DSW ppoulator and reconciler run
// 		_, err = adc.aranClient.Core().Assemblys(newAssembly.ObjectMeta.Namespace).Create(newAssembly)
// 		if err != nil {
// 			t.Fatalf("Run failed with error. Failed to create a new assembly: <%v>", err)
// 		}
// 		extraAssemblysNum++
// 		assemblyInformer.GetIndexer().Add(newAssembly)
// 	}
//
// 	go adc.reconciler.Run(stopCh)
// 	go adc.desiredStateOfWorldPopulator.Run(stopCh)
// 	defer close(stopCh)
//
// 	time.Sleep(time.Second * 1) // Wait so the reconciler calls sync at least once
//
// 	testPlugin := plugins[0].(*controllerinstancetesting.TestPlugin)
// 	for i = 0; i <= 10; i++ {
// 		var deployedInstancesNum int = 0
// 		var detachedInstancesNum int = 0
//
// 		time.Sleep(time.Second * 1) // Wait for a second
// 		for _, instanceList := range testPlugin.GetDeployedInstances() {
// 			deployedInstancesNum += len(instanceList)
// 		}
// 		for _, instanceList := range testPlugin.GetDetachedInstances() {
// 			detachedInstancesNum += len(instanceList)
// 		}
//
// 		// All the "extra assemblys" should result in instance to be deployed, the assemblys all share one instance
// 		// which should be deployed (+1), the instances found only in the nodes status should be detached
// 		if deployedInstancesNum == 1+extraAssemblysNum && detachedInstancesNum == nodesNum {
// 			break
// 		}
// 		if i == 10 { // 10 seconds time out
// 			t.Fatalf("Waiting for the instances to deploy/detach timed out: deployed %d (expected %d); detached %d (%d)",
// 				deployedInstancesNum, 1+extraAssemblysNum, detachedInstancesNum, nodesNum)
// 		}
// 	}
//
// 	if testPlugin.GetErrorEncountered() {
// 		t.Fatalf("Fatal error encountered in the testing instance plugin")
// 	}
//
// }

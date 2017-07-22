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

package cloud

/*
import (
	"fmt"
	"time"

	"github.com/golang/glog"

	// "k8s.io/api/core/v1"
	clientv1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/apimachinery/pkg/types"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	v1core "k8s.io/client-go/kubernetes/typed/core/v1"
	"k8s.io/client-go/tools/cache"
	"k8s.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/pkg/api"
	//nodeutilv1 "gitlab.com/rioos/beedi/pkg/api/v1/node"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core/v1"
	//clientretry "gitlab.com/rioos/beedi/pkg/client/retry"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
//	kubeletapis "gitlab.com/rioos/beedi/pkg/kubelet/apis"
	//nodeutil "gitlab.com/rioos/beedi/pkg/util/node"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
)

// var UpdateNodeSpecBackoff = wait.Backoff{
// 	Steps:    20,
// 	Duration: 50 * time.Millisecond,
// 	Jitter:   1.0,
// }

type CloudDeploymentController struct {
	assemblyInformer coreinformers.AssemblyInformer
	kubeClient   clientset.Interface
	recorder     record.EventRecorder

	cloud cloudprovider.Interface

	// Value controlling NodeController monitoring period, i.e. how often does NodeController
	// check node status posted from kubelet. This value should be lower than nodeMonitorGracePeriod
	// set in controller-manager
	asmMonitorPeriod time.Duration

	asmStatusUpdateFrequency time.Duration
}

// const (
// 	// nodeStatusUpdateRetry controls the number of retries of writing NodeStatus update.
// 	nodeStatusUpdateRetry = 5
//
// 	// The amount of time the nodecontroller should sleep between retrying NodeStatus updates
// 	retrySleepTime = 20 * time.Millisecond
// )

// NewCloudDeploymentController creates a CloudDeploymentController object
func NewCloudDeploymentController(
	assemblyInformer coreinformers.AssemblyInformer,
	kubeClient clientset.Interface,
	cloud cloudprovider.Interface,
	asmMonitorPeriod time.Duration,
	asmStatusUpdateFrequency time.Duration) *CloudDeploymentController {

	eventBroadcaster := record.NewBroadcaster()
	recorder := eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "cloudcontrollermanager"})
	eventBroadcaster.StartLogging(glog.Infof)
	if kubeClient != nil {
		glog.V(0).Infof("Sending events to api server.")
		eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(kubeClient.CoreV1().RESTClient()).Events("")})
	} else {
		glog.V(0).Infof("No api server defined - no events will be sent to API server.")
	}

	cdc := &CloudDeploymentController{
		assemblyInformer:          assemblyInformer,
		kubeClient:                kubeClient,
		recorder:                  recorder,
		cloud:                     cloud,
		asmMonitorPeriod:          asmMonitorPeriod,
		asmStatusUpdateFrequency:  asmStatusUpdateFrequency,
	}

	assemblyInformer.Informer().AddEventHandler(cache.ResourceEventHandlerFuncs{
		AddFunc: cdc.AddCloudNode,
	})
	  fmt.Println("Update NodeStatus   call :")
    cdc.UpdateNodeStatus()
	return cdc
}


func (cdc *CloudDeploymentController) AddCloudNode(obj interface{}) {

}
// This controller deletes a node if kubelet is not reporting
// and the node is gone from the cloud provider.
func (cdc *CloudDeploymentController) Run() {
	defer utilruntime.HandleCrash()

	// The following loops run communicate with the APIServer with a worst case complexity
	// of O(num_assemblys) per cycle. These functions are justified here because these events fire
	// very infrequently. DO NOT MODIFY this to perform frequent operations.

	// Start a loop to periodically update the node addresses obtained from the cloud
	go wait.Until(cdc.UpdateNodeStatus, cdc.asmStatusUpdateFrequency, wait.NeverStop)

	// Start a loop to periodically check if any assemblys have been deleted from cloudprovider
	go wait.Until(cdc.MonitorNode, cdc.asmMonitorPeriod, wait.NeverStop)
}

// UpdateNodeStatus updates the node status, such as node addresses
func (cdc *CloudDeploymentController) UpdateNodeStatus() {
	// instances, ok := cdc.cloud.Instances()
	// if !ok {
	// 	utilruntime.HandleError(fmt.Errorf("failed to get instances from cloud provider"))
	// 	return
	// }
 fmt.Println("Update NodeStatus start :")
 curNode, err := cdc.kubeClient.CoreV1().Assemblys().Get("myasm", metav1.GetOptions{})

 fmt.Println("   ",curNode)
 curasm := &clientv1.Assembly{Id:"asdf"}
     _, err = cdc.kubeClient.CoreV1().Assemblys().Create(curasm)

		 _, err = cdc.kubeClient.CoreV1().Assemblys().UpdateStatus(curasm)

	assemblys, err := cdc.kubeClient.CoreV1().Assemblys().List(metav1.ListOptions{})
	if err != nil {
		glog.Errorf("Error monitoring node status: %v", err)
		return
	}

	for i := range assemblys.Items {
		fmt.Println("******    asm item ",i,"  :",assemblys.Items[i])
		//cdc.updateNodeAddress(&assemblys.Items[i], instances)
	}
}

// Monitor node queries the cloudprovider for non-ready assemblys and deletes them
// if they cannot be found in the cloud provider
func (cdc *CloudDeploymentController) MonitorNode() {
	instances, ok := cdc.cloud.Nodes()
	if !ok {
		utilruntime.HandleError(fmt.Errorf("failed to get instances from cloud provider"))
		return
	}


	assemblys, err := cdc.kubeClient.CoreV1().Assemblys().List(metav1.ListOptions{})
	if err != nil {
		glog.Errorf("Error monitoring node status: %v", err)
		return
	}
  fmt.Println(instances, "     ", assemblys)
	// for i := range assemblys.Items {
	// 	var currentReadyCondition *v1.NodeCondition
	// 	node := &assemblys.Items[i]
	// 	// Try to get the current node status
	// 	// If node status is empty, then kubelet has not posted ready status yet. In this case, process next node
	// 	for rep := 0; rep < nodeStatusUpdateRetry; rep++ {
	// 		_, currentReadyCondition = nodeutilv1.GetNodeCondition(&node.Status, v1.NodeReady)
	// 		if currentReadyCondition != nil {
	// 			break
	// 		}
	// 		name := node.Name
	// 		node, err = cdc.kubeClient.CoreV1().Nodes().Get(name, metav1.GetOptions{})
	// 		if err != nil {
	// 			glog.Errorf("Failed while getting a Node to retry updating NodeStatus. Probably Node %s was deleted.", name)
	// 			break
	// 		}
	// 		time.Sleep(retrySleepTime)
	// 	}
	// 	if currentReadyCondition == nil {
	// 		glog.Errorf("Update status of Node %v from CloudDeploymentController exceeds retry count.", node.Name)
	// 		continue
	// 	}
	// 	// If the known node status says that Node is NotReady, then check if the node has been removed
	// 	// from the cloud provider. If node cannot be found in cloudprovider, then delete the node immediately
	// 	if currentReadyCondition != nil {
	// 		if currentReadyCondition.Status != v1.ConditionTrue {
	// 			// Check with the cloud provider to see if the node still exists. If it
	// 			// doesn't, delete the node immediately.
	// 			if _, err := instances.ExternalID(types.NodeName(node.Name)); err != nil {
	// 				if err == cloudprovider.InstanceNotFound {
	// 					glog.V(2).Infof("Deleting node no longer present in cloud provider: %s", node.Name)
	// 					ref := &v1.ObjectReference{
	// 						Kind:      "Node",
	// 						Name:      node.Name,
	// 						UID:       types.UID(node.UID),
	// 						Namespace: "",
	// 					}
	// 					glog.V(2).Infof("Recording %s event message for node %s", "DeletingNode", node.Name)
	// 					cdc.recorder.Eventf(ref, v1.EventTypeNormal, fmt.Sprintf("Deleting Node %v because it's not present according to cloud provider", node.Name), "Node %s event: %s", node.Name, "DeletingNode")
	// 					go func(nodeName string) {
	// 						defer utilruntime.HandleCrash()
	// 						if err := cdc.kubeClient.CoreV1().Nodes().Delete(node.Name, nil); err != nil {
	// 							glog.Errorf("unable to delete node %q: %v", node.Name, err)
	// 						}
	// 					}(node.Name)
	// 				}
	// 				glog.Errorf("Error getting node data from cloud: %v", err)
	// 			}
	// 		}
	// 	}
	// }
}
//
// // This processes assemblys that were added into the cluster, and cloud initializea them if appropriate
// func (cdc *CloudDeploymentController) AddCloudNode(obj interface{}) {
// 	node := obj.(*v1.Node)
//
// 	instances, ok := cdc.cloud.Instances()
// 	if !ok {
// 		utilruntime.HandleError(fmt.Errorf("failed to get instances from cloud provider"))
// 		return
// 	}
//
// 	cloudTaint := getCloudTaint(node.Spec.Taints)
// 	if cloudTaint == nil {
// 		glog.V(2).Infof("This node %s is registered without the cloud taint. Will not process.", node.Name)
// 		return
// 	}
//
// 	err := clientretry.RetryOnConflict(UpdateNodeSpecBackoff, func() error {
// 		curNode, err := cdc.kubeClient.CoreV1().Nodes().Get(node.Name, metav1.GetOptions{})
// 		if err != nil {
// 			return err
// 		}
//
// 		nodeAddresses, err := getNodeAddressesByProviderIDOrName(instances, curNode)
// 		if err != nil {
// 			glog.Errorf("%v", err)
// 			return nil
// 		}
//
// 		// If user provided an IP address, ensure that IP address is found
// 		// in the cloud provider before removing the taint on the node
// 		if nodeIP, ok := ensureNodeProvidedIPExists(curNode, nodeAddresses); ok {
// 			if nodeIP == nil {
// 				glog.Errorf("failed to get specified nodeIP in cloudprovider")
// 				return nil
// 			}
// 		}
//
// 		if instanceType, err := getInstanceTypeByProviderIDOrName(instances, curNode); err != nil {
// 			glog.Errorf("%v", err)
// 			return err
// 		} else if instanceType != "" {
// 			glog.Infof("Adding node label from cloud provider: %s=%s", kubeletapis.LabelInstanceType, instanceType)
// 			curNode.ObjectMeta.Labels[kubeletapis.LabelInstanceType] = instanceType
// 		}
//
// 		// TODO(wlan0): Move this logic to the route controller using the node taint instead of condition
// 		// Since there are node taints, do we still need this?
// 		// This condition marks the node as unusable until routes are initialized in the cloud provider
// 		if cdc.cloud.ProviderName() == "gce" {
// 			curNode.Status.Conditions = append(node.Status.Conditions, v1.NodeCondition{
// 				Type:               v1.NodeNetworkUnavailable,
// 				Status:             v1.ConditionTrue,
// 				Reason:             "NoRouteCreated",
// 				Message:            "Node created without a route",
// 				LastTransitionTime: metav1.Now(),
// 			})
// 		}
//
// 		if zones, ok := cdc.cloud.Zones(); ok {
// 			zone, err := zones.GetZone()
// 			if err != nil {
// 				return fmt.Errorf("failed to get zone from cloud provider: %v", err)
// 			}
// 			if zone.FailureDomain != "" {
// 				glog.Infof("Adding node label from cloud provider: %s=%s", kubeletapis.LabelZoneFailureDomain, zone.FailureDomain)
// 				curNode.ObjectMeta.Labels[kubeletapis.LabelZoneFailureDomain] = zone.FailureDomain
// 			}
// 			if zone.Region != "" {
// 				glog.Infof("Adding node label from cloud provider: %s=%s", kubeletapis.LabelZoneRegion, zone.Region)
// 				curNode.ObjectMeta.Labels[kubeletapis.LabelZoneRegion] = zone.Region
// 			}
// 		}
//
// 		curNode.Spec.Taints = excludeTaintFromList(curNode.Spec.Taints, *cloudTaint)
//
// 		_, err = cdc.kubeClient.CoreV1().Nodes().Update(curNode)
// 		if err != nil {
// 			return err
// 		}
// 		// After adding, call UpdateNodeAddress to set the CloudProvider provided IPAddresses
// 		// So that users do not see any significant delay in IP addresses being filled into the node
// 		cdc.updateNodeAddress(curNode, instances)
// 		return nil
// 	})
// 	if err != nil {
// 		utilruntime.HandleError(err)
// 		return
// 	}
// }
//
// func getCloudTaint(taints []v1.Taint) *v1.Taint {
// 	for _, taint := range taints {
// 		if taint.Key == algorithm.TaintExternalCloudProvider {
// 			return &taint
// 		}
// 	}
// 	return nil
// }
//
// func excludeTaintFromList(taints []v1.Taint, toExclude v1.Taint) []v1.Taint {
// 	newTaints := []v1.Taint{}
// 	for _, taint := range taints {
// 		if toExclude.MatchTaint(&taint) {
// 			continue
// 		}
// 		newTaints = append(newTaints, taint)
// 	}
// 	return newTaints
// }
//
// func getNodeAddressesByProviderIDOrName(instances cloudprovider.Instances, node *v1.Node) ([]v1.NodeAddress, error) {
// 	nodeAddresses, err := instances.NodeAddressesByProviderID(node.Spec.ProviderID)
// 	if err != nil {
// 		providerIDErr := err
// 		nodeAddresses, err = instances.NodeAddresses(types.NodeName(node.Name))
// 		if err != nil {
// 			return nil, fmt.Errorf("NodeAddress: Error fetching by providerID: %v Error fetching by NodeName: %v", providerIDErr, err)
// 		}
// 	}
// 	return nodeAddresses, nil
// }
//
// func nodeAddressesChangeDetected(addressSet1, addressSet2 []v1.NodeAddress) bool {
// 	if len(addressSet1) != len(addressSet2) {
// 		return true
// 	}
// 	addressMap1 := map[v1.NodeAddressType]string{}
// 	addressMap2 := map[v1.NodeAddressType]string{}
//
// 	for i := range addressSet1 {
// 		addressMap1[addressSet1[i].Type] = addressSet1[i].Address
// 		addressMap2[addressSet2[i].Type] = addressSet2[i].Address
// 	}
//
// 	for k, v := range addressMap1 {
// 		if addressMap2[k] != v {
// 			return true
// 		}
// 	}
// 	return false
// }
//
// func ensureNodeProvidedIPExists(node *v1.Node, nodeAddresses []v1.NodeAddress) (*v1.NodeAddress, bool) {
// 	var nodeIP *v1.NodeAddress
// 	nodeIPExists := false
// 	if providedIP, ok := node.ObjectMeta.Annotations[kubeletapis.AnnotationProvidedIPAddr]; ok {
// 		nodeIPExists = true
// 		for i := range nodeAddresses {
// 			if nodeAddresses[i].Address == providedIP {
// 				nodeIP = &nodeAddresses[i]
// 				break
// 			}
// 		}
// 	}
// 	return nodeIP, nodeIPExists
// }
//
// func getInstanceTypeByProviderIDOrName(instances cloudprovider.Instances, node *v1.Node) (string, error) {
// 	instanceType, err := instances.InstanceTypeByProviderID(node.Spec.ProviderID)
// 	if err != nil {
// 		providerIDErr := err
// 		instanceType, err = instances.InstanceType(types.NodeName(node.Name))
// 		if err != nil {
// 			return "", fmt.Errorf("InstanceType: Error fetching by providerID: %v Error fetching by NodeName: %v", providerIDErr, err)
// 		}
// 	}
// 	return instanceType, err
// }
*/

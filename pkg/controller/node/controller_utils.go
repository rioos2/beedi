/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package node

import (
	"fmt"
	"strings"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"

	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	nodepkg "gitlab.com/rioos/beedi/pkg/util/node"
	utilversion "gitlab.com/rioos/beedi/pkg/util/version"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"

	"github.com/golang/glog"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
)

// updateTaintAssemblys will update as NotTaint all assemblys from master running on given node, and return true
// if any assemblys were deleted, or were found pending deletion.
func updateTaintAssemblys(aranClient clientset.Interface, assemblyInformer coreinformers.AssemblyInformer, recorder record.EventRecorder, nodeName, nodeUID string) (bool, error) {
	remaining := false
	nodeAssemblys := []*v1.Assembly{}
	assemblyLister := assemblyInformer.Lister()
	assemblys, err := assemblyLister.Assemblys("").List(labels.Everything())
	for _, assembly := range assemblys {
		if assembly.Metadata[v1.RioosAssemblyNode] == nodeUID {
			nodeAssemblys = append(nodeAssemblys, assembly)
		}
	}

	if err != nil {
		return remaining, fmt.Errorf("Failed to get assemblys err:%v", err)
	}
	var updateErrList []error

	if len(nodeAssemblys) > 0 {
		recordNodeEvent(recorder, nodeName, nodeUID, v1.EventTypeNormal, "EvictingAllAssemblys", fmt.Sprintf("Evicting all Assemblys from Node %v.", nodeName))
	}

	for _, assembly := range nodeAssemblys {
		// Defensive check, also needed for tests.
		if assembly.GetNodeID() != nodeUID {
			continue
		}

		// Set reason and message in the assembly object.
		if _, err = setAssemblyTerminationReason(aranClient, assembly, nodeName); err != nil {
			if errors.IsConflict(err) {
				updateErrList = append(updateErrList,
					fmt.Errorf("update status failed for assembly %q: %v", format.Assembly(assembly), err))
				continue
			}
		}
		// if the assembly has already been marked for deletion, we still return true that there are remaining assemblys.
		if assembly.DeletionGracePeriodSeconds != nil {
			remaining = true
			continue
		}

		glog.V(2).Infof("Starting deletion of assembly %v/%v", assembly.Namespace, assembly.Name)
		recorder.Eventf(assembly, nil, v1.EventTypeNormal, "NodeControllerEviction", "Marking for deletion Assembly %s from Node %s", assembly.Name, nodeName)
		if _, err := aranClient.Core().Assemblys().Update(assembly); err != nil {
			return false, err
		}
	}

	if len(updateErrList) > 0 {
		return false, utilerrors.NewAggregate(updateErrList)
	}

	return remaining, nil
}

// setAssemblyTerminationReason attempts to set a reason and message in the assembly status, updates it in the apiserver,
// and returns an error if it encounters one.
func setAssemblyTerminationReason(aranClient clientset.Interface, assembly *v1.Assembly, nodeName string) (*v1.Assembly, error) {
	if assembly.Status.Phase == v1.AssemblyUnknown && assembly.Status.Reason == nodepkg.NodeUnreachableAssemblyReason {
		return assembly, nil
	}

	assembly.Status.Phase = v1.AssemblyUnknown
	assembly.Status.Reason = nodepkg.NodeUnreachableAssemblyReason
	assembly.Status.Message = fmt.Sprintf(nodepkg.NodeUnreachableAssemblyMessage, nodeName, assembly.Name)

	var updatedAssembly *v1.Assembly
	var err error
	if updatedAssembly, err = aranClient.Core().Assemblys().UpdateStatus(assembly); err != nil {
		return nil, err
	}
	return updatedAssembly, nil
}

func forcefullyDeleteAssembly(c clientset.Interface, assembly *v1.Assembly) error {
	var zero int64
	glog.Infof("NodeController is force deleting Assembly: %v:%v", assembly.Namespace, assembly.Name)
	err := c.Core().Assemblys().Delete(assembly.Id, &metav1.DeleteOptions{GracePeriodSeconds: &zero})
	if err == nil {
		glog.V(4).Infof("forceful deletion of %s succeeded", assembly.Name)
	}
	return err
}

// forcefullyDeleteNode immediately the node. The assemblys on the node are cleaned
// up by the assemblyGC.
func forcefullyDeleteNode(aranClient clientset.Interface, nodeName string) error {
	if err := aranClient.Core().Nodes().Delete(nodeName, nil); err != nil {
		return fmt.Errorf("unable to delete node %q: %v", nodeName, err)
	}
	return nil
}

// maybeDeleteTerminatingAssembly non-gracefully deletes assemblys that are terminating
// that should not be gracefully terminated.
func (nc *NodeController) maybeDeleteTerminatingAssembly(obj interface{}) {
	assembly, ok := obj.(*v1.Assembly)
	if !ok {
		tombstone, ok := obj.(cache.DeletedFinalStateUnknown)
		if !ok {
			glog.Errorf("Couldn't get object from tombstone %#v", obj)
			return
		}
		assembly, ok = tombstone.Obj.(*v1.Assembly)
		if !ok {
			glog.Errorf("Tombstone contained object that is not a Assembly %#v", obj)
			return
		}
	}

	// consider only terminating assemblys
	if assembly.DeletionTimestamp == nil {
		return
	}

	node, err := nc.nodeLister.Get(assembly.GetNodeID())
	// if there is no such node, do nothing and let the assemblyGC clean it up.
	if errors.IsNotFound(err) {
		return
	}
	if err != nil {
		// this can only happen if the Store.KeyFunc has a problem creating
		// a key for the assembly. If it happens once, it will happen again so
		// don't bother requeuing the assembly.
		utilruntime.HandleError(err)
		return
	}

	// delete terminating assemblys that have been scheduled on
	// nodes that do not support graceful termination
	// TODO(mikedanese): this can be removed when we no longer
	// guarantee backwards compatibility of master API to nodelets with
	// versions less than 1.1.0
	v, err := utilversion.ParseSemantic(node.Status.NodeInfo.NodeletVersion)
	if err != nil {
		glog.V(0).Infof("Couldn't parse version %q of node: %v", node.Status.NodeInfo.NodeletVersion, err)
		utilruntime.HandleError(nc.forcefullyDeleteAssembly(assembly))
		return
	}
	if v.LessThan(gracefulDeletionVersion) {
		utilruntime.HandleError(nc.forcefullyDeleteAssembly(assembly))
		return
	}
}

// update ready status of all assemblys running on given node from master
// return true if success
func markAllAssemblysNotReady(aranClient clientset.Interface, node *v1.Node) error {
	// Don't set assemblys to NotReady if the nodelet is running a version that
	// doesn't understand how to correct readiness.
	// TODO: Remove this check when we no longer guarantee backward compatibility
	// with node versions < 1.2.0.
	if nodeRunningOutdatedNodelet(node) {
		return nil
	}
	nodeName := node.Name
	glog.V(2).Infof("Update ready status of assemblys on node [%v]", nodeName)
	opts := metav1.ListOptions{FieldSelector: fields.OneTermEqualSelector(api.AssemblyHostField, nodeName).String()}
	assemblys, err := aranClient.Core().Assemblys().List(opts)
	if err != nil {
		return err
	}

	errMsg := []string{}
	for _, asm := range assemblys.Items {
		assembly := new(v1.Assembly)
		*assembly = asm
		// Defensive check, also needed for tests.
		if assembly.GetNodeID() != nodeName {
			continue
		}

		for i, cond := range assembly.Status.Conditions {
			if cond.ConditionType == v1.AssemblyReady {
				assembly.Status.Conditions[i].Status = v1.ConditionFalse
				glog.V(2).Infof("Updating ready status of assembly %v to false", assembly.Name)
				_, err := aranClient.Core().Assemblys().UpdateStatus(assembly)
				if err != nil {
					glog.Warningf("Failed to update status for assembly %q: %v", format.Assembly(assembly), err)
					errMsg = append(errMsg, fmt.Sprintf("%v", err))
				}
				break
			}
		}
	}
	if len(errMsg) == 0 {
		return nil
	}
	return fmt.Errorf("%v", strings.Join(errMsg, "; "))
}

// nodeRunningOutdatedNodelet returns true if the nodeletVersion reported
// in the nodeInfo of the given node is "outdated", meaning < 1.2.0.
// Older versions were inflexible and modifying assembly.Status directly through
// the apiserver would result in unexpected outcomes.
func nodeRunningOutdatedNodelet(node *v1.Node) bool {
	v, err := utilversion.ParseSemantic(node.Status.NodeInfo.NodeletVersion)
	if err != nil {
		glog.Errorf("couldn't parse version %q of node %v", node.Status.NodeInfo.NodeletVersion, err)
		return true
	}
	if v.LessThan(assemblyStatusReconciliationVersion) {
		glog.Infof("Node %v running nodelet at (%v) which is less than the minimum version that allows nodecontroller to mark assemblys NotReady (%v).", node.Name, v, assemblyStatusReconciliationVersion)
		return true
	}
	return false
}

func nodeExistsInCloudProvider(nodeName types.NodeName) (bool, error) {
	// instances, ok := cloud.Instances()
	// if !ok {
	// 	return false, fmt.Errorf("%v", ErrCloudInstance)
	// }
	// if _, err := instances.ExternalID(nodeName); err != nil {
	// 	if err == cloudprovider.InstanceNotFound {
	// 		return false, nil
	// 	}
	// 	return false, err
	// }
	return false, nil
}

func recordNodeEvent(recorder record.EventRecorder, nodeName, nodeUID, eventtype, reason, event string) {
	ref := &clientv1.ObjectReference{
		Kind:      "Node",
		Name:      nodeName,
		UID:       nodeUID,
		Namespace: "",
	}
	glog.V(2).Infof("Recording %s event message for node %s", event, nodeName)
	recorder.Eventf(ref, nil, eventtype, reason, "Node %s event: %s", nodeName, event)
}

func recordNodeStatusChange(recorder record.EventRecorder, node *v1.Node, new_status string) {
	ref := &clientv1.ObjectReference{
		Kind:      "Node",
		Name:      node.Name,
		UID:       node.UID,
		Namespace: "",
	}
	glog.V(2).Infof("Recording status change %s event message for node %s", new_status, node.Name)
	// TODO: This requires a transaction, either both node status is updated
	// and event is recorded or neither should happen, see issue #6055.
	recorder.Eventf(ref, nil, v1.EventTypeNormal, new_status, "Node %s status is now: %s", node.Name, new_status)
}

// Returns true in case of success and false otherwise
func swapNodeControllerTaint(aranClient clientset.Interface, taintToAdd, taintToRemove *v1.Taint, node *v1.Node) bool {
	taintToAdd.TimeAdded = metav1.Now().String()
	err := controller.AddOrUpdateTaintOnNode(aranClient, node.Name, taintToAdd)
	if err != nil {
		utilruntime.HandleError(
			fmt.Errorf(
				"unable to taint %v unresponsive Node %q: %v",
				taintToAdd.Key,
				node.Name,
				err))
		return false
	}
	glog.V(4).Infof("Added %v Taint to Node %v", taintToAdd, node.Name)

	err = controller.RemoveTaintOffNode(aranClient, node.Name, taintToRemove, node)
	if err != nil {
		utilruntime.HandleError(
			fmt.Errorf(
				"unable to remove %v unneeded taint from unresponsive Node %q: %v",
				taintToRemove.Key,
				node.Name,
				err))
		return false
	}
	glog.V(4).Infof("Made sure that Node %v has no %v Taint", node.Name, taintToRemove)
	return true
}

func createAddNodeHandler(f func(node *v1.Node) error) func(obj interface{}) {
	return func(originalObj interface{}) {
		obj, err := api.Scheme.DeepCopy(originalObj)
		if err != nil {
			utilruntime.HandleError(err)
			return
		}
		node := obj.(*v1.Node)

		if err := f(node); err != nil {
			utilruntime.HandleError(fmt.Errorf("Error while processing Node Delete: %v", err))
		}
	}
}

func createUpdateNodeHandler(f func(oldNode, newNode *v1.Node) error) func(oldObj, newObj interface{}) {
	return func(origOldObj, origNewObj interface{}) {
		oldObj, err := api.Scheme.DeepCopy(origOldObj)
		if err != nil {
			utilruntime.HandleError(err)
			return
		}
		newObj, err := api.Scheme.DeepCopy(origNewObj)
		if err != nil {
			utilruntime.HandleError(err)
			return
		}
		node := newObj.(*v1.Node)
		prevNode := oldObj.(*v1.Node)

		if err := f(prevNode, node); err != nil {
			utilruntime.HandleError(fmt.Errorf("Error while processing Node Add/Delete: %v", err))
		}
	}
}

func createDeleteNodeHandler(f func(node *v1.Node) error) func(obj interface{}) {
	return func(originalObj interface{}) {
		obj, err := api.Scheme.DeepCopy(originalObj)
		if err != nil {
			utilruntime.HandleError(err)
			return
		}

		node, isNode := obj.(*v1.Node)
		// We can get DeletedFinalStateUnknown instead of *v1.Node here and
		// we need to handle that correctly. #34692
		if !isNode {
			deletedState, ok := obj.(cache.DeletedFinalStateUnknown)
			if !ok {
				glog.Errorf("Received unexpected object: %v", obj)
				return
			}
			node, ok = deletedState.Obj.(*v1.Node)
			if !ok {
				glog.Errorf("DeletedFinalStateUnknown contained non-Node object: %v", deletedState.Obj)
				return
			}
		}

		if err := f(node); err != nil {
			utilruntime.HandleError(fmt.Errorf("Error while processing Node Add/Delete: %v", err))
		}
	}
}

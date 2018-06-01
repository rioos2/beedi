/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package node

import (
	"fmt"
	"sync"
	"time"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/api/helper"
	v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"

	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"

	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"

	"github.com/golang/glog"
)

const (
	nodeUpdateChannelSize     = 10
	assemblyUpdateChannelSize = 1
	retries                   = 5
)

// Needed to make workqueue work
type updateItemInterface interface{}

type nodeUpdateItem struct {
	oldNode   *v1.Node
	newNode   *v1.Node
	newTaints []v1.Taint
}

type assemblyUpdateItem struct {
	oldAssembly    *v1.Assembly
	newAssembly    *v1.Assembly
	newTolerations []v1.Toleration
}

// NoExecuteTaintManager listens to Taint/Toleration changes and is responsible for removing Assemblys
// from Nodes tainted with NoExecute Taints.
type NoExecuteTaintManager struct {
	client   clientset.Interface
	recorder record.EventRecorder

	taintEvictionQueue *TimedWorkerQueue
	// keeps a map from nodeName to all noExecute taints on that Node
	taintedNodesLock sync.Mutex
	taintedNodes     map[string][]v1.Taint

	nodeUpdateChannel     chan *nodeUpdateItem
	assemblyUpdateChannel chan *assemblyUpdateItem

	nodeUpdateQueue     workqueue.Interface
	assemblyUpdateQueue workqueue.Interface
}

func deleteAssemblyHandler(c clientset.Interface, emitEventFunc func(types.NamespacedName)) func(args *WorkArgs) error {
	return func(args *WorkArgs) error {
		name := args.NamespacedName.Name
		glog.V(0).Infof("NoExecuteTaintManager is deleting Assembly: %v", args.NamespacedName.String())
		if emitEventFunc != nil {
			emitEventFunc(args.NamespacedName)
		}
		var err error
		for i := 0; i < retries; i++ {
			err = c.Core().Assemblys().Delete(name, &metav1.DeleteOptions{})
			if err == nil {
				break
			}
			time.Sleep(10 * time.Millisecond)
		}
		return err
	}
}

func getNoExecuteTaints(taints []v1.Taint) []v1.Taint {
	result := []v1.Taint{}
	for i := range taints {
		if taints[i].Effect == v1.TaintEffectNoExecute {
			result = append(result, taints[i])
		}
	}
	return result
}

func getAssemblysAssignedToNode(c clientset.Interface, nodeName string) ([]v1.Assembly, error) {
	selector := fields.SelectorFromSet(fields.Set{"spec.nodeName": nodeName})
	assemblys, err := c.Core().Assemblys().List(metav1.ListOptions{
		FieldSelector: selector.String(),
		LabelSelector: labels.Everything().String(),
	})
	for i := 0; i < retries && err != nil; i++ {
		assemblys, err = c.Core().Assemblys().List(metav1.ListOptions{
			FieldSelector: selector.String(),
			LabelSelector: labels.Everything().String(),
		})
		time.Sleep(100 * time.Millisecond)
	}
	if err != nil {
		return []v1.Assembly{}, fmt.Errorf("Failed to get Assemblys assigned to node %v. Skipping update.", nodeName)
	}
	return assemblys.Items, nil
}

// getMinTolerationTime returns minimal toleration time from the given slice, or -1 if it's infinite.
func getMinTolerationTime(tolerations []v1.Toleration) time.Duration {
	minTolerationTime := int64(-1)
	if len(tolerations) == 0 {
		return 0
	}

	for i := range tolerations {
		if tolerations[i].TolerationSeconds != nil {
			tolerationSeconds := *(tolerations[i].TolerationSeconds)
			if tolerationSeconds <= 0 {
				return 0
			} else if tolerationSeconds < minTolerationTime || minTolerationTime == -1 {
				minTolerationTime = tolerationSeconds
			}
		}
	}

	return time.Duration(minTolerationTime) * time.Second
}

// NewNoExecuteTaintManager creates a new NoExecuteTaintManager that will use passed clientset to
// communicate with the API server.
func NewNoExecuteTaintManager(c clientset.Interface) *NoExecuteTaintManager {
	eventBroadcaster := record.NewBroadcaster()
	recorder := eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "controllermanager"})
	eventBroadcaster.StartLogging(glog.Infof)
	if c != nil {
		glog.V(0).Infof("Sending events to api server.")
		eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(c.Core().RESTClient()).Events("")})
	} else {
		glog.Fatalf("aranClient is nil when starting NodeController")
	}

	tm := &NoExecuteTaintManager{
		client:                c,
		recorder:              recorder,
		taintedNodes:          make(map[string][]v1.Taint),
		nodeUpdateChannel:     make(chan *nodeUpdateItem, nodeUpdateChannelSize),
		assemblyUpdateChannel: make(chan *assemblyUpdateItem, assemblyUpdateChannelSize),

		nodeUpdateQueue:     workqueue.New(),
		assemblyUpdateQueue: workqueue.New(),
	}
	tm.taintEvictionQueue = CreateWorkerQueue(deleteAssemblyHandler(c, tm.emitAssemblyDeletionEvent))

	return tm
}

// Run starts NoExecuteTaintManager which will run in loop until `stopCh` is closed.
func (tc *NoExecuteTaintManager) Run(stopCh <-chan struct{}) {
	glog.V(0).Infof("Starting NoExecuteTaintManager")
	// Functions that are responsible for taking work items out of the workqueues and putting them
	// into channels.
	go func(stopCh <-chan struct{}) {
		for {
			item, shutdown := tc.nodeUpdateQueue.Get()
			if shutdown {
				break
			}
			nodeUpdate := item.(*nodeUpdateItem)
			select {
			case <-stopCh:
				break
			case tc.nodeUpdateChannel <- nodeUpdate:
			}
		}
	}(stopCh)

	go func(stopCh <-chan struct{}) {
		for {
			item, shutdown := tc.assemblyUpdateQueue.Get()
			if shutdown {
				break
			}
			assemblyUpdate := item.(*assemblyUpdateItem)
			select {
			case <-stopCh:
				break
			case tc.assemblyUpdateChannel <- assemblyUpdate:
			}
		}
	}(stopCh)

	// When processing events we want to prioritize Node updates over Assembly updates,
	// as NodeUpdates that interest NoExecuteTaintManager should be handled as soon as possible -
	// we don't want user (or system) to wait until AssemblyUpdate queue is drained before it can
	// start evicting Assemblys from tainted Nodes.
	for {
		select {
		case <-stopCh:
			break
		case nodeUpdate := <-tc.nodeUpdateChannel:
			tc.handleNodeUpdate(nodeUpdate)
		case assemblyUpdate := <-tc.assemblyUpdateChannel:
			// If we found a Assembly update we need to empty Node queue first.
		priority:
			for {
				select {
				case nodeUpdate := <-tc.nodeUpdateChannel:
					tc.handleNodeUpdate(nodeUpdate)
				default:
					break priority
				}
			}
			// After Node queue is emptied we process assemblyUpdate.
			tc.handleAssemblyUpdate(assemblyUpdate)
		}
	}
}

// AssemblyUpdated is used to notify NoExecuteTaintManager about Assembly changes.
func (tc *NoExecuteTaintManager) AssemblyUpdated(oldAssembly *v1.Assembly, newAssembly *v1.Assembly) {
	oldTolerations := []v1.Toleration{}
	if oldAssembly != nil {
		oldTolerations = oldAssembly.Spec.Tolerations
	}
	newTolerations := []v1.Toleration{}
	if newAssembly != nil {
		newTolerations = newAssembly.Spec.Tolerations
	}

	if oldAssembly != nil && newAssembly != nil && helper.Semantic.DeepEqual(oldTolerations, newTolerations) && oldAssembly.GetNodeID() == newAssembly.GetNodeID() {
		return
	}
	updateItem := &assemblyUpdateItem{
		oldAssembly:    oldAssembly,
		newAssembly:    newAssembly,
		newTolerations: newTolerations,
	}

	tc.assemblyUpdateQueue.Add(updateItemInterface(updateItem))
}

// NodeUpdated is used to notify NoExecuteTaintManager about Node changes.
func (tc *NoExecuteTaintManager) NodeUpdated(oldNode *v1.Node, newNode *v1.Node) {
	oldTaints := []v1.Taint{}
	if oldNode != nil {
		oldTaints = oldNode.Spec.Taints
	}
	oldTaints = getNoExecuteTaints(oldTaints)

	newTaints := []v1.Taint{}
	if newNode != nil {
		newTaints = newNode.Spec.Taints
	}
	newTaints = getNoExecuteTaints(newTaints)

	if oldNode != nil && newNode != nil && helper.Semantic.DeepEqual(oldTaints, newTaints) {
		return
	}
	updateItem := &nodeUpdateItem{
		oldNode:   oldNode,
		newNode:   newNode,
		newTaints: newTaints,
	}

	tc.nodeUpdateQueue.Add(updateItemInterface(updateItem))
}

func (tc *NoExecuteTaintManager) cancelWorkWithEvent(nsName types.NamespacedName) {
	if tc.taintEvictionQueue.CancelWork(nsName.String()) {
		tc.emitCancelAssemblyDeletionEvent(nsName)
	}
}

func (tc *NoExecuteTaintManager) processAssemblyOnNode(
	assemblyNamespacedName types.NamespacedName,
	nodeName string,
	tolerations []v1.Toleration,
	taints []v1.Taint,
	now time.Time,
) {
	if len(taints) == 0 {
		tc.cancelWorkWithEvent(assemblyNamespacedName)
	}
	allTolerated, usedTolerations := v1helper.GetMatchingTolerations(taints, tolerations)
	if !allTolerated {
		glog.V(2).Infof("Not all taints are tolerated after update for Assembly %v on %v", assemblyNamespacedName.String(), nodeName)
		// We're canceling scheduled work (if any), as we're going to delete the Assembly right away.
		tc.cancelWorkWithEvent(assemblyNamespacedName)
		tc.taintEvictionQueue.AddWork(NewWorkArgs(assemblyNamespacedName.Name, assemblyNamespacedName.Namespace), time.Now(), time.Now())
		return
	}
	minTolerationTime := getMinTolerationTime(usedTolerations)
	// getMinTolerationTime returns negative value to denote infinite toleration.
	if minTolerationTime < 0 {
		glog.V(4).Infof("New tolerations for %v tolerate forever. Scheduled deletion won't be cancelled if already scheduled.", assemblyNamespacedName.String())
		return
	}

	startTime := now
	triggerTime := startTime.Add(minTolerationTime)
	scheduledEviction := tc.taintEvictionQueue.GetWorkerUnsafe(assemblyNamespacedName.String())
	if scheduledEviction != nil {
		startTime = scheduledEviction.CreatedAt
		if startTime.Add(minTolerationTime).Before(triggerTime) {
			return
		} else {
			tc.cancelWorkWithEvent(assemblyNamespacedName)
		}
	}
	tc.taintEvictionQueue.AddWork(NewWorkArgs(assemblyNamespacedName.Name, assemblyNamespacedName.Namespace), startTime, triggerTime)
}

func (tc *NoExecuteTaintManager) handleAssemblyUpdate(assemblyUpdate *assemblyUpdateItem) {
	// Delete
	if assemblyUpdate.newAssembly == nil {
		assembly := assemblyUpdate.oldAssembly
		assemblyNamespacedName := types.NamespacedName{Namespace: assembly.Namespace, Name: assembly.Name}
		glog.V(4).Infof("Noticed assembly deletion: %#v", assemblyNamespacedName)
		tc.cancelWorkWithEvent(assemblyNamespacedName)
		return
	}
	// Create or Update
	assembly := assemblyUpdate.newAssembly
	assemblyNamespacedName := types.NamespacedName{Namespace: assembly.Namespace, Name: assembly.Name}
	glog.V(4).Infof("Noticed assembly update: %#v", assemblyNamespacedName)
	nodeName := assembly.GetNodeID()
	if nodeName == "" {
		return
	}
	taints, ok := func() ([]v1.Taint, bool) {
		tc.taintedNodesLock.Lock()
		defer tc.taintedNodesLock.Unlock()
		taints, ok := tc.taintedNodes[nodeName]
		return taints, ok
	}()
	// It's possible that Node was deleted, or Taints were removed before, which triggered
	// eviction cancelling if it was needed.
	if !ok {
		return
	}
	tc.processAssemblyOnNode(assemblyNamespacedName, nodeName, assemblyUpdate.newTolerations, taints, time.Now())
}

func (tc *NoExecuteTaintManager) handleNodeUpdate(nodeUpdate *nodeUpdateItem) {
	// Delete
	if nodeUpdate.newNode == nil {
		node := nodeUpdate.oldNode
		glog.V(4).Infof("Noticed node deletion: %#v", node.Name)
		tc.taintedNodesLock.Lock()
		defer tc.taintedNodesLock.Unlock()
		delete(tc.taintedNodes, node.Name)
		return
	}
	// Create or Update
	glog.V(4).Infof("Noticed node update: %#v", nodeUpdate)
	node := nodeUpdate.newNode
	taints := nodeUpdate.newTaints
	func() {
		tc.taintedNodesLock.Lock()
		defer tc.taintedNodesLock.Unlock()
		glog.V(4).Infof("Updating known taints on node %v: %v", node.Name, taints)
		if len(taints) == 0 {
			delete(tc.taintedNodes, node.Name)
		} else {
			tc.taintedNodes[node.Name] = taints
		}
	}()
	assemblys, err := getAssemblysAssignedToNode(tc.client, node.Name)
	if err != nil {
		glog.Errorf(err.Error())
		return
	}
	if len(assemblys) == 0 {
		return
	}
	// Short circuit, to make this controller a bit faster.
	if len(taints) == 0 {
		glog.V(4).Infof("All taints were removed from the Node %v. Cancelling all evictions...", node.Name)
		for i := range assemblys {
			tc.cancelWorkWithEvent(types.NamespacedName{Namespace: assemblys[i].Namespace, Name: assemblys[i].Name})
		}
		return
	}

	now := time.Now()
	for i := range assemblys {
		assembly := &assemblys[i]
		assemblyNamespacedName := types.NamespacedName{Namespace: assembly.Namespace, Name: assembly.Name}
		tc.processAssemblyOnNode(assemblyNamespacedName, node.Name, assembly.Spec.Tolerations, taints, now)
	}
}

func (tc *NoExecuteTaintManager) emitAssemblyDeletionEvent(nsName types.NamespacedName) {
	if tc.recorder == nil {
		return
	}
	ref := &clientv1.ObjectReference{
		Kind:      "Assembly",
		Name:      nsName.Name,
		Namespace: nsName.Namespace,
	}
	tc.recorder.Eventf(ref, nil, clientv1.EventTypeNormal, "TaintManagerEviction", "Marking for deletion Assembly %s", nsName.String())
}

func (tc *NoExecuteTaintManager) emitCancelAssemblyDeletionEvent(nsName types.NamespacedName) {
	if tc.recorder == nil {
		return
	}
	ref := &clientv1.ObjectReference{
		Kind:      "Assembly",
		Name:      nsName.Name,
		Namespace: nsName.Namespace,
	}
	tc.recorder.Eventf(ref, nil, clientv1.EventTypeNormal, "TaintManagerEviction", "Cancelling deletion of Assembly %s", nsName.String())
}

// Copyright (c) 2018 Rio Advancement Inc.

package schedulercache

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// Cache collects assemblys' information and provides node-level aggregated information.
// It's intended for generic scheduler to do efficient lookup.
// Cache's operations are assembly centric. It does incremental updates based on assembly events.
// Assembly events are sent via network. We don't have guaranteed delivery of all events:
// We use Reflector to list and watch from remote.
// Reflector might be slow and do a relist, which would lead to missing events.
//
// State Machine of a assembly's events in scheduler's cache:
//
//
//   +-------------------------------------------+  +----+
//   |                            Add            |  |    |
//   |                                           |  |    | Update
//   +      Assume                Add            v  v    |
//Initial +--------> Assumed +------------+---> Added <--+
//   ^                +   +               |       +
//   |                |   |               |       |
//   |                |   |           Add |       | Remove
//   |                |   |               |       |
//   |                |   |               +       |
//   +----------------+   +-----------> Expired   +----> Deleted
//         Forget             Expire
//
//
// Note that an assumed object (assembly/service/build) can expire, because if we haven't received Add event notifying us
// for a while, there might be some problems and we shouldn't keep the object (assembly/service/build) in cache anymore.
//
// Note that "Initial", "Expired", and "Deleted" assemblys/services/builds do not actually exist in cache.
// Based on existing use cases, we are making the following assumptions:
// - No assembly would be assumed twice
// - A assembly could be added without going through scheduler. In this case, we will see Add but not Assume event.
// - If a assembly wasn't added, it wouldn't be removed or updated.
// - Both "Expired" and "Deleted" are valid end states. In case of some problems, e.g. network issue,
//   a assembly might have changed its state (e.g. added and deleted) without delivering notification to the cache.
type Cache interface {
	NodeCache
	// Assume runtime objcet (Assembly/Service/Build) assumes a object (Assembly/Service/Build) scheduled and aggregates the objects's information into its node.
	// The implementation also decides the policy to expire object before being confirmed (receiving Add event).
	// After expiration, its information would be subtracted.
	Assume(obj interface{}) error

	// FinishBinding signals that cache for assumed object can be expired
	FinishBinding(obj interface{}) error

	// Forget removes an assumed object from cache.
	Forget(obj interface{}) error
	// Remove removes a object. The object's information would be subtracted from assigned node.
	Remove(object interface{}) error
	// Add either confirms a object if it's assumed, or adds it back if it's expired.
	// If added back, the object's information would be added again.
	Add(object interface{}) error

	// Update removes oldObjects's information and adds newObject's information.
	Update(oldObj, newObj interface{}) error

	// List lists all cached objects (AssemblyList/ServiceList/BuildList) (including assumed ones).
	List(labels.Selector, interface{}) (interface{}, error)

	Run()
}

type NodeCache interface {
	ListNode() map[string]*NodeInfo

	// AddNode adds overall information about node.
	AddNode(node *v1.Node) error

	// UpdateNode updates overall information about node.
	UpdateNode(oldNode, newNode *v1.Node) error

	// RemoveNode removes overall information about node.
	RemoveNode(node *v1.Node) error

	// UpdateNodeIdToInfoMap updates the passed infoMap to the current contents of Cache.
	// The node info contains aggregated information of assemblys scheduled (including assumed to be)
	// on this node.
	UpdateNodeIdToInfoMap(infoMap map[string]*NodeInfo) error
}

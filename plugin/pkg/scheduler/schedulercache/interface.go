// Copyright (c) 2018 Rio Advancement Inc.

package schedulercache

import (
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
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
// Note that an assumed assembly can expire, because if we haven't received Add event notifying us
// for a while, there might be some problems and we shouldn't keep the assembly in cache anymore.
//
// Note that "Initial", "Expired", and "Deleted" assemblys do not actually exist in cache.
// Based on existing use cases, we are making the following assumptions:
// - No assembly would be assumed twice
// - A assembly could be added without going through scheduler. In this case, we will see Add but not Assume event.
// - If a assembly wasn't added, it wouldn't be removed or updated.
// - Both "Expired" and "Deleted" are valid end states. In case of some problems, e.g. network issue,
//   a assembly might have changed its state (e.g. added and deleted) without delivering notification to the cache.
type Cache interface {
	// AssumeAssembly assumes a assembly scheduled and aggregates the assembly's information into its node.
	// The implementation also decides the policy to expire assembly before being confirmed (receiving Add event).
	// After expiration, its information would be subtracted.
	AssumeAssembly(assembly *v1.Assembly) error

	// FinishBinding signals that cache for assumed assembly can be expired
	FinishAssemblyBinding(assembly *v1.Assembly) error

	// ForgetAssembly removes an assumed assembly from cache.
	ForgetAssembly(assembly *v1.Assembly) error

	// AddAssembly either confirms a assembly if it's assumed, or adds it back if it's expired.
	// If added back, the assembly's information would be added again.
	AddAssembly(assembly *v1.Assembly) error

	// UpdateAssembly removes oldAssembly's information and adds newAssembly's information.
	UpdateAssembly(oldAssembly, newAssembly *v1.Assembly) error

	// RemoveAssembly removes a assembly. The assembly's information would be subtracted from assigned node.
	RemoveAssembly(assembly *v1.Assembly) error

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

	// List lists all cached assemblys (including assumed ones).
	ListAssembly(labels.Selector) ([]*v1.Assembly, error)

	// List lists all cached assemblys (including assumed ones).
	ListService(labels.Selector) ([]*v1.Service, error)

	// AssumeService assumes a service scheduled and aggregates the service's information into its node.
	// The implementation also decides the policy to expire service before being confirmed (receiving Add event).
	// After expiration, its information would be subtracted.
	AssumeService(service *v1.Service) error

	// FinishBinding signals that cache for assumed service can be expired
	FinishServiceBinding(service *v1.Service) error

	// ForgetService removes an assumed service from cache.
	ForgetService(service *v1.Service) error

	// AddService either confirms a service if it's assumed, or adds it back if it's expired.
	// If added back, the service's information would be added again.
	AddService(service *v1.Service) error

	// UpdateService removes oldService's information and adds newService's information.
	UpdateService(oldService, newService *v1.Service) error

	// RemoveService removes a service. The service's information would be subtracted from assigned node.
	RemoveService(service *v1.Service) error

	// AssumeBuild assumes a build scheduled and aggregates the build's information into its node.
	// The implementation also decides the policy to expire build before being confirmed (receiving Add event).
	// After expiration, its information would be subtracted.
	AssumeBuild(build *buildapi.Build) error

	// FinishBinding signals that cache for assumed build can be expired
	FinishBuildBinding(build *buildapi.Build) error

	// ForgetBuild removes an assumed build from cache.
	ForgetBuild(build *buildapi.Build) error

	// AddBuild either confirms a build if it's assumed, or adds it back if it's expired.
	// If added back, the build's information would be added again.
	AddBuild(build *buildapi.Build) error

	// UpdateBuild removes oldBuild's information and adds newBuild's information.
	UpdateBuild(oldBuild, newBuild *buildapi.Build) error

	// RemoveBuild removes a build. The build's information would be subtracted from assigned node.
	RemoveBuild(build *buildapi.Build) error
}

// Copyright (c) 2018 Rio Advancement Inc.

package schedulercache

import (
	"fmt"

	"github.com/golang/glog"

	v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	clientcache "gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	// priorityutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/priorities/util"
)

var emptyResource = Resource{}

// NodeInfo is node level aggregated information.
type NodeInfo struct {
	// Overall node information.
	node *v1.Node

	assemblys             []*v1.Assembly
	assemblysWithAffinity []*v1.Assembly

	services             []*v1.Service
	servicesWithAffinity []*v1.Service

	builds             []*buildapi.Build
	buildsWithAffinity []*buildapi.Build

	assemblyFactorys             []*v1.AssemblyFactory
	assemblyFactorysWithAffinity []*v1.AssemblyFactory

	usedPorts map[int]bool

	// Total requested resource of all assemblys on this node.
	// It includes assumed assemblys which scheduler sends binding to apiserver but
	// didn't get it as scheduled yet.
	requestedResource *Resource
	nonzeroRequest    *Resource
	// We store allocatedResources (which is Node.Status.Allocatable.*) explicitly
	// as int64, to avoid conversions and accessing map.
	allocatableResource *Resource

	// Cached tains of the node for faster lookup.
	taints    []v1.Taint
	taintsErr error

	// Cached conditions of node for faster lookup.
	memoryPressureCondition v1.ConditionStatus
	diskPressureCondition   v1.ConditionStatus

	// Whenever NodeInfo changes, generation is bumped.
	// This is used to avoid cloning it if the object didn't change.
	generation int64
}

// Resource is a collection of compute resource.
type Resource struct {
	MilliCPU       int64
	Memory         int64
	NvidiaGPU      int64
	StorageScratch int64
	StorageOverlay int64
	// We store allowedAssemblyNumber (which is Node.Status.Allocatable.Assemblys().Value())
	// explicitly as int, to avoid conversions and improve performance.
	AllowedAssemblyNumber int
	OpaqueIntResources    map[v1.ResourceName]int64
}

// New creates a Resource from ResourceList
func NewResource(rl v1.ResourceList) *Resource {
	r := &Resource{}
	r.Add(rl)
	return r
}

// Add adds ResourceList into Resource.
func (r *Resource) Add(rl v1.ResourceList) {
	if r == nil {
		return
	}

	for rName, rQuant := range rl {
		switch rName {
		case v1.ResourceCPU:
			r.MilliCPU += rQuant.MilliValue()
		case v1.ResourceMemory:
			r.Memory += rQuant.Value()
		case v1.ResourceNvidiaGPU:
			r.NvidiaGPU += rQuant.Value()
		case v1.ResourceAssemblys:
			r.AllowedAssemblyNumber += int(rQuant.Value())
		case v1.ResourceStorage:
			r.StorageScratch += rQuant.Value()
		case v1.ResourceStorageOverlay:
			r.StorageOverlay += rQuant.Value()
		default:
			if v1helper.IsOpaqueIntResourceName(rName) {
				r.AddOpaque(rName, rQuant.Value())
			}
		}
	}
}

func (r *Resource) ResourceList() v1.ResourceList {
	result := v1.ResourceList{
		v1.ResourceCPU:            *resource.NewMilliQuantity(r.MilliCPU, resource.DecimalSI),
		v1.ResourceMemory:         *resource.NewQuantity(r.Memory, resource.BinarySI),
		v1.ResourceNvidiaGPU:      *resource.NewQuantity(r.NvidiaGPU, resource.DecimalSI),
		v1.ResourceAssemblys:      *resource.NewQuantity(int64(r.AllowedAssemblyNumber), resource.BinarySI),
		v1.ResourceStorageOverlay: *resource.NewQuantity(r.StorageOverlay, resource.BinarySI),
		v1.ResourceStorage:        *resource.NewQuantity(r.StorageScratch, resource.BinarySI),
	}
	for rName, rQuant := range r.OpaqueIntResources {
		result[rName] = *resource.NewQuantity(rQuant, resource.DecimalSI)
	}
	return result
}

func (r *Resource) Clone() *Resource {
	res := &Resource{
		MilliCPU:              r.MilliCPU,
		Memory:                r.Memory,
		NvidiaGPU:             r.NvidiaGPU,
		AllowedAssemblyNumber: r.AllowedAssemblyNumber,
		StorageOverlay:        r.StorageOverlay,
		StorageScratch:        r.StorageScratch,
	}
	if r.OpaqueIntResources != nil {
		res.OpaqueIntResources = make(map[v1.ResourceName]int64)
		for k, v := range r.OpaqueIntResources {
			res.OpaqueIntResources[k] = v
		}
	}
	return res
}

func (r *Resource) AddOpaque(name v1.ResourceName, quantity int64) {
	r.SetOpaque(name, r.OpaqueIntResources[name]+quantity)
}

func (r *Resource) SetOpaque(name v1.ResourceName, quantity int64) {
	// Lazily allocate opaque integer resource map.
	if r.OpaqueIntResources == nil {
		r.OpaqueIntResources = map[v1.ResourceName]int64{}
	}
	r.OpaqueIntResources[name] = quantity
}

// NewNodeInfo returns a ready to use empty NodeInfo object.
// If any assemblys are given in arguments, their information will be aggregated in
// the returned object.
func NewNodeInfo(assemblys ...*v1.Assembly) *NodeInfo {
	ni := &NodeInfo{
		requestedResource:   &Resource{},
		nonzeroRequest:      &Resource{},
		allocatableResource: &Resource{},
		generation:          0,
		usedPorts:           make(map[int]bool),
	}
	for _, assembly := range assemblys {
		ni.addAssembly(assembly)
	}
	return ni
}

// Returns overall information about this node.
func (n *NodeInfo) Node() *v1.Node {
	if n == nil {
		return nil
	}
	return n.node
}

// Assemblys return all assemblys scheduled (including assumed to be) on this node.
func (n *NodeInfo) Assemblys() []*v1.Assembly {
	if n == nil {
		return nil
	}
	return n.assemblys
}

// Assemblys return all assemblys scheduled (including assumed to be) on this node.
func (n *NodeInfo) AssemblyFactorys() []*v1.AssemblyFactory {
	if n == nil {
		return nil
	}
	return n.assemblyFactorys
}

// Services return all assemblys scheduled (including assumed to be) on this node.
func (n *NodeInfo) Services() []*v1.Service {
	if n == nil {
		return nil
	}
	return n.services
}

func (n *NodeInfo) UsedPorts() map[int]bool {
	if n == nil {
		return nil
	}
	return n.usedPorts
}

// AssemblysWithAffinity return all assemblys with (anti)affinity constraints on this node.
func (n *NodeInfo) AssemblysWithAffinity() []*v1.Assembly {
	if n == nil {
		return nil
	}
	return n.assemblysWithAffinity
}

// AssemblysWithAffinity return all assemblys with (anti)affinity constraints on this node.
func (n *NodeInfo) AssemblyFactorysWithAffinity() []*v1.AssemblyFactory {
	if n == nil {
		return nil
	}
	return n.assemblyFactorysWithAffinity
}

func (n *NodeInfo) AllowedAssemblyNumber() int {
	if n == nil || n.allocatableResource == nil {
		return 0
	}
	return n.allocatableResource.AllowedAssemblyNumber
}

func (n *NodeInfo) Taints() ([]v1.Taint, error) {
	if n == nil {
		return nil, nil
	}
	return n.taints, n.taintsErr
}

func (n *NodeInfo) MemoryPressureCondition() v1.ConditionStatus {
	if n == nil {
		return v1.ConditionUnknown
	}
	return n.memoryPressureCondition
}

func (n *NodeInfo) DiskPressureCondition() v1.ConditionStatus {
	if n == nil {
		return v1.ConditionUnknown
	}
	return n.diskPressureCondition
}

// RequestedResource returns aggregated resource request of assemblys on this node.
func (n *NodeInfo) RequestedResource() Resource {
	if n == nil {
		return emptyResource
	}
	return *n.requestedResource
}

// NonZeroRequest returns aggregated nonzero resource request of assemblys on this node.
func (n *NodeInfo) NonZeroRequest() Resource {
	if n == nil {
		return emptyResource
	}
	return *n.nonzeroRequest
}

// AllocatableResource returns allocatable resources on a given node.
func (n *NodeInfo) AllocatableResource() Resource {
	if n == nil {
		return emptyResource
	}
	return *n.allocatableResource
}

func (n *NodeInfo) Clone() *NodeInfo {
	clone := &NodeInfo{
		node:                    n.node,
		requestedResource:       n.requestedResource.Clone(),
		nonzeroRequest:          n.nonzeroRequest.Clone(),
		allocatableResource:     n.allocatableResource.Clone(),
		taintsErr:               n.taintsErr,
		memoryPressureCondition: n.memoryPressureCondition,
		diskPressureCondition:   n.diskPressureCondition,
		usedPorts:               make(map[int]bool),
		generation:              n.generation,
	}
	if len(n.assemblys) > 0 {
		clone.assemblys = append([]*v1.Assembly(nil), n.assemblys...)
	}
	if len(n.services) > 0 {
		clone.services = append([]*v1.Service(nil), n.services...)
	}
	if len(n.servicesWithAffinity) > 0 {
		clone.servicesWithAffinity = append([]*v1.Service(nil), n.servicesWithAffinity...)
	}
	if len(n.usedPorts) > 0 {
		for k, v := range n.usedPorts {
			clone.usedPorts[k] = v
		}
	}
	if len(n.assemblysWithAffinity) > 0 {
		clone.assemblysWithAffinity = append([]*v1.Assembly(nil), n.assemblysWithAffinity...)
	}
	if len(n.taints) > 0 {
		clone.taints = append([]v1.Taint(nil), n.taints...)
	}
	return clone
}

// String returns representation of human readable format of this NodeInfo.
func (n *NodeInfo) String() string {
	assemblyKeys := make([]string, len(n.assemblys))
	for i, assembly := range n.assemblys {
		assemblyKeys[i] = assembly.Name
	}
	serviceKeys := make([]string, len(n.services))
	for i, service := range n.services {
		serviceKeys[i] = service.Name
	}
	return fmt.Sprintf("&NodeInfo{Assemblys:%v, Services:%v RequestedResource:%#v, NonZeroRequest: %#v, UsedPort: %#v, AllocatableResource:%#v}",
		assemblyKeys, serviceKeys, n.requestedResource, n.nonzeroRequest, n.usedPorts, n.allocatableResource)
}

func hasAssemblyAffinityConstraints(assembly *v1.Assembly) bool {
	/*MEGAM*/
	//affinity := assembly.Spec.Affinity
	//return affinity != nil && (affinity.AssemblyAffinity != nil || affinity.AssemblyAntiAffinity != nil)
	return false
}

func hasServiceAffinityConstraints(service *v1.Service) bool {
	/*MEGAM*/
	//affinity := assembly.Spec.Affinity
	//return affinity != nil && (affinity.AssemblyAffinity != nil || affinity.AssemblyAntiAffinity != nil)
	return false
}

func hasBuildAffinityConstraints(build *buildapi.Build) bool {
	/*MEGAM*/
	//affinity := assembly.Spec.Affinity
	//return affinity != nil && (affinity.AssemblyAffinity != nil || affinity.AssemblyAntiAffinity != nil)
	return false
}

// addAssembly adds assembly information to this NodeInfo.
func (n *NodeInfo) addAssembly(assembly *v1.Assembly) {
	res, non0_cpu, non0_mem := calculateResource(assembly)
	n.requestedResource.MilliCPU += res.MilliCPU
	n.requestedResource.Memory += res.Memory
	n.requestedResource.NvidiaGPU += res.NvidiaGPU
	n.requestedResource.StorageOverlay += res.StorageOverlay
	n.requestedResource.StorageScratch += res.StorageScratch
	if n.requestedResource.OpaqueIntResources == nil && len(res.OpaqueIntResources) > 0 {
		n.requestedResource.OpaqueIntResources = map[v1.ResourceName]int64{}
	}
	for rName, rQuant := range res.OpaqueIntResources {
		n.requestedResource.OpaqueIntResources[rName] += rQuant
	}
	n.nonzeroRequest.MilliCPU += non0_cpu
	n.nonzeroRequest.Memory += non0_mem
	n.assemblys = append(n.assemblys, assembly)
	if hasAssemblyAffinityConstraints(assembly) {
		n.assemblysWithAffinity = append(n.assemblysWithAffinity, assembly)
	}

	// Consume ports when assemblys added.
	// have to send assembly used ports
	n.updateUsedPorts([]int{}, true)

	n.generation++
}

// removeAssembly subtracts assembly information to this NodeInfo.
func (n *NodeInfo) removeAssembly(assembly *v1.Assembly) error {
	k1, err := getAssemblyKey(assembly)
	if err != nil {
		return err
	}

	for i := range n.assemblysWithAffinity {
		k2, err := getAssemblyKey(n.assemblysWithAffinity[i])
		if err != nil {
			glog.Errorf("Cannot get assembly key, err: %v", err)
			continue
		}
		if k1 == k2 {
			// delete the element
			n.assemblysWithAffinity[i] = n.assemblysWithAffinity[len(n.assemblysWithAffinity)-1]
			n.assemblysWithAffinity = n.assemblysWithAffinity[:len(n.assemblysWithAffinity)-1]
			break
		}
	}
	for i := range n.assemblys {
		k2, err := getAssemblyKey(n.assemblys[i])
		if err != nil {
			glog.Errorf("Cannot get assembly key, err: %v", err)
			continue
		}
		if k1 == k2 {
			// delete the element
			n.assemblys[i] = n.assemblys[len(n.assemblys)-1]
			n.assemblys = n.assemblys[:len(n.assemblys)-1]
			// reduce the resource data
			res, non0_cpu, non0_mem := calculateResource(assembly)

			n.requestedResource.MilliCPU -= res.MilliCPU
			n.requestedResource.Memory -= res.Memory
			n.requestedResource.NvidiaGPU -= res.NvidiaGPU
			if len(res.OpaqueIntResources) > 0 && n.requestedResource.OpaqueIntResources == nil {
				n.requestedResource.OpaqueIntResources = map[v1.ResourceName]int64{}
			}
			for rName, rQuant := range res.OpaqueIntResources {
				n.requestedResource.OpaqueIntResources[rName] -= rQuant
			}
			n.nonzeroRequest.MilliCPU -= non0_cpu
			n.nonzeroRequest.Memory -= non0_mem

			// Release ports when remove Assemblys.
			// have to send assembly used ports
			n.updateUsedPorts([]int{}, false)

			n.generation++

			return nil
		}
	}
	return fmt.Errorf("no corresponding assembly %s in assemblys of node %s", assembly.Name, n.node.Name)
}

// addBuild adds build information to this NodeInfo.
func (n *NodeInfo) addBuild(build *buildapi.Build) {
	res, non0_cpu, non0_mem := calculateBuildResource(build)
	n.requestedResource.MilliCPU += res.MilliCPU
	n.requestedResource.Memory += res.Memory
	n.requestedResource.NvidiaGPU += res.NvidiaGPU
	n.requestedResource.StorageOverlay += res.StorageOverlay
	n.requestedResource.StorageScratch += res.StorageScratch
	if n.requestedResource.OpaqueIntResources == nil && len(res.OpaqueIntResources) > 0 {
		n.requestedResource.OpaqueIntResources = map[v1.ResourceName]int64{}
	}
	for rName, rQuant := range res.OpaqueIntResources {
		n.requestedResource.OpaqueIntResources[rName] += rQuant
	}
	n.nonzeroRequest.MilliCPU += non0_cpu
	n.nonzeroRequest.Memory += non0_mem
	n.builds = append(n.builds, build)
	if hasBuildAffinityConstraints(build) {
		n.buildsWithAffinity = append(n.buildsWithAffinity, build)
	}

	n.generation++
}

// removeBuild subtracts build information to this NodeInfo.
func (n *NodeInfo) removeBuild(build *buildapi.Build) error {
	k1, err := getBuildKey(build)
	if err != nil {
		return err
	}

	for i := range n.buildsWithAffinity {
		k2, err := getBuildKey(n.buildsWithAffinity[i])
		if err != nil {
			glog.Errorf("Cannot get build key, err: %v", err)
			continue
		}
		if k1 == k2 {
			// delete the element
			n.buildsWithAffinity[i] = n.buildsWithAffinity[len(n.buildsWithAffinity)-1]
			n.buildsWithAffinity = n.buildsWithAffinity[:len(n.buildsWithAffinity)-1]
			break
		}
	}
	for i := range n.builds {
		k2, err := getBuildKey(n.builds[i])
		if err != nil {
			glog.Errorf("Cannot get build key, err: %v", err)
			continue
		}
		if k1 == k2 {
			// delete the element
			n.builds[i] = n.builds[len(n.builds)-1]
			n.builds = n.builds[:len(n.builds)-1]
			// reduce the resource data
			res, non0_cpu, non0_mem := calculateBuildResource(build)

			n.requestedResource.MilliCPU -= res.MilliCPU
			n.requestedResource.Memory -= res.Memory
			n.requestedResource.NvidiaGPU -= res.NvidiaGPU
			if len(res.OpaqueIntResources) > 0 && n.requestedResource.OpaqueIntResources == nil {
				n.requestedResource.OpaqueIntResources = map[v1.ResourceName]int64{}
			}
			for rName, rQuant := range res.OpaqueIntResources {
				n.requestedResource.OpaqueIntResources[rName] -= rQuant
			}
			n.nonzeroRequest.MilliCPU -= non0_cpu
			n.nonzeroRequest.Memory -= non0_mem

			n.generation++

			return nil
		}
	}
	return fmt.Errorf("no corresponding build %s in builds of node %s", build.Name, n.node.Name)
}

func calculateBuildResource(build *buildapi.Build) (res Resource, non0_cpu int64, non0_mem int64) {
	// TODO: messure build resource
	return
}

// addService adds service information to this NodeInfo.
func (n *NodeInfo) addService(service *v1.Service) {
	res, non0_cpu, non0_mem := calculateServiceResource(service)
	n.requestedResource.MilliCPU += res.MilliCPU
	n.requestedResource.Memory += res.Memory
	n.requestedResource.NvidiaGPU += res.NvidiaGPU
	n.requestedResource.StorageOverlay += res.StorageOverlay
	n.requestedResource.StorageScratch += res.StorageScratch
	if n.requestedResource.OpaqueIntResources == nil && len(res.OpaqueIntResources) > 0 {
		n.requestedResource.OpaqueIntResources = map[v1.ResourceName]int64{}
	}
	for rName, rQuant := range res.OpaqueIntResources {
		n.requestedResource.OpaqueIntResources[rName] += rQuant
	}
	n.nonzeroRequest.MilliCPU += non0_cpu
	n.nonzeroRequest.Memory += non0_mem
	n.services = append(n.services, service)
	if hasServiceAffinityConstraints(service) {
		n.servicesWithAffinity = append(n.servicesWithAffinity, service)
	}

	// Consume ports when services added.
	// have to send service used ports
	n.updateUsedPorts([]int{}, true)

	n.generation++
}

// removeService subtracts service information to this NodeInfo.
func (n *NodeInfo) removeService(service *v1.Service) error {
	k1, err := getServiceKey(service)
	if err != nil {
		return err
	}

	for i := range n.servicesWithAffinity {
		k2, err := getServiceKey(n.servicesWithAffinity[i])
		if err != nil {
			glog.Errorf("Cannot get service key, err: %v", err)
			continue
		}
		if k1 == k2 {
			// delete the element
			n.servicesWithAffinity[i] = n.servicesWithAffinity[len(n.servicesWithAffinity)-1]
			n.servicesWithAffinity = n.servicesWithAffinity[:len(n.servicesWithAffinity)-1]
			break
		}
	}
	for i := range n.services {
		k2, err := getServiceKey(n.services[i])
		if err != nil {
			glog.Errorf("Cannot get service key, err: %v", err)
			continue
		}
		if k1 == k2 {
			// delete the element
			n.services[i] = n.services[len(n.services)-1]
			n.services = n.services[:len(n.services)-1]
			// reduce the resource data
			res, non0_cpu, non0_mem := calculateServiceResource(service)

			n.requestedResource.MilliCPU -= res.MilliCPU
			n.requestedResource.Memory -= res.Memory
			n.requestedResource.NvidiaGPU -= res.NvidiaGPU
			if len(res.OpaqueIntResources) > 0 && n.requestedResource.OpaqueIntResources == nil {
				n.requestedResource.OpaqueIntResources = map[v1.ResourceName]int64{}
			}
			for rName, rQuant := range res.OpaqueIntResources {
				n.requestedResource.OpaqueIntResources[rName] -= rQuant
			}
			n.nonzeroRequest.MilliCPU -= non0_cpu
			n.nonzeroRequest.Memory -= non0_mem

			// Release ports when remove Services.
			// have to send service used ports
			n.updateUsedPorts([]int{}, false)

			n.generation++

			return nil
		}
	}
	return fmt.Errorf("no corresponding service %s in services of node %s", service.Name, n.node.Name)
}

func calculateResource(assembly *v1.Assembly) (res Resource, non0_cpu int64, non0_mem int64) {
	// resPtr := &res
	// for _, c := range assembly.Spec.Containers {
	// 	resPtr.Add(c.Resources.Requests)
	//
	// 	non0_cpu_req, non0_mem_req := priorityutil.GetNonzeroRequests(&c.Resources.Requests)
	// 	non0_cpu += non0_cpu_req
	// 	non0_mem += non0_mem_req
	// 	// No non-zero resources for GPUs or opaque resources.
	// }
	//
	// // Account for storage requested by emptydir volumes
	// // If the storage medium is memory, should exclude the size
	// for _, vol := range assembly.Spec.Volumes {
	// 	if vol.EmptyDir != nil && vol.EmptyDir.Medium != v1.StorageMediumMemory {
	// 		res.StorageScratch += vol.EmptyDir.SizeLimit.Value()
	// 	}
	// }

	return
}

func calculateServiceResource(service *v1.Service) (res Resource, non0_cpu int64, non0_mem int64) {
	// resPtr := &res
	// for _, c := range assembly.Spec.Containers {
	// 	resPtr.Add(c.Resources.Requests)
	//
	// 	non0_cpu_req, non0_mem_req := priorityutil.GetNonzeroRequests(&c.Resources.Requests)
	// 	non0_cpu += non0_cpu_req
	// 	non0_mem += non0_mem_req
	// 	// No non-zero resources for GPUs or opaque resources.
	// }
	//
	// // Account for storage requested by emptydir volumes
	// // If the storage medium is memory, should exclude the size
	// for _, vol := range assembly.Spec.Volumes {
	// 	if vol.EmptyDir != nil && vol.EmptyDir.Medium != v1.StorageMediumMemory {
	// 		res.StorageScratch += vol.EmptyDir.SizeLimit.Value()
	// 	}
	// }

	return
}

func (n *NodeInfo) updateUsedPorts(ports []int /*assembly *v1.Assembly*/, used bool) {
	// for j := range assembly.Spec.Containers {
	// 	container := &assembly.Spec.Containers[j]
	// 	for k := range container.Ports {
	// 		assemblyPort := &container.Ports[k]
	// 		// "0" is explicitly ignored in AssemblyFitsHostPorts,
	// 		// which is the only function that uses this value.
	// 		if assemblyPort.HostPort != 0 {
	// 			n.usedPorts[int(assemblyPort.HostPort)] = used
	// 		}
	// 	}
	// }
	for _, port := range ports {
		n.usedPorts[port] = used
	}

}

// Sets the overall node information.
func (n *NodeInfo) SetNode(node *v1.Node) error {
	n.node = node

	n.allocatableResource = NewResource(node.Status.Allocatable)

	n.taints = node.Spec.Taints
	for i := range node.Status.Conditions {
		cond := &node.Status.Conditions[i]
		switch cond.Type {
		case v1.NodeMemoryPressure:
			n.memoryPressureCondition = cond.Status
		case v1.NodeDiskPressure:
			n.diskPressureCondition = cond.Status
		default:
			// We ignore other conditions.
		}
	}
	n.generation++
	return nil
}

// Removes the overall information about the node.
func (n *NodeInfo) RemoveNode(node *v1.Node) error {
	// We don't remove NodeInfo for because there can still be some assemblys on this node -
	// this is because notifications about assemblys are delivered in a different watch,
	// and thus can potentially be observed later, even though they happened before
	// node removal. This is handled correctly in cache.go file.
	n.node = nil
	n.allocatableResource = &Resource{}
	n.taints, n.taintsErr = nil, nil
	n.memoryPressureCondition = v1.ConditionUnknown
	n.diskPressureCondition = v1.ConditionUnknown
	n.generation++
	return fmt.Errorf("Node information has beed removed %s", n)
}

// getAssemblyKey returns the string key of a assembly.
func getAssemblyKey(assembly *v1.Assembly) (string, error) {
	return assembly.Name, nil
	//return clientcache.MetaNamespaceKeyFunc(assembly)
}

// getServiceKey returns the string key of a service.
func getServiceKey(service *v1.Service) (string, error) {
	return clientcache.MetaNamespaceKeyFunc(service)
}

// Copyright (c) 2018 Rio Advancement Inc.

package predicates

import (
	"fmt"
	"sync"

	"github.com/golang/glog"
	v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
	v1qos "gitlab.com/rioos/beedi/pkg/api/v1/helper/qos"
	helperv2 "gitlab.com/rioos/beedi/pkg/apis/apihelpers/utils"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/features"
	nodeletapis "gitlab.com/rioos/beedi/pkg/nodelet/apis"
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	priorityutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/priorities/util"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	schedutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
	apierrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

// predicatePrecomputations: Helper types/variables...
type PredicateMetadataModifier func(pm *predicateMetadata)

var predicatePrecomputeRegisterLock sync.Mutex
var predicatePrecomputations map[string]PredicateMetadataModifier = make(map[string]PredicateMetadataModifier)

func RegisterPredicatePrecomputation(predicateName string, precomp PredicateMetadataModifier) {
	predicatePrecomputeRegisterLock.Lock()
	defer predicatePrecomputeRegisterLock.Unlock()
	predicatePrecomputations[predicateName] = precomp
}

// Other types for predicate functions...
type NodeInfo interface {
	GetNodeInfo(nodeID string) (*v1.Node, error)
}

type PersistentVolumeInfo interface {
	GetPersistentVolumeInfo(pvID string) (*v1.PersistentVolume, error)
}

// CachedPersistentVolumeInfo implements PersistentVolumeInfo
type CachedPersistentVolumeInfo struct {
	corelisters.PersistentVolumeLister
}

func (c *CachedPersistentVolumeInfo) GetPersistentVolumeInfo(pvID string) (*v1.PersistentVolume, error) {
	return c.Get(pvID)
}

type PersistentVolumeClaimInfo interface {
	GetPersistentVolumeClaimInfo(namespace string, name string) (*v1.PersistentVolumeClaim, error)
}

// CachedPersistentVolumeClaimInfo implements PersistentVolumeClaimInfo
type CachedPersistentVolumeClaimInfo struct {
	corelisters.PersistentVolumeClaimLister
}

// GetPersistentVolumeClaimInfo fetches the claim in specified namespace with specified name
func (c *CachedPersistentVolumeClaimInfo) GetPersistentVolumeClaimInfo(namespace string, name string) (*v1.PersistentVolumeClaim, error) {
	return c.PersistentVolumeClaims(namespace).Get(name)
}

type CachedNodeInfo struct {
	corelisters.NodeLister
}

// GetNodeInfo returns cached data for the node 'id'.
func (c *CachedNodeInfo) GetNodeInfo(id string) (*v1.Node, error) {
	node, err := c.Get(id)

	if apierrors.IsNotFound(err) {
		return nil, fmt.Errorf("node '%v' not found", id)
	}

	if err != nil {
		return nil, fmt.Errorf("error retrieving node '%v' from cache: %v", id, err)
	}

	return node, nil
}

//  Note that predicateMetadata and matchingAssemblyAntiAffinityTerm need to be declared in the same file
//  due to the way declarations are processed in predicate declaration unit tests.
type matchingAssemblyAntiAffinityTerm struct {
	term *v1.AssemblyAffinityTerm
	node *v1.Node
}

type predicateMetadata struct {
	assemblyFactory                         *v1.CommonFactory
	assemblyBestEffort                      bool
	assemblyRequest                         *schedulercache.Resource
	assemblyPorts                           map[int]bool
	matchingAntiAffinityTerms               []matchingAssemblyAntiAffinityTerm
	serviceAffinityMatchingAssemblyList     []*v1.CommonFactory
	serviceAffinityMatchingAssemblyServices []*v1.Service
}

func isVolumeConflict(volume v1.Volume, factory *v1.CommonFactory) bool {
	// fast path if there is no conflict checking targets.
	if volume.GCEPersistentDisk == nil && volume.AWSElasticBlockStore == nil && volume.RBD == nil && volume.ISCSI == nil {
		return false
	}

	// for _, existingVolume := range factory.Spec.Volumes {
	// 	// Same GCE disk mounted by multiple assemblys conflicts unless all assemblys mount it read-only.
	// 	if volume.GCEPersistentDisk != nil && existingVolume.GCEPersistentDisk != nil {
	// 		disk, existingDisk := volume.GCEPersistentDisk, existingVolume.GCEPersistentDisk
	// 		if disk.PDName == existingDisk.PDName && !(disk.ReadOnly && existingDisk.ReadOnly) {
	// 			return true
	// 		}
	// 	}
	//
	// 	if volume.AWSElasticBlockStore != nil && existingVolume.AWSElasticBlockStore != nil {
	// 		if volume.AWSElasticBlockStore.VolumeID == existingVolume.AWSElasticBlockStore.VolumeID {
	// 			return true
	// 		}
	// 	}
	//
	// 	if volume.ISCSI != nil && existingVolume.ISCSI != nil {
	// 		iqn := volume.ISCSI.IQN
	// 		eiqn := existingVolume.ISCSI.IQN
	// 		// two ISCSI volumes are same, if they share the same iqn. As iscsi volumes are of type
	// 		// RWO or ROX, we could permit only one RW mount. Same iscsi volume mounted by multiple Assemblys
	// 		// conflict unless all other assemblys mount as read only.
	// 		if iqn == eiqn && !(volume.ISCSI.ReadOnly && existingVolume.ISCSI.ReadOnly) {
	// 			return true
	// 		}
	// 	}
	//
	// 	if volume.RBD != nil && existingVolume.RBD != nil {
	// 		mon, pool, image := volume.RBD.CephMonitors, volume.RBD.RBDPool, volume.RBD.RBDImage
	// 		emon, epool, eimage := existingVolume.RBD.CephMonitors, existingVolume.RBD.RBDPool, existingVolume.RBD.RBDImage
	// 		// two RBDs images are the same if they share the same Ceph monitor, are in the same RADOS Pool, and have the same image name
	// 		// only one read-write mount is permitted for the same RBD image.
	// 		// same RBD image mounted by multiple Assemblys conflicts unless all Assemblys mount the image read-only
	// 		if haveSame(mon, emon) && pool == epool && image == eimage && !(volume.RBD.ReadOnly && existingVolume.RBD.ReadOnly) {
	// 			return true
	// 		}
	// 	}
	// }

	return false
}

// NoDiskConflict evaluates if a factory can fit due to the volumes it requests, and those that
// are already mounted. If there is already a volume mounted on that node, another factory that uses the same volume
// can't be scheduled there.
// This is GCE, Amazon EBS, and Ceph RBD specific for now:
// - GCE PD allows multiple mounts as long as they're all read-only
// - AWS EBS forbids any two assemblys mounting the same volume ID
// - Ceph RBD forbids if any two assemblys share at least same monitor, and match pool and image.
// - ISCSI forbids if any two assemblys share at least same IQN, LUN and Target
// TODO: migrate this into some per-volume specific code?
func NoDiskConflict(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// for _, v := range factory.Spec.Volumes {
	// 	for _, ev := range nodeInfo.Assemblys() {
	// 		if isVolumeConflict(v, ev) {
	// 			return false, []algorithm.PredicateFailureReason{ErrDiskConflict}, nil
	// 		}
	// 	}
	// }
	return true, nil, nil
}

type MaxPDVolumeCountChecker struct {
	filter     VolumeFilter
	maxVolumes int
	pvInfo     PersistentVolumeInfo
	pvcInfo    PersistentVolumeClaimInfo
}

// VolumeFilter contains information on how to filter PD Volumes when checking PD Volume caps
type VolumeFilter struct {
	// Filter normal volumes
	FilterVolume           func(vol *v1.Volume) (id string, relevant bool)
	FilterPersistentVolume func(pv *v1.PersistentVolume) (id string, relevant bool)
}

// NewMaxPDVolumeCountPredicate creates a predicate which evaluates whether a factory can fit based on the
// number of volumes which match a filter that it requests, and those that are already present.  The
// maximum number is configurable to accommodate different systems.
//
// The predicate looks for both volumes used directly, as well as PVC volumes that are backed by relevant volume
// types, counts the number of unique volumes, and rejects the new factory if it would place the total count over
// the maximum.
func NewMaxPDVolumeCountPredicate(filter VolumeFilter, maxVolumes int, pvInfo PersistentVolumeInfo, pvcInfo PersistentVolumeClaimInfo) algorithm.FitPredicate {
	c := &MaxPDVolumeCountChecker{
		filter:     filter,
		maxVolumes: maxVolumes,
		pvInfo:     pvInfo,
		pvcInfo:    pvcInfo,
	}

	return c.predicate
}

func (c *MaxPDVolumeCountChecker) filterVolumes(volumes []v1.Volume, namespace string, filteredVolumes map[string]bool) error {
	// for i := range volumes {
	// 	vol := &volumes[i]
	// 	if id, ok := c.filter.FilterVolume(vol); ok {
	// 		filteredVolumes[id] = true
	// 	} else if vol.PersistentVolumeClaim != nil {
	// 		pvcName := vol.PersistentVolumeClaim.ClaimName
	// 		if pvcName == "" {
	// 			return fmt.Errorf("PersistentVolumeClaim had no name")
	// 		}
	// 		pvc, err := c.pvcInfo.GetPersistentVolumeClaimInfo(namespace, pvcName)
	// 		if err != nil {
	// 			// if the PVC is not found, log the error and count the PV towards the PV limit
	// 			// generate a random volume ID since its required for de-dup
	// 			utilruntime.HandleError(fmt.Errorf("Unable to look up PVC info for %s/%s, assuming PVC matches predicate when counting limits: %v", namespace, pvcName, err))
	// 			source := rand.NewSource(time.Now().UnixNano())
	// 			generatedID := "missingPVC" + strconv.Itoa(rand.New(source).Intn(1000000))
	// 			filteredVolumes[generatedID] = true
	// 			return nil
	// 		}
	//
	// 		if pvc == nil {
	// 			return fmt.Errorf("PersistentVolumeClaim not found: %q", pvcName)
	// 		}
	//
	// 		pvName := pvc.Spec.VolumeName
	// 		if pvName == "" {
	// 			return fmt.Errorf("PersistentVolumeClaim is not bound: %q", pvcName)
	// 		}
	//
	// 		pv, err := c.pvInfo.GetPersistentVolumeInfo(pvName)
	// 		if err != nil {
	// 			// if the PV is not found, log the error
	// 			// and count the PV towards the PV limit
	// 			// generate a random volume ID since it is required for de-dup
	// 			utilruntime.HandleError(fmt.Errorf("Unable to look up PV info for %s/%s/%s, assuming PV matches predicate when counting limits: %v", namespace, pvcName, pvName, err))
	// 			source := rand.NewSource(time.Now().UnixNano())
	// 			generatedID := "missingPV" + strconv.Itoa(rand.New(source).Intn(1000000))
	// 			filteredVolumes[generatedID] = true
	// 			return nil
	// 		}
	//
	// 		if pv == nil {
	// 			return fmt.Errorf("PersistentVolume not found: %q", pvName)
	// 		}
	//
	// 		if id, ok := c.filter.FilterPersistentVolume(pv); ok {
	// 			filteredVolumes[id] = true
	// 		}
	// 	}
	// }

	return nil
}

func (c *MaxPDVolumeCountChecker) predicate(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// // If a factory doesn't have any volume attached to it, the predicate will always be true.
	// // Thus we make a fast path for it, to avoid unnecessary computations in this case.
	// if len(factory.Spec.Volumes) == 0 {
	// 	return true, nil, nil
	// }
	//
	// newVolumes := make(map[string]bool)
	// if err := c.filterVolumes(factory.Spec.Volumes, factory.Namespace, newVolumes); err != nil {
	// 	return false, nil, err
	// }
	//
	// // quick return
	// if len(newVolumes) == 0 {
	// 	return true, nil, nil
	// }
	//
	// // count unique volumes
	// existingVolumes := make(map[string]bool)
	// // for _, existingAssembly := range nodeInfo.Assemblys() {
	// // 	if err := c.filterVolumes(existingAssembly.Spec.Volumes, existingAssembly.Namespace, existingVolumes); err != nil {
	// // 		return false, nil, err
	// // 	}
	// // }
	// numExistingVolumes := len(existingVolumes)
	//
	// // filter out already-mounted volumes
	// for k := range existingVolumes {
	// 	if _, ok := newVolumes[k]; ok {
	// 		delete(newVolumes, k)
	// 	}
	// }
	//
	// numNewVolumes := len(newVolumes)
	//
	// if numExistingVolumes+numNewVolumes > c.maxVolumes {
	// 	// violates MaxEBSVolumeCount or MaxGCEPDVolumeCount
	// 	return false, []algorithm.PredicateFailureReason{ErrMaxVolumeCountExceeded}, nil
	// }

	return true, nil, nil
}

// EBSVolumeFilter is a VolumeFilter for filtering AWS ElasticBlockStore Volumes
var EBSVolumeFilter VolumeFilter = VolumeFilter{
	FilterVolume: func(vol *v1.Volume) (string, bool) {
		if vol.AWSElasticBlockStore != nil {
			return vol.AWSElasticBlockStore.VolumeID, true
		}
		return "", false
	},

	FilterPersistentVolume: func(pv *v1.PersistentVolume) (string, bool) {
		if pv.Spec.AWSElasticBlockStore != nil {
			return pv.Spec.AWSElasticBlockStore.VolumeID, true
		}
		return "", false
	},
}

// GCEPDVolumeFilter is a VolumeFilter for filtering GCE PersistentDisk Volumes
var GCEPDVolumeFilter VolumeFilter = VolumeFilter{
	FilterVolume: func(vol *v1.Volume) (string, bool) {
		if vol.GCEPersistentDisk != nil {
			return vol.GCEPersistentDisk.PDName, true
		}
		return "", false
	},

	FilterPersistentVolume: func(pv *v1.PersistentVolume) (string, bool) {
		if pv.Spec.GCEPersistentDisk != nil {
			return pv.Spec.GCEPersistentDisk.PDName, true
		}
		return "", false
	},
}

// AzureDiskVolumeFilter is a VolumeFilter for filtering Azure Disk Volumes
var AzureDiskVolumeFilter VolumeFilter = VolumeFilter{
	FilterVolume: func(vol *v1.Volume) (string, bool) {
		if vol.AzureDisk != nil {
			return vol.AzureDisk.DiskName, true
		}
		return "", false
	},

	FilterPersistentVolume: func(pv *v1.PersistentVolume) (string, bool) {
		if pv.Spec.AzureDisk != nil {
			return pv.Spec.AzureDisk.DiskName, true
		}
		return "", false
	},
}

type VolumeZoneChecker struct {
	pvInfo  PersistentVolumeInfo
	pvcInfo PersistentVolumeClaimInfo
}

// VolumeZonePredicate evaluates if a factory can fit due to the volumes it requests, given
// that some volumes may have zone scheduling constraints.  The requirement is that any
// volume zone-labels must match the equivalent zone-labels on the node.  It is OK for
// the node to have more zone-label constraints (for example, a hypothetical replicated
// volume might allow region-wide access)
//
// Currently this is only supported with PersistentVolumeClaims, and looks to the labels
// only on the bound PersistentVolume.
//
// Working with volumes declared inline in the factory specification (i.e. not
// using a PersistentVolume) is likely to be harder, as it would require
// determining the zone of a volume during scheduling, and that is likely to
// require calling out to the cloud provider.  It seems that we are moving away
// from inline volume declarations anyway.
func NewVolumeZonePredicate(pvInfo PersistentVolumeInfo, pvcInfo PersistentVolumeClaimInfo) algorithm.FitPredicate {
	c := &VolumeZoneChecker{
		pvInfo:  pvInfo,
		pvcInfo: pvcInfo,
	}
	return c.predicate
}

func (c *VolumeZoneChecker) predicate(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// If a factory doesn't have any volume attached to it, the predicate will always be true.
	// Thus we make a fast path for it, to avoid unnecessary computations in this case.
	// if len(factory.Spec.Volumes) == 0 {
	// 	return true, nil, nil
	// }

	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}

	nodeConstraints := make(map[string]string)
	for k, v := range node.ObjectMeta.Labels {
		if k != nodeletapis.LabelZoneFailureDomain && k != nodeletapis.LabelZoneRegion {
			continue
		}
		nodeConstraints[k] = v
	}

	if len(nodeConstraints) == 0 {
		// The node has no zone constraints, so we're OK to schedule.
		// In practice, when using zones, all nodes must be labeled with zone labels.
		// We want to fast-path this case though.
		return true, nil, nil
	}

	// namespace := factory.Namespace
	// manifest := &(factory.Spec)
	// for i := range manifest.Volumes {
	// 	volume := &manifest.Volumes[i]
	// 	if volume.PersistentVolumeClaim != nil {
	// 		pvcName := volume.PersistentVolumeClaim.ClaimName
	// 		if pvcName == "" {
	// 			return false, nil, fmt.Errorf("PersistentVolumeClaim had no name")
	// 		}
	// 		pvc, err := c.pvcInfo.GetPersistentVolumeClaimInfo(namespace, pvcName)
	// 		if err != nil {
	// 			return false, nil, err
	// 		}
	//
	// 		if pvc == nil {
	// 			return false, nil, fmt.Errorf("PersistentVolumeClaim was not found: %q", pvcName)
	// 		}
	//
	// 		pvName := pvc.Spec.VolumeName
	// 		if pvName == "" {
	// 			return false, nil, fmt.Errorf("PersistentVolumeClaim is not bound: %q", pvcName)
	// 		}
	//
	// 		pv, err := c.pvInfo.GetPersistentVolumeInfo(pvName)
	// 		if err != nil {
	// 			return false, nil, err
	// 		}
	//
	// 		if pv == nil {
	// 			return false, nil, fmt.Errorf("PersistentVolume not found: %q", pvName)
	// 		}
	//
	// 		for k, v := range pv.ObjectMeta.Labels {
	// 			if k != nodeletapis.LabelZoneFailureDomain && k != nodeletapis.LabelZoneRegion {
	// 				continue
	// 			}
	// 			nodeV, _ := nodeConstraints[k]
	// 			if v != nodeV {
	// 				glog.V(10).Infof("Won't schedule factory %q onto node %q due to volume %q (mismatch on %q)", factory.Name, node.Name, pvName, k)
	// 				return false, []algorithm.PredicateFailureReason{ErrVolumeZoneConflict}, nil
	// 			}
	// 		}
	// 	}
	// }

	return true, nil, nil
}

// Returns a *schedulercache.Resource that covers the largest width in each
// resource dimension. Because init-containers run sequentially, we collect the
// max in each dimension iteratively. In contrast, we sum the resource vectors
// for regular containers since they run simultaneously.
//
// Example:
//
// Assembly:
//   InitContainers
//     IC1:
//       CPU: 2
//       Memory: 1G
//     IC2:
//       CPU: 2
//       Memory: 3G
//   Containers
//     C1:
//       CPU: 2
//       Memory: 1G
//     C2:
//       CPU: 1
//       Memory: 1G
//
// Result: CPU: 3, Memory: 3G

// TODO: have change get resources form CommonFactory flavor instead of Default
func GetResourceRequest(factory *v1.CommonFactory) *schedulercache.Resource {
	cpu := factory.CpuShares()
	mem := factory.Memory()
	// stg := factory.Storage()
	memBytes, _ := bytefmt.ParseBytes(mem)
	result := &schedulercache.Resource{
		MilliCPU: int64(cpu),
		Memory:   int64(memBytes),
		// NvidiaGPU: 0,
		// StorageScratch: 0,
		// StorageOverlay: 0,
		AllowedAssemblyNumber: 1,
	}

	// MilliCPU       int64
	// Memory         int64
	// NvidiaGPU      int64
	// StorageScratch int64
	// StorageOverlay int64
	// // We store allowedAssemblyNumber (which is Node.Status.Allocatable.Assemblys().Value())
	// // explicitly as int, to avoid conversions and improve performance.
	// AllowedAssemblyNumber   int
	// OpaqueIntResources map[v1.ResourceName]int64

	return result
}

func factoryName(factory *v1.CommonFactory) string {
	return factory.Namespace + "/" + factory.Name
}

// AssemblyFitsResources checks if a node has sufficient resources, such as cpu, memory, gpu, opaque int resources etc to run a factory.
// First return value indicates whether a node has sufficient resources to run a factory while the second return value indicates the
// predicate failure reasons if the node has insufficient resources to run the factory.
func AssemblyFitsResources(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var predicateFails []algorithm.PredicateFailureReason

	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}

	allowedAssemblyNumber := nodeInfo.AllowedAssemblyNumber()
	// if len(nodeInfo.Assemblys())+1 > allowedAssemblyNumber {
	// 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceAssemblys, 1, int64(len(nodeInfo.Assemblys())), int64(allowedAssemblyNumber)))
	// }

	var assemblyRequest *schedulercache.Resource
	if predicateMeta, ok := meta.(*predicateMetadata); ok {
		assemblyRequest = predicateMeta.assemblyRequest
	} else {
		// We couldn't parse metadata - fallback to computing it.
		assemblyRequest = GetResourceRequest(factory)
	}
	if assemblyRequest.MilliCPU == 0 && assemblyRequest.Memory == 0 && assemblyRequest.NvidiaGPU == 0 && assemblyRequest.StorageOverlay == 0 && assemblyRequest.StorageScratch == 0 && len(assemblyRequest.OpaqueIntResources) == 0 {
		return len(predicateFails) == 0, predicateFails, nil
	}

	allocatable := nodeInfo.AllocatableResource()
	if allocatable.MilliCPU < assemblyRequest.MilliCPU+nodeInfo.RequestedResource().MilliCPU {
		predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceCPU, assemblyRequest.MilliCPU, nodeInfo.RequestedResource().MilliCPU, allocatable.MilliCPU))
	}
	if allocatable.Memory < assemblyRequest.Memory+nodeInfo.RequestedResource().Memory {
		predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceMemory, assemblyRequest.Memory, nodeInfo.RequestedResource().Memory, allocatable.Memory))
	}
	if allocatable.NvidiaGPU < assemblyRequest.NvidiaGPU+nodeInfo.RequestedResource().NvidiaGPU {
		predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceNvidiaGPU, assemblyRequest.NvidiaGPU, nodeInfo.RequestedResource().NvidiaGPU, allocatable.NvidiaGPU))
	}

	// scratchSpaceRequest := assemblyRequest.StorageScratch
	// if allocatable.StorageOverlay == 0 {
	// 	scratchSpaceRequest += assemblyRequest.StorageOverlay
	// 	//scratchSpaceRequest += nodeInfo.RequestedResource().StorageOverlay
	// 	nodeScratchRequest := nodeInfo.RequestedResource().StorageOverlay + nodeInfo.RequestedResource().StorageScratch
	// 	if allocatable.StorageScratch < scratchSpaceRequest+nodeScratchRequest {
	// 		predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceStorageScratch, scratchSpaceRequest, nodeScratchRequest, allocatable.StorageScratch))
	// 	}
	//
	// } else if allocatable.StorageScratch < scratchSpaceRequest+nodeInfo.RequestedResource().StorageScratch {
	// 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceStorageScratch, scratchSpaceRequest, nodeInfo.RequestedResource().StorageScratch, allocatable.StorageScratch))
	// }
	// if allocatable.StorageOverlay > 0 && allocatable.StorageOverlay < assemblyRequest.StorageOverlay+nodeInfo.RequestedResource().StorageOverlay {
	// 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceStorageOverlay, assemblyRequest.StorageOverlay, nodeInfo.RequestedResource().StorageOverlay, allocatable.StorageOverlay))
	// }

	if glog.V(10) {
		if len(predicateFails) == 0 {
			// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
			// not logged. There is visible performance gain from it.
			glog.Infof("Schedule Assembly %+v on Node %+v is allowed, Node is running only %v out of %v Assemblys.",
				factoryName(factory), node.Name, len(nodeInfo.Assemblys()), allowedAssemblyNumber)
		}
	}
	return len(predicateFails) == 0, predicateFails, nil
}

// nodeMatchesNodeSelectorTerms checks if a node's labels satisfy a list of node selector terms,
// terms are ORed, and an empty list of terms will match nothing.
func nodeMatchesNodeSelectorTerms(node *v1.Node, nodeSelectorTerms []v1.NodeSelectorTerm) bool {
	for _, req := range nodeSelectorTerms {
		nodeSelector, err := v1helper.NodeSelectorRequirementsAsSelector(req.MatchExpressions)
		if err != nil {
			glog.V(10).Infof("Failed to parse MatchExpressions: %+v, regarding as not match.", req.MatchExpressions)
			return false
		}
		if nodeSelector.Matches(labels.Set(node.Labels)) {
			return true
		}
	}
	return false
}

// The factory can only schedule onto nodes that satisfy requirements in both NodeAffinity and nodeSelector.
func assemblyMatchesNodeLabels(factory *v1.CommonFactory, node *v1.Node) bool {
	// Check if node.Labels match factory.Spec.NodeSelector.
	if len(factory.Spec.NodeSelector) > 0 {
		selector := labels.SelectorFromSet(factory.Spec.NodeSelector)
		if !selector.Matches(labels.Set(node.Labels)) {
			return false
		}
	}

	// 1. nil NodeSelector matches all nodes (i.e. does not filter out any nodes)
	// 2. nil []NodeSelectorTerm (equivalent to non-nil empty NodeSelector) matches no nodes
	// 3. zero-length non-nil []NodeSelectorTerm matches no nodes also, just for simplicity
	// 4. nil []NodeSelectorRequirement (equivalent to non-nil empty NodeSelectorTerm) matches no nodes
	// 5. zero-length non-nil []NodeSelectorRequirement matches no nodes also, just for simplicity
	// 6. non-nil empty NodeSelectorRequirement is not allowed
	nodeAffinityMatches := true
	affinity := factory.Spec.Affinity
	if affinity != nil && affinity.NodeAffinity != nil {
		nodeAffinity := affinity.NodeAffinity
		// if no required NodeAffinity requirements, will do no-op, means select all nodes.
		// TODO: Replace next line with subsequent commented-out line when implement RequiredDuringSchedulingRequiredDuringExecution.
		if nodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution == nil {
			// if nodeAffinity.RequiredDuringSchedulingRequiredDuringExecution == nil && nodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution == nil {
			return true
		}

		// Match node selector for requiredDuringSchedulingRequiredDuringExecution.
		// TODO: Uncomment this block when implement RequiredDuringSchedulingRequiredDuringExecution.
		// if nodeAffinity.RequiredDuringSchedulingRequiredDuringExecution != nil {
		// 	nodeSelectorTerms := nodeAffinity.RequiredDuringSchedulingRequiredDuringExecution.NodeSelectorTerms
		// 	glog.V(10).Infof("Match for RequiredDuringSchedulingRequiredDuringExecution node selector terms %+v", nodeSelectorTerms)
		// 	nodeAffinityMatches = nodeMatchesNodeSelectorTerms(node, nodeSelectorTerms)
		// }

		// Match node selector for requiredDuringSchedulingIgnoredDuringExecution.
		if nodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution != nil {
			nodeSelectorTerms := nodeAffinity.RequiredDuringSchedulingIgnoredDuringExecution.NodeSelectorTerms
			glog.V(10).Infof("Match for RequiredDuringSchedulingIgnoredDuringExecution node selector terms %+v", nodeSelectorTerms)
			nodeAffinityMatches = nodeAffinityMatches && nodeMatchesNodeSelectorTerms(node, nodeSelectorTerms)
		}

	}
	return nodeAffinityMatches
}

// AssemblyMatchNodeSelector checks if a factory node selector matches the node label.
func AssemblyMatchNodeSelector(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}
	if assemblyMatchesNodeLabels(factory, node) {
		return true, nil, nil
	}
	return false, []algorithm.PredicateFailureReason{ErrNodeSelectorNotMatch}, nil
}

// AssemblyFitsHost checks if a factory spec node name matches the current node.
func AssemblyFitsHost(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// if len(factory.NodeName) == 0 {
	// 	return true, nil, nil
	// }
	// node := nodeInfo.Node()
	// if node == nil {
	// 	return false, nil, fmt.Errorf("node not found")
	// }
	// if factory.NodeName == node.Name {
	// 	return true, nil, nil
	// }
	// return false, []algorithm.PredicateFailureReason{ErrAssemblyNotMatchHostName}, nil
	return true, nil, nil
}

type NodeLabelChecker struct {
	labels   []string
	presence bool
}

func NewNodeLabelPredicate(labels []string, presence bool) algorithm.FitPredicate {
	labelChecker := &NodeLabelChecker{
		labels:   labels,
		presence: presence,
	}
	return labelChecker.CheckNodeLabelPresence
}

// CheckNodeLabelPresence checks whether all of the specified labels exists on a node or not, regardless of their value
// If "presence" is false, then returns false if any of the requested labels matches any of the node's labels,
// otherwise returns true.
// If "presence" is true, then returns false if any of the requested labels does not match any of the node's labels,
// otherwise returns true.
//
// Consider the cases where the nodes are placed in regions/zones/racks and these are identified by labels
// In some cases, it is required that only nodes that are part of ANY of the defined regions/zones/racks be selected
//
// Alternately, eliminating nodes that have a certain label, regardless of value, is also useful
// A node may have a label with "retiring" as key and the date as the value
// and it may be desirable to avoid scheduling new assemblys on this node
func (n *NodeLabelChecker) CheckNodeLabelPresence(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}

	var exists bool
	nodeLabels := labels.Set(node.Labels)
	for _, label := range n.labels {
		exists = nodeLabels.Has(label)
		if (exists && !n.presence) || (!exists && n.presence) {
			return false, []algorithm.PredicateFailureReason{ErrNodeLabelPresenceViolated}, nil
		}
	}
	return true, nil, nil
}

type ServiceAffinity struct {
	assemblyLister        algorithm.AssemblyLister
	serviceLister         algorithm.ServiceLister
	assemblyFactoryLister algorithm.AssemblyFactoryLister
	blockchainLister      algorithm.BlockChainFactoryLister
	nodeInfo              NodeInfo
	labels                []string
}

// serviceAffinityPrecomputation should be run once by the scheduler before looping through the Predicate.  It is a helper function that
// only should be referenced by NewServiceAffinityPredicate.
func (s *ServiceAffinity) serviceAffinityPrecomputation(pm *predicateMetadata) {
	if pm.assemblyFactory == nil {
		glog.Errorf("Cannot precompute service affinity, a factory is required to calculate service affinity.")
		return
	}

	var errSvc, errList error
	// Store services which match the factory.
	// ss := make([]*v1.Service, 0)
	//  pm.serviceAffinityMatchingAssemblyServices, errSvc = ss, nil // s.serviceLister.GetAssemblyServices(pm.factory)
	selector := CreateSelectorFromLabels(pm.assemblyFactory.Labels)
	// consider only the assemblys that belong to the same namespace
	allMatches := make([]*v1.CommonFactory, 0)
	allassemblyFactorys, errList := s.assemblyFactoryLister.List(selector)
	for _, af := range allassemblyFactorys {
		allMatches = append(allMatches, helperv2.AssemblyFactoryToCommonFactory(af))
	}
	allblockchainFactorys, errList := s.blockchainLister.List(selector)
	for _, bf := range allblockchainFactorys {
		allMatches = append(allMatches, helperv2.BlockchainFactoryToCommonFactory(bf))
	}

	// In the future maybe we will return them as part of the function.
	if errSvc != nil || errList != nil || len(allMatches) == 0 {
		glog.Errorf("Some Error were found while precomputing svc affinity: \nservices:%v , \nassemblys:%v", errSvc, errList)
	}
	pm.serviceAffinityMatchingAssemblyList = FilterFactorysByNamespace(allMatches, pm.assemblyFactory.Namespace)
}

func NewServiceAffinityPredicate(
	assemblyLister algorithm.AssemblyLister,
	asmFactoryLister algorithm.AssemblyFactoryLister,
	blockchainLister algorithm.BlockChainFactoryLister,
	serviceLister algorithm.ServiceLister,
	nodeInfo NodeInfo, labels []string) (algorithm.FitPredicate, PredicateMetadataModifier) {
	affinity := &ServiceAffinity{
		assemblyLister:        assemblyLister,
		serviceLister:         serviceLister,
		assemblyFactoryLister: asmFactoryLister,
		blockchainLister:      blockchainLister,
		nodeInfo:              nodeInfo,
		labels:                labels,
	}
	return affinity.checkServiceAffinity, affinity.serviceAffinityPrecomputation
}

// checkServiceAffinity is a predicate which matches nodes in such a way to force that
// ServiceAffinity.labels are homogenous for assemblys that are scheduled to a node.
// (i.e. it returns true IFF this factory can be added to this node such that all other assemblys in
// the same service are running on nodes with
// the exact same ServiceAffinity.label values).
//
// For example:
// If the first factory of a service was scheduled to a node with label "region=foo",
// all the other subsequent assemblys belong to the same service will be schedule on
// nodes with the same "region=foo" label.
//
// Details:
//
// If (the svc affinity labels are not a subset of factory's label selectors )
// 	The factory has all information necessary to check affinity, the factory's label selector is sufficient to calculate
// 	the match.
// Otherwise:
// 	Create an "implicit selector" which guarantees assemblys will land on nodes with similar values
// 	for the affinity labels.
//
// 	To do this, we "reverse engineer" a selector by introspecting existing assemblys running under the same service+namespace.
//	These backfilled labels in the selector "L" are defined like so:
// 		- L is a label that the ServiceAffinity object needs as a matching constraints.
// 		- L is not defined in the factory itself already.
// 		- and SOME factory, from a service, in the same namespace, ALREADY scheduled onto a node, has a matching value.
//
// WARNING: This Predicate is NOT guaranteed to work if some of the predicateMetadata data isn't precomputed...
// For that reason it is not exported, i.e. it is highly coupled to the implementation of the FitPredicate construction.
func (s *ServiceAffinity) checkServiceAffinity(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var services []*v1.Service
	var factorys []*v1.CommonFactory
	if pm, ok := meta.(*predicateMetadata); ok && (pm.serviceAffinityMatchingAssemblyList != nil || pm.serviceAffinityMatchingAssemblyServices != nil) {
		services = pm.serviceAffinityMatchingAssemblyServices
		factorys = pm.serviceAffinityMatchingAssemblyList
	} else {
		// Make the predicate resilient in case metadata is missing.
		pm = &predicateMetadata{assemblyFactory: factory}
		s.serviceAffinityPrecomputation(pm)
		factorys, services = pm.serviceAffinityMatchingAssemblyList, pm.serviceAffinityMatchingAssemblyServices
	}
	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}
	// check if the factory being scheduled has the affinity labels specified in its NodeSelector
	affinityLabels := FindLabelsInSet(s.labels, labels.Set(factory.Spec.NodeSelector))
	// Step 1: If we don't have all constraints, introspect nodes to find the missing constraints.
	if len(s.labels) > len(affinityLabels) {
		if len(services) > 0 {
			if len(factorys) > 0 {
				nodeWithAffinityLabels, err := s.nodeInfo.GetNodeInfo("") // assemblys[0].NodeName
				if err != nil {
					return false, nil, err
				}
				AddUnsetLabelsToMap(affinityLabels, s.labels, labels.Set(nodeWithAffinityLabels.Labels))
			}
		}
	}
	// Step 2: Finally complete the affinity predicate based on whatever set of predicates we were able to find.
	if CreateSelectorFromLabels(affinityLabels).Matches(labels.Set(node.Labels)) {
		return true, nil, nil
	}
	return false, []algorithm.PredicateFailureReason{ErrServiceAffinityViolated}, nil
}

// AssemblyFitsHostPorts checks if a node has free ports for the requested factory ports.
func AssemblyFitsHostPorts(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var wantPorts map[int]bool
	if predicateMeta, ok := meta.(*predicateMetadata); ok {
		wantPorts = predicateMeta.assemblyPorts
	} else {
		// We couldn't parse metadata - fallback to computing it.
		wantPorts = schedutil.GetUsedPorts(factory)
	}
	if len(wantPorts) == 0 {
		return true, nil, nil
	}

	existingPorts := nodeInfo.UsedPorts()
	for wport := range wantPorts {
		if wport != 0 && existingPorts[wport] {
			return false, []algorithm.PredicateFailureReason{ErrAssemblyNotFitsHostPorts}, nil
		}
	}
	return true, nil, nil
}

// search two arrays and return true if they have at least one common element; return false otherwise
func haveSame(a1, a2 []string) bool {
	m := map[string]int{}

	for _, val := range a1 {
		m[val] = 1
	}
	for _, val := range a2 {
		m[val] = m[val] + 1
	}
	for _, val := range m {
		if val > 1 {
			return true
		}
	}
	return false
}

// GeneralPredicates checks whether noncriticalPredicates and EssentialPredicates pass. noncriticalPredicates are the predicates
// that only non-critical assemblys need and EssentialPredicates are the predicates that all assemblys, including critical assemblys, need
func GeneralPredicates(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var predicateFails []algorithm.PredicateFailureReason
	fit, reasons, err := noncriticalPredicates(factory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	fit, reasons, err = EssentialPredicates(factory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	return len(predicateFails) == 0, predicateFails, nil
}

// noncriticalPredicates are the predicates that only non-critical assemblys need
func noncriticalPredicates(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var predicateFails []algorithm.PredicateFailureReason
	fit, reasons, err := AssemblyFitsResources(factory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	return len(predicateFails) == 0, predicateFails, nil
}

// EssentialPredicates are the predicates that all assemblys, including critical assemblys, need
func EssentialPredicates(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var predicateFails []algorithm.PredicateFailureReason
	fit, reasons, err := AssemblyFitsHost(factory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	// TODO: AssemblyFitsHostPorts is essential for now, but nodelet should ideally
	//       preempt assemblys to free up host ports too
	fit, reasons, err = AssemblyFitsHostPorts(factory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	fit, reasons, err = AssemblyMatchNodeSelector(factory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}
	return len(predicateFails) == 0, predicateFails, nil
}

type AssemblyAffinityChecker struct {
	info                  NodeInfo
	assemblyFactoryLister algorithm.AssemblyFactoryLister
	blockchainLister      algorithm.BlockChainFactoryLister
	assemblyLister        algorithm.AssemblyLister
}

func NewAssemblyAffinityPredicate(
	info NodeInfo,
	assemblyLister algorithm.AssemblyLister,
	assemblyFactoryLister algorithm.AssemblyFactoryLister,
	blockchainLister algorithm.BlockChainFactoryLister) algorithm.FitPredicate {
	checker := &AssemblyAffinityChecker{
		info:             info,
		assemblyLister:   assemblyLister,
		blockchainLister: blockchainLister,
	}
	return checker.InterAssemblyAffinityMatches
}

// InterAssemblyAffinityMatches checks if a factory can be scheduled on the specified node with factory affinity/anti-affinity configuration.
// First return value indicates whether a factory can be scheduled on the specified node while the second return value indicates the
// predicate failure reasons if the factory cannot be scheduled on the specified node.
func (c *AssemblyAffinityChecker) InterAssemblyAffinityMatches(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}
	if !c.satisfiesExistingAssemblysAntiAffinity(factory, meta, node) {
		return false, []algorithm.PredicateFailureReason{ErrAssemblyAffinityNotMatch}, nil
	}

	// Now check if <factory> requirements will be satisfied on this node.
	affinity := factory.Spec.Affinity
	if affinity == nil || (affinity.AssemblyAffinity == nil && affinity.AssemblyAntiAffinity == nil) {
		return true, nil, nil
	}
	if !c.satisfiesAssemblysAffinityAntiAffinity(factory, node, affinity) {
		return false, []algorithm.PredicateFailureReason{ErrAssemblyAffinityNotMatch}, nil
	}

	if glog.V(10) {
		// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
		// not logged. There is visible performance gain from it.
		glog.Infof("Schedule Assembly %+v on Node %+v is allowed, factory (anti)affinity constraints satisfied",
			factoryName(factory), node.Name)
	}
	return true, nil, nil
}

// anyAssemblyMatchesAssemblyAffinityTerm checks if any of given assemblys can match the specific assemblyAffinityTerm.
// First return value indicates whether a matching factory exists on a node that matches the topology key,
// while the second return value indicates whether a matching factory exists anywhere.
// TODO: Do we really need any factory matching, or all assemblys matching? I think the latter.
func (c *AssemblyAffinityChecker) anyAssemblyMatchesAssemblyAffinityTerm(factory *v1.CommonFactory, allFactorys []*v1.CommonFactory, node *v1.Node, term *v1.AssemblyAffinityTerm) (bool, bool, error) {
	if len(term.TopologyKey) == 0 {
		return false, false, fmt.Errorf("empty topologyKey is not allowed except for PreferredDuringScheduling factory anti-affinity")
	}
	matchingAssemblyExists := false
	namespaces := priorityutil.GetNamespacesFromCommonFactoryAffinityTerm(factory, term)
	selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
	if err != nil {
		return false, false, err
	}
	for _, existingAssembly := range allFactorys {
		match := priorityutil.FactoryMatchesTermsNamespaceAndSelector(existingAssembly, namespaces, selector)
		if match {
			matchingAssemblyExists = true
			existingAssemblyNode, err := c.info.GetNodeInfo("") // existingAssembly.NodeName
			if err != nil {
				return false, matchingAssemblyExists, err
			}
			if priorityutil.NodesHaveSameTopologyKey(node, existingAssemblyNode, term.TopologyKey) {
				return true, matchingAssemblyExists, nil
			}
		}
	}
	return false, matchingAssemblyExists, nil
}

func getAssemblyAffinityTerms(assemblyAffinity *v1.AssemblyAffinity) (terms []v1.AssemblyAffinityTerm) {
	if assemblyAffinity != nil {
		if len(assemblyAffinity.RequiredDuringSchedulingIgnoredDuringExecution) != 0 {
			terms = assemblyAffinity.RequiredDuringSchedulingIgnoredDuringExecution
		}
		// TODO: Uncomment this block when implement RequiredDuringSchedulingRequiredDuringExecution.
		//if len(assemblyAffinity.RequiredDuringSchedulingRequiredDuringExecution) != 0 {
		//	terms = append(terms, assemblyAffinity.RequiredDuringSchedulingRequiredDuringExecution...)
		//}
	}
	return terms
}

func getAssemblyAntiAffinityTerms(assemblyAntiAffinity *v1.AssemblyAntiAffinity) (terms []v1.AssemblyAffinityTerm) {
	if assemblyAntiAffinity != nil {
		if len(assemblyAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution) != 0 {
			terms = assemblyAntiAffinity.RequiredDuringSchedulingIgnoredDuringExecution
		}
		// TODO: Uncomment this block when implement RequiredDuringSchedulingRequiredDuringExecution.
		//if len(assemblyAntiAffinity.RequiredDuringSchedulingRequiredDuringExecution) != 0 {
		//	terms = append(terms, assemblyAntiAffinity.RequiredDuringSchedulingRequiredDuringExecution...)
		//}
	}
	return terms
}

func getMatchingAntiAffinityTerms(factory *v1.CommonFactory, nodeInfoMap map[string]*schedulercache.NodeInfo) ([]matchingAssemblyAntiAffinityTerm, error) {
	allNodeNames := make([]string, 0, len(nodeInfoMap))
	for name := range nodeInfoMap {
		allNodeNames = append(allNodeNames, name)
	}

	var lock sync.Mutex
	var result []matchingAssemblyAntiAffinityTerm
	var firstError error
	appendResult := func(toAppend []matchingAssemblyAntiAffinityTerm) {
		lock.Lock()
		defer lock.Unlock()
		result = append(result, toAppend...)
	}
	catchError := func(err error) {
		lock.Lock()
		defer lock.Unlock()
		if firstError == nil {
			firstError = err
		}
	}

	processNode := func(i int) {
		nodeInfo := nodeInfoMap[allNodeNames[i]]
		node := nodeInfo.Node()
		if node == nil {
			catchError(fmt.Errorf("node not found"))
			return
		}
		var nodeResult []matchingAssemblyAntiAffinityTerm
		for _, existingAssembly := range nodeInfo.FactorysWithAffinity() {
			affinity := existingAssembly.Spec.Affinity
			if affinity == nil {
				continue
			}
			for _, term := range getAssemblyAntiAffinityTerms(affinity.AssemblyAntiAffinity) {
				namespaces := priorityutil.GetNamespacesFromCommonFactoryAffinityTerm(existingAssembly, &term)
				selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
				if err != nil {
					catchError(err)
					return
				}
				if priorityutil.FactoryMatchesTermsNamespaceAndSelector(factory, namespaces, selector) {
					nodeResult = append(nodeResult, matchingAssemblyAntiAffinityTerm{term: &term, node: node})
				}
			}
		}
		if len(nodeResult) > 0 {
			appendResult(nodeResult)
		}
	}
	workqueue.Parallelize(16, len(allNodeNames), processNode)
	return result, firstError
}

func (c *AssemblyAffinityChecker) getMatchingAntiAffinityTerms(factory *v1.CommonFactory, allFactorys []*v1.CommonFactory) ([]matchingAssemblyAntiAffinityTerm, error) {
	var result []matchingAssemblyAntiAffinityTerm
	for _, existingAssembly := range allFactorys {
		affinity := existingAssembly.Spec.Affinity
		if affinity != nil && affinity.AssemblyAntiAffinity != nil {
			existingAssemblyNode, err := c.info.GetNodeInfo("") // existingAssembly.NodeName
			if err != nil {
				return nil, err
			}
			for _, term := range getAssemblyAntiAffinityTerms(affinity.AssemblyAntiAffinity) {
				namespaces := priorityutil.GetNamespacesFromCommonFactoryAffinityTerm(existingAssembly, &term)
				selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
				if err != nil {
					return nil, err
				}
				if priorityutil.FactoryMatchesTermsNamespaceAndSelector(factory, namespaces, selector) {
					result = append(result, matchingAssemblyAntiAffinityTerm{term: &term, node: existingAssemblyNode})
				}
			}
		}
	}
	return result, nil
}

// Checks if scheduling the factory onto this node would break any anti-affinity
// rules indicated by the existing assemblys.
func (c *AssemblyAffinityChecker) satisfiesExistingAssemblysAntiAffinity(factory *v1.CommonFactory, meta interface{}, node *v1.Node) bool {
	var matchingTerms []matchingAssemblyAntiAffinityTerm
	if predicateMeta, ok := meta.(*predicateMetadata); ok {
		matchingTerms = predicateMeta.matchingAntiAffinityTerms
	} else {

		allFactorys := make([]*v1.CommonFactory, 0)
		allassemblyFactorys, err := c.assemblyFactoryLister.List(labels.Everything())
		if err != nil {
			glog.Errorf("Failed to get all assemblys, %+v", err)
			return false
		}
		for _, af := range allassemblyFactorys {
			allFactorys = append(allFactorys, helperv2.AssemblyFactoryToCommonFactory(af))
		}
		allblockchainFactorys, err := c.blockchainLister.List(labels.Everything())
		if err != nil {
			glog.Errorf("Failed to get all assemblys, %+v", err)
			return false
		}
		for _, bf := range allblockchainFactorys {
			allFactorys = append(allFactorys, helperv2.BlockchainFactoryToCommonFactory(bf))
		}

		if matchingTerms, err = c.getMatchingAntiAffinityTerms(factory, allFactorys); err != nil {
			glog.Errorf("Failed to get all terms that factory %+v matches, err: %+v", factoryName(factory), err)
			return false
		}
	}
	for _, term := range matchingTerms {
		if len(term.term.TopologyKey) == 0 {
			glog.Error("Empty topologyKey is not allowed except for PreferredDuringScheduling factory anti-affinity")
			return false
		}
		if priorityutil.NodesHaveSameTopologyKey(node, term.node, term.term.TopologyKey) {
			glog.V(10).Infof("Cannot schedule factory %+v onto node %v,because of AssemblyAntiAffinityTerm %v",
				factoryName(factory), node.Name, term.term)
			return false
		}
	}
	if glog.V(10) {
		// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
		// not logged. There is visible performance gain from it.
		glog.Infof("Schedule Assembly %+v on Node %+v is allowed, existing assemblys anti-affinity rules satisfied.",
			factoryName(factory), node.Name)
	}
	return true
}

// Checks if scheduling the factory onto this node would break any rules of this factory.
func (c *AssemblyAffinityChecker) satisfiesAssemblysAffinityAntiAffinity(factory *v1.CommonFactory, node *v1.Node, affinity *v1.Affinity) bool {
	// TODO:**
	allFactorys := make([]*v1.CommonFactory, 0)
	allassemblyFactorys, err := c.assemblyFactoryLister.List(labels.Everything())
	if err != nil {
		glog.Errorf("Failed to get all assemblys, %+v", err)
		return false
	}
	for _, af := range allassemblyFactorys {
		allFactorys = append(allFactorys, helperv2.AssemblyFactoryToCommonFactory(af))
	}
	allblockchainFactorys, err := c.blockchainLister.List(labels.Everything())
	if err != nil {
		glog.Errorf("Failed to get all assemblys, %+v", err)
		return false
	}
	for _, bf := range allblockchainFactorys {
		allFactorys = append(allFactorys, helperv2.BlockchainFactoryToCommonFactory(bf))
	}

	// Check all affinity terms.
	for _, term := range getAssemblyAffinityTerms(affinity.AssemblyAffinity) {
		termMatches, matchingAssemblyExists, err := c.anyAssemblyMatchesAssemblyAffinityTerm(factory, allFactorys, node, &term)
		if err != nil {
			glog.Errorf("Cannot schedule factory %+v onto node %v,because of AssemblyAffinityTerm %v, err: %v",
				factoryName(factory), node.Name, term, err)
			return false
		}
		if !termMatches {
			// If the requirement matches a factory's own labels are namespace, and there are
			// no other such assemblys, then disregard the requirement. This is necessary to
			// not block forever because the first factory of the collection can't be scheduled.
			if matchingAssemblyExists {
				glog.V(10).Infof("Cannot schedule factory %+v onto node %v,because of AssemblyAffinityTerm %v, err: %v",
					factoryName(factory), node.Name, term, err)
				return false
			}
			namespaces := priorityutil.GetNamespacesFromCommonFactoryAffinityTerm(factory, &term)
			selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
			if err != nil {
				glog.Errorf("Cannot parse selector on term %v for factory %v. Details %v",
					term, factoryName(factory), err)
				return false
			}
			match := priorityutil.FactoryMatchesTermsNamespaceAndSelector(factory, namespaces, selector)
			if !match {
				glog.V(10).Infof("Cannot schedule factory %+v onto node %v,because of AssemblyAffinityTerm %v, err: %v",
					factoryName(factory), node.Name, term, err)
				return false
			}
		}
	}

	// Check all anti-affinity terms.
	for _, term := range getAssemblyAntiAffinityTerms(affinity.AssemblyAntiAffinity) {
		termMatches, _, err := c.anyAssemblyMatchesAssemblyAffinityTerm(factory, allFactorys, node, &term)
		if err != nil || termMatches {
			glog.V(10).Infof("Cannot schedule factory %+v onto node %v,because of AssemblyAntiAffinityTerm %v, err: %v",
				factoryName(factory), node.Name, term, err)
			return false
		}
	}

	if glog.V(10) {
		// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
		// not logged. There is visible performance gain from it.
		glog.Infof("Schedule Assembly %+v on Node %+v is allowed, factory afinnity/anti-affinity constraints satisfied.",
			factoryName(factory), node.Name)
	}
	return true
}

// AssemblyToleratesNodeTaints checks if a factory tolertaions can tolerate the node taints
func AssemblyToleratesNodeTaints(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	return assemblyToleratesNodeTaints(factory, nodeInfo, func(t *v1.Taint) bool {
		// AssemblyToleratesNodeTaints is only interested in NoSchedule and NoExecute taints.
		return t.Effect == v1.TaintEffectNoSchedule || t.Effect == v1.TaintEffectNoExecute
	})
}

// AssemblyToleratesNodeNoExecuteTaints checks if a factory tolertaions can tolerate the node's NoExecute taints
func AssemblyToleratesNodeNoExecuteTaints(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	return assemblyToleratesNodeTaints(factory, nodeInfo, func(t *v1.Taint) bool {
		return t.Effect == v1.TaintEffectNoExecute
	})
}

func assemblyToleratesNodeTaints(factory *v1.CommonFactory, nodeInfo *schedulercache.NodeInfo, filter func(t *v1.Taint) bool) (bool, []algorithm.PredicateFailureReason, error) {
	taints, err := nodeInfo.Taints()
	if err != nil {
		return false, nil, err
	}

	if v1helper.TolerationsTolerateTaintsWithFilter(factory.Spec.Tolerations, taints, filter) {
		return true, nil, nil
	}
	return false, []algorithm.PredicateFailureReason{ErrTaintsTolerationsNotMatch}, nil
}

// isAssemblyBestEffort checks if factory is scheduled with best-effort QoS
func isAssemblyBestEffort(factory *v1.CommonFactory) bool {
	return v1qos.GetAssemblyFactoryQOS(factory) == v1.AssemblyQOSBestEffort
}

// CheckNodeMemoryPressurePredicate checks if a factory can be scheduled on a node
// reporting memory pressure condition.
func CheckNodeMemoryPressurePredicate(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var assemblyBestEffort bool
	if predicateMeta, ok := meta.(*predicateMetadata); ok {
		assemblyBestEffort = predicateMeta.assemblyBestEffort
	} else {
		// We couldn't parse metadata - fallback to computing it.
		assemblyBestEffort = isAssemblyBestEffort(factory)
	}
	// factory is not BestEffort factory
	if !assemblyBestEffort {
		return true, nil, nil
	}

	// check if node is under memory preasure
	if nodeInfo.MemoryPressureCondition() == v1.ConditionTrue {
		return false, []algorithm.PredicateFailureReason{ErrNodeUnderMemoryPressure}, nil
	}
	return true, nil, nil
}

// CheckNodeDiskPressurePredicate checks if a factory can be scheduled on a node
// reporting disk pressure condition.
func CheckNodeDiskPressurePredicate(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// check if node is under disk preasure
	if nodeInfo.DiskPressureCondition() == v1.ConditionTrue {
		return false, []algorithm.PredicateFailureReason{ErrNodeUnderDiskPressure}, nil
	}
	return true, nil, nil
}

type VolumeNodeChecker struct {
	pvInfo  PersistentVolumeInfo
	pvcInfo PersistentVolumeClaimInfo
	client  clientset.Interface
}

// VolumeNodeChecker evaluates if a factory can fit due to the volumes it requests, given
// that some volumes have node topology constraints, particularly when using Local PVs.
// The requirement is that any factory that uses a PVC that is bound to a PV with topology constraints
// must be scheduled to a node that satisfies the PV's topology labels.
func NewVolumeNodePredicate(pvInfo PersistentVolumeInfo, pvcInfo PersistentVolumeClaimInfo, client clientset.Interface) algorithm.FitPredicate {
	c := &VolumeNodeChecker{
		pvInfo:  pvInfo,
		pvcInfo: pvcInfo,
		client:  client,
	}
	return c.predicate
}

func (c *VolumeNodeChecker) predicate(factory *v1.CommonFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	if !utilfeature.DefaultFeatureGate.Enabled(features.PersistentLocalVolumes) {
		return true, nil, nil
	}

	// If a factory doesn't have any volume attached to it, the predicate will always be true.
	// Thus we make a fast path for it, to avoid unnecessary computations in this case.
	// if len(factory.Spec.Volumes) == 0 {
	// 	return true, nil, nil
	// }

	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}

	// glog.V(2).Infof("Checking for prebound volumes with node affinity")
	// namespace := factory.Namespace
	// manifest := &(factory.Spec)
	// for i := range manifest.Volumes {
	// 	volume := &manifest.Volumes[i]
	// 	if volume.PersistentVolumeClaim == nil {
	// 		continue
	// 	}
	// 	pvcName := volume.PersistentVolumeClaim.ClaimName
	// 	if pvcName == "" {
	// 		return false, nil, fmt.Errorf("PersistentVolumeClaim had no name")
	// 	}
	// 	pvc, err := c.pvcInfo.GetPersistentVolumeClaimInfo(namespace, pvcName)
	// 	if err != nil {
	// 		return false, nil, err
	// 	}
	//
	// 	if pvc == nil {
	// 		return false, nil, fmt.Errorf("PersistentVolumeClaim was not found: %q", pvcName)
	// 	}
	// 	pvName := pvc.Spec.VolumeName
	// 	if pvName == "" {
	// 		return false, nil, fmt.Errorf("PersistentVolumeClaim is not bound: %q", pvcName)
	// 	}
	//
	// 	pv, err := c.pvInfo.GetPersistentVolumeInfo(pvName)
	// 	if err != nil {
	// 		return false, nil, err
	// 	}
	// 	if pv == nil {
	// 		return false, nil, fmt.Errorf("PersistentVolume not found: %q", pvName)
	// 	}
	//
	// 	// err = volumeutil.CheckNodeAffinity(pv, node.Labels)
	// 	// if err != nil {
	// 	// 	glog.V(2).Infof("Won't schedule factory %q onto node %q due to volume %q node mismatch: %v", factory.Name, node.Name, pvName, err.Error())
	// 	// 	return false, []algorithm.PredicateFailureReason{ErrVolumeNodeConflict}, nil
	// 	// }
	// 	glog.V(4).Infof("VolumeNode predicate allows node %q for factory %q due to volume %q", node.Name, factory.Name, pvName)
	// }
	return true, nil, nil
}

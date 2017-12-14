// Copyright (c) 2017 RioCorp Inc.

package predicates

import (
	"fmt"
	// "math/rand"
	// "strconv"
	"sync"
	// "time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	apierrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	// utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
	v1qos "gitlab.com/rioos/beedi/pkg/api/v1/helper/qos"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/features"
	nodeletapis "gitlab.com/rioos/beedi/pkg/nodelet/apis"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	priorityutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/priorities/util"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	schedutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	"gitlab.com/rioos/beedi/rio.io/metrics/pkg/client/clientset_generated/clientset"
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
	assemblyFactory                         *v1.AssemblyFactory
	assemblyBestEffort                      bool
	assemblyRequest                         *schedulercache.Resource
	assemblyPorts                           map[int]bool
	matchingAntiAffinityTerms               []matchingAssemblyAntiAffinityTerm
	serviceAffinityMatchingAssemblyList     []*v1.AssemblyFactory
	serviceAffinityMatchingAssemblyServices []*v1.Service
}

func isVolumeConflict(volume v1.Volume, assemblyfactory *v1.AssemblyFactory) bool {
	// fast path if there is no conflict checking targets.
	if volume.GCEPersistentDisk == nil && volume.AWSElasticBlockStore == nil && volume.RBD == nil && volume.ISCSI == nil {
		return false
	}

	// for _, existingVolume := range assemblyfactory.Spec.Volumes {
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

// NoDiskConflict evaluates if a assemblyfactory can fit due to the volumes it requests, and those that
// are already mounted. If there is already a volume mounted on that node, another assemblyfactory that uses the same volume
// can't be scheduled there.
// This is GCE, Amazon EBS, and Ceph RBD specific for now:
// - GCE PD allows multiple mounts as long as they're all read-only
// - AWS EBS forbids any two assemblys mounting the same volume ID
// - Ceph RBD forbids if any two assemblys share at least same monitor, and match pool and image.
// - ISCSI forbids if any two assemblys share at least same IQN, LUN and Target
// TODO: migrate this into some per-volume specific code?
func NoDiskConflict(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// for _, v := range assemblyfactory.Spec.Volumes {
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

// NewMaxPDVolumeCountPredicate creates a predicate which evaluates whether a assemblyfactory can fit based on the
// number of volumes which match a filter that it requests, and those that are already present.  The
// maximum number is configurable to accommodate different systems.
//
// The predicate looks for both volumes used directly, as well as PVC volumes that are backed by relevant volume
// types, counts the number of unique volumes, and rejects the new assemblyfactory if it would place the total count over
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

func (c *MaxPDVolumeCountChecker) predicate(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// // If a assemblyfactory doesn't have any volume attached to it, the predicate will always be true.
	// // Thus we make a fast path for it, to avoid unnecessary computations in this case.
	// if len(assemblyfactory.Spec.Volumes) == 0 {
	// 	return true, nil, nil
	// }
	//
	// newVolumes := make(map[string]bool)
	// if err := c.filterVolumes(assemblyfactory.Spec.Volumes, assemblyfactory.Namespace, newVolumes); err != nil {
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

// VolumeZonePredicate evaluates if a assemblyfactory can fit due to the volumes it requests, given
// that some volumes may have zone scheduling constraints.  The requirement is that any
// volume zone-labels must match the equivalent zone-labels on the node.  It is OK for
// the node to have more zone-label constraints (for example, a hypothetical replicated
// volume might allow region-wide access)
//
// Currently this is only supported with PersistentVolumeClaims, and looks to the labels
// only on the bound PersistentVolume.
//
// Working with volumes declared inline in the assemblyfactory specification (i.e. not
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

func (c *VolumeZoneChecker) predicate(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// If a assemblyfactory doesn't have any volume attached to it, the predicate will always be true.
	// Thus we make a fast path for it, to avoid unnecessary computations in this case.
	// if len(assemblyfactory.Spec.Volumes) == 0 {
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

	// namespace := assemblyfactory.Namespace
	// manifest := &(assemblyfactory.Spec)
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
	// 				glog.V(10).Infof("Won't schedule assemblyfactory %q onto node %q due to volume %q (mismatch on %q)", assemblyfactory.Name, node.Name, pvName, k)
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
// TODO: have change get resources form AssemblyFactory flavor instead of Default
func GetResourceRequest(assemblyfactory *v1.AssemblyFactory) *schedulercache.Resource {
	// cpu := assemblyfactory.CPU()
	// mem := assemblyfactory.Memory()
	// stg := assemblyfactory.Storage()
	result := &schedulercache.Resource{
		MilliCPU: 1,
		Memory:   1073741824,
		// StorageScratch: 0,
		// StorageOverlay: 0,
		// AllowedAssemblyNumber: 0,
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

	// for _, container := range assemblyfactory.Spec.Containers {
	// 	result.Add(container.Resources.Requests)
	// }
	//
	// // Account for storage requested by emptydir volumes
	// // If the storage medium is memory, should exclude the size
	// for _, vol := range assemblyfactory.Spec.Volumes {
	// 	if vol.EmptyDir != nil && vol.EmptyDir.Medium != v1.StorageMediumMemory {
	// 		result.StorageScratch += vol.EmptyDir.SizeLimit.Value()
	// 	}
	// }
	//
	// // take max_resource(sum_assembly, any_init_container)
	// for _, container := range assemblyfactory.Spec.InitContainers {
	// 	for rName, rQuantity := range container.Resources.Requests {
	// 		switch rName {
	// 		case v1.ResourceMemory:
	// 			if mem := rQuantity.Value(); mem > result.Memory {
	// 				result.Memory = mem
	// 			}
	// 		case v1.ResourceCPU:
	// 			if cpu := rQuantity.MilliValue(); cpu > result.MilliCPU {
	// 				result.MilliCPU = cpu
	// 			}
	// 		case v1.ResourceNvidiaGPU:
	// 			if gpu := rQuantity.Value(); gpu > result.NvidiaGPU {
	// 				result.NvidiaGPU = gpu
	// 			}
	// 		case v1.ResourceStorageOverlay:
	// 			if overlay := rQuantity.Value(); overlay > result.StorageOverlay {
	// 				result.StorageOverlay = overlay
	// 			}
	// 		default:
	// 			if v1helper.IsOpaqueIntResourceName(rName) {
	// 				value := rQuantity.Value()
	// 				if value > result.OpaqueIntResources[rName] {
	// 					result.SetOpaque(rName, value)
	// 				}
	// 			}
	// 		}
	// 	}
	// }

	return result
}

func assemblyfactoryName(assemblyfactory *v1.AssemblyFactory) string {
	return assemblyfactory.Namespace + "/" + assemblyfactory.Name
}

// AssemblyFitsResources checks if a node has sufficient resources, such as cpu, memory, gpu, opaque int resources etc to run a assemblyfactory.
// First return value indicates whether a node has sufficient resources to run a assemblyfactory while the second return value indicates the
// predicate failure reasons if the node has insufficient resources to run the assemblyfactory.
func AssemblyFitsResources(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var predicateFails []algorithm.PredicateFailureReason
	//
	// glog.V(4).Infof("********AssemblyFitsResources****************")
	// node := nodeInfo.Node()
	// if node == nil {
	// 	return false, nil, fmt.Errorf("node not found")
	// }
	// glog.V(4).Infof("********AssemblyFitsResources*********nodeInfo*******%v",node)
	//
	// allowedAssemblyNumber := nodeInfo.AllowedAssemblyNumber()
	// // if len(nodeInfo.Assemblys())+1 > allowedAssemblyNumber {
	// // 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceAssemblys, 1, int64(len(nodeInfo.Assemblys())), int64(allowedAssemblyNumber)))
	// // }
	//
	// var assemblyRequest *schedulercache.Resource
	// if predicateMeta, ok := meta.(*predicateMetadata); ok {
	// 	assemblyRequest = predicateMeta.assemblyRequest
	// } else {
	// 	// We couldn't parse metadata - fallback to computing it.
	// 	assemblyRequest = GetResourceRequest(assemblyfactory)
	// }
	// 	glog.V(4).Infof("********AssemblyFitsResources*********assemblyRequest*******",assemblyRequest)
	// if assemblyRequest.MilliCPU == 0 && assemblyRequest.Memory == 0 && assemblyRequest.NvidiaGPU == 0 && assemblyRequest.StorageOverlay == 0 && assemblyRequest.StorageScratch == 0 && len(assemblyRequest.OpaqueIntResources) == 0 {
	// 	return len(predicateFails) == 0, predicateFails, nil
	// }
	//
	// allocatable := nodeInfo.AllocatableResource()
	// if allocatable.MilliCPU < assemblyRequest.MilliCPU+nodeInfo.RequestedResource().MilliCPU {
	// 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceCPU, assemblyRequest.MilliCPU, nodeInfo.RequestedResource().MilliCPU, allocatable.MilliCPU))
	// }
	// if allocatable.Memory < assemblyRequest.Memory+nodeInfo.RequestedResource().Memory {
	// 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceMemory, assemblyRequest.Memory, nodeInfo.RequestedResource().Memory, allocatable.Memory))
	// }
	// if allocatable.NvidiaGPU < assemblyRequest.NvidiaGPU+nodeInfo.RequestedResource().NvidiaGPU {
	// 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceNvidiaGPU, assemblyRequest.NvidiaGPU, nodeInfo.RequestedResource().NvidiaGPU, allocatable.NvidiaGPU))
	// }
	//
	// // scratchSpaceRequest := assemblyRequest.StorageScratch
	// // if allocatable.StorageOverlay == 0 {
	// // 	scratchSpaceRequest += assemblyRequest.StorageOverlay
	// // 	//scratchSpaceRequest += nodeInfo.RequestedResource().StorageOverlay
	// // 	nodeScratchRequest := nodeInfo.RequestedResource().StorageOverlay + nodeInfo.RequestedResource().StorageScratch
	// // 	if allocatable.StorageScratch < scratchSpaceRequest+nodeScratchRequest {
	// // 		predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceStorageScratch, scratchSpaceRequest, nodeScratchRequest, allocatable.StorageScratch))
	// // 	}
	// //
	// // } else if allocatable.StorageScratch < scratchSpaceRequest+nodeInfo.RequestedResource().StorageScratch {
	// // 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceStorageScratch, scratchSpaceRequest, nodeInfo.RequestedResource().StorageScratch, allocatable.StorageScratch))
	// // }
	// // if allocatable.StorageOverlay > 0 && allocatable.StorageOverlay < assemblyRequest.StorageOverlay+nodeInfo.RequestedResource().StorageOverlay {
	// // 	predicateFails = append(predicateFails, NewInsufficientResourceError(v1.ResourceStorageOverlay, assemblyRequest.StorageOverlay, nodeInfo.RequestedResource().StorageOverlay, allocatable.StorageOverlay))
	// // }
	//
	// // for rName, rQuant := range assemblyRequest.OpaqueIntResources {
	// // 	if allocatable.OpaqueIntResources[rName] < rQuant+nodeInfo.RequestedResource().OpaqueIntResources[rName] {
	// // 		predicateFails = append(predicateFails, NewInsufficientResourceError(rName, assemblyRequest.OpaqueIntResources[rName], nodeInfo.RequestedResource().OpaqueIntResources[rName], allocatable.OpaqueIntResources[rName]))
	// // 	}
	// // }
	//
	// if glog.V(10) {
	// 	if len(predicateFails) == 0 {
	// 		// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
	// 		// not logged. There is visible performance gain from it.
	// 		glog.Infof("Schedule Assembly %+v on Node %+v is allowed, Node is running only %v out of %v Assemblys.",
	// 			assemblyfactoryName(assemblyfactory), node.Name, len(nodeInfo.Assemblys()), allowedAssemblyNumber)
	// 	}
	// }
	// glog.V(4).Infof("***********Schedule Assembly*****not fit assemblyfactory resource*****predicateFails********%v",predicateFails)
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

// The assemblyfactory can only schedule onto nodes that satisfy requirements in both NodeAffinity and nodeSelector.
func assemblyMatchesNodeLabels(assemblyfactory *v1.AssemblyFactory, node *v1.Node) bool {
	// Check if node.Labels match assemblyfactory.Spec.NodeSelector.
	if len(assemblyfactory.Spec.NodeSelector) > 0 {
		selector := labels.SelectorFromSet(assemblyfactory.Spec.NodeSelector)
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
	affinity := assemblyfactory.Spec.Affinity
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

// AssemblyMatchNodeSelector checks if a assemblyfactory node selector matches the node label.
func AssemblyMatchNodeSelector(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}
	if assemblyMatchesNodeLabels(assemblyfactory, node) {
		return true, nil, nil
	}
	return false, []algorithm.PredicateFailureReason{ErrNodeSelectorNotMatch}, nil
}

// AssemblyFitsHost checks if a assemblyfactory spec node name matches the current node.
func AssemblyFitsHost(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	// if len(assemblyfactory.NodeName) == 0 {
	// 	return true, nil, nil
	// }
	// node := nodeInfo.Node()
	// if node == nil {
	// 	return false, nil, fmt.Errorf("node not found")
	// }
	// if assemblyfactory.NodeName == node.Name {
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
func (n *NodeLabelChecker) CheckNodeLabelPresence(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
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
	nodeInfo              NodeInfo
	labels                []string
}

// serviceAffinityPrecomputation should be run once by the scheduler before looping through the Predicate.  It is a helper function that
// only should be referenced by NewServiceAffinityPredicate.
func (s *ServiceAffinity) serviceAffinityPrecomputation(pm *predicateMetadata) {
	if pm.assemblyFactory == nil {
		glog.Errorf("Cannot precompute service affinity, a assemblyfactory is required to calculate service affinity.")
		return
	}

	var errSvc, errList error
	// Store services which match the assemblyfactory.
	// ss := make([]*v1.Service, 0)
	//  pm.serviceAffinityMatchingAssemblyServices, errSvc = ss, nil // s.serviceLister.GetAssemblyServices(pm.assemblyfactory)
	selector := CreateSelectorFromLabels(pm.assemblyFactory.Labels)
	// consider only the assemblys that belong to the same namespace
	allMatches, errList := s.assemblyFactoryLister.List(selector)

	// In the future maybe we will return them as part of the function.
	if errSvc != nil || errList != nil {
		glog.Errorf("Some Error were found while precomputing svc affinity: \nservices:%v , \nassemblys:%v", errSvc, errList)
	}
	pm.serviceAffinityMatchingAssemblyList = FilterAssemblysByNamespace(allMatches, pm.assemblyFactory.Namespace)
}

func NewServiceAffinityPredicate(assemblyLister algorithm.AssemblyLister, asmFactoryLister algorithm.AssemblyFactoryLister, serviceLister algorithm.ServiceLister, nodeInfo NodeInfo, labels []string) (algorithm.FitPredicate, PredicateMetadataModifier) {
	affinity := &ServiceAffinity{
		assemblyLister:        assemblyLister,
		serviceLister:         serviceLister,
		assemblyFactoryLister: asmFactoryLister,
		nodeInfo:              nodeInfo,
		labels:                labels,
	}
	return affinity.checkServiceAffinity, affinity.serviceAffinityPrecomputation
}

// checkServiceAffinity is a predicate which matches nodes in such a way to force that
// ServiceAffinity.labels are homogenous for assemblys that are scheduled to a node.
// (i.e. it returns true IFF this assemblyfactory can be added to this node such that all other assemblys in
// the same service are running on nodes with
// the exact same ServiceAffinity.label values).
//
// For example:
// If the first assemblyfactory of a service was scheduled to a node with label "region=foo",
// all the other subsequent assemblys belong to the same service will be schedule on
// nodes with the same "region=foo" label.
//
// Details:
//
// If (the svc affinity labels are not a subset of assemblyfactory's label selectors )
// 	The assemblyfactory has all information necessary to check affinity, the assemblyfactory's label selector is sufficient to calculate
// 	the match.
// Otherwise:
// 	Create an "implicit selector" which guarantees assemblys will land on nodes with similar values
// 	for the affinity labels.
//
// 	To do this, we "reverse engineer" a selector by introspecting existing assemblys running under the same service+namespace.
//	These backfilled labels in the selector "L" are defined like so:
// 		- L is a label that the ServiceAffinity object needs as a matching constraints.
// 		- L is not defined in the assemblyfactory itself already.
// 		- and SOME assemblyfactory, from a service, in the same namespace, ALREADY scheduled onto a node, has a matching value.
//
// WARNING: This Predicate is NOT guaranteed to work if some of the predicateMetadata data isn't precomputed...
// For that reason it is not exported, i.e. it is highly coupled to the implementation of the FitPredicate construction.
func (s *ServiceAffinity) checkServiceAffinity(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var services []*v1.Service
	var assemblyfactorys []*v1.AssemblyFactory
	if pm, ok := meta.(*predicateMetadata); ok && (pm.serviceAffinityMatchingAssemblyList != nil || pm.serviceAffinityMatchingAssemblyServices != nil) {
		services = pm.serviceAffinityMatchingAssemblyServices
		assemblyfactorys = pm.serviceAffinityMatchingAssemblyList
	} else {
		// Make the predicate resilient in case metadata is missing.
		pm = &predicateMetadata{assemblyFactory: assemblyfactory}
		s.serviceAffinityPrecomputation(pm)
		assemblyfactorys, services = pm.serviceAffinityMatchingAssemblyList, pm.serviceAffinityMatchingAssemblyServices
	}
	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}
	// check if the assemblyfactory being scheduled has the affinity labels specified in its NodeSelector
	affinityLabels := FindLabelsInSet(s.labels, labels.Set(assemblyfactory.Spec.NodeSelector))
	// Step 1: If we don't have all constraints, introspect nodes to find the missing constraints.
	if len(s.labels) > len(affinityLabels) {
		if len(services) > 0 {
			if len(assemblyfactorys) > 0 {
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

// AssemblyFitsHostPorts checks if a node has free ports for the requested assemblyfactory ports.
func AssemblyFitsHostPorts(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var wantPorts map[int]bool
	if predicateMeta, ok := meta.(*predicateMetadata); ok {
		wantPorts = predicateMeta.assemblyPorts
	} else {
		// We couldn't parse metadata - fallback to computing it.
		wantPorts = schedutil.GetUsedPorts(assemblyfactory)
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
func GeneralPredicates(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var predicateFails []algorithm.PredicateFailureReason
	fit, reasons, err := noncriticalPredicates(assemblyfactory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	fit, reasons, err = EssentialPredicates(assemblyfactory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	return len(predicateFails) == 0, predicateFails, nil
}

// noncriticalPredicates are the predicates that only non-critical assemblys need
func noncriticalPredicates(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var predicateFails []algorithm.PredicateFailureReason
	fit, reasons, err := AssemblyFitsResources(assemblyfactory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	return len(predicateFails) == 0, predicateFails, nil
}

// EssentialPredicates are the predicates that all assemblys, including critical assemblys, need
func EssentialPredicates(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var predicateFails []algorithm.PredicateFailureReason
	fit, reasons, err := AssemblyFitsHost(assemblyfactory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	// TODO: AssemblyFitsHostPorts is essential for now, but nodelet should ideally
	//       preempt assemblys to free up host ports too
	fit, reasons, err = AssemblyFitsHostPorts(assemblyfactory, meta, nodeInfo)
	if err != nil {
		return false, predicateFails, err
	}
	if !fit {
		predicateFails = append(predicateFails, reasons...)
	}

	fit, reasons, err = AssemblyMatchNodeSelector(assemblyfactory, meta, nodeInfo)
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
	assemblyLister        algorithm.AssemblyLister
}

func NewAssemblyAffinityPredicate(info NodeInfo, assemblyLister algorithm.AssemblyLister, assemblyFactoryLister algorithm.AssemblyFactoryLister) algorithm.FitPredicate {
	checker := &AssemblyAffinityChecker{
		info:                  info,
		assemblyLister:        assemblyLister,
		assemblyFactoryLister: assemblyFactoryLister,
	}
	return checker.InterAssemblyAffinityMatches
}

// InterAssemblyAffinityMatches checks if a assemblyfactory can be scheduled on the specified node with assemblyfactory affinity/anti-affinity configuration.
// First return value indicates whether a assemblyfactory can be scheduled on the specified node while the second return value indicates the
// predicate failure reasons if the assemblyfactory cannot be scheduled on the specified node.
func (c *AssemblyAffinityChecker) InterAssemblyAffinityMatches(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}
	if !c.satisfiesExistingAssemblysAntiAffinity(assemblyfactory, meta, node) {
		return false, []algorithm.PredicateFailureReason{ErrAssemblyAffinityNotMatch}, nil
	}

	// Now check if <assemblyfactory> requirements will be satisfied on this node.
	affinity := assemblyfactory.Spec.Affinity
	if affinity == nil || (affinity.AssemblyAffinity == nil && affinity.AssemblyAntiAffinity == nil) {
		return true, nil, nil
	}
	if !c.satisfiesAssemblysAffinityAntiAffinity(assemblyfactory, node, affinity) {
		return false, []algorithm.PredicateFailureReason{ErrAssemblyAffinityNotMatch}, nil
	}

	if glog.V(10) {
		// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
		// not logged. There is visible performance gain from it.
		glog.Infof("Schedule Assembly %+v on Node %+v is allowed, assemblyfactory (anti)affinity constraints satisfied",
			assemblyfactoryName(assemblyfactory), node.Name)
	}
	return true, nil, nil
}

// anyAssemblyMatchesAssemblyAffinityTerm checks if any of given assemblys can match the specific assemblyAffinityTerm.
// First return value indicates whether a matching assemblyfactory exists on a node that matches the topology key,
// while the second return value indicates whether a matching assemblyfactory exists anywhere.
// TODO: Do we really need any assemblyfactory matching, or all assemblys matching? I think the latter.
func (c *AssemblyAffinityChecker) anyAssemblyMatchesAssemblyAffinityTerm(assemblyfactory *v1.AssemblyFactory, allAssemblyFactorys []*v1.AssemblyFactory, node *v1.Node, term *v1.AssemblyAffinityTerm) (bool, bool, error) {
	if len(term.TopologyKey) == 0 {
		return false, false, fmt.Errorf("empty topologyKey is not allowed except for PreferredDuringScheduling assemblyfactory anti-affinity")
	}
	matchingAssemblyExists := false
	namespaces := priorityutil.GetNamespacesFromAssemblyFactoryAffinityTerm(assemblyfactory, term)
	selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
	if err != nil {
		return false, false, err
	}
	for _, existingAssembly := range allAssemblyFactorys {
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

func getMatchingAntiAffinityTerms(assemblyfactory *v1.AssemblyFactory, nodeInfoMap map[string]*schedulercache.NodeInfo) ([]matchingAssemblyAntiAffinityTerm, error) {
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
		for _, existingAssembly := range nodeInfo.AssemblyFactorysWithAffinity() {
			affinity := existingAssembly.Spec.Affinity
			if affinity == nil {
				continue
			}
			for _, term := range getAssemblyAntiAffinityTerms(affinity.AssemblyAntiAffinity) {
				namespaces := priorityutil.GetNamespacesFromAssemblyFactoryAffinityTerm(existingAssembly, &term)
				selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
				if err != nil {
					catchError(err)
					return
				}
				if priorityutil.FactoryMatchesTermsNamespaceAndSelector(assemblyfactory, namespaces, selector) {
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

func (c *AssemblyAffinityChecker) getMatchingAntiAffinityTerms(assemblyfactory *v1.AssemblyFactory, allAssemblyFactorys []*v1.AssemblyFactory) ([]matchingAssemblyAntiAffinityTerm, error) {
	var result []matchingAssemblyAntiAffinityTerm
	for _, existingAssembly := range allAssemblyFactorys {
		affinity := existingAssembly.Spec.Affinity
		if affinity != nil && affinity.AssemblyAntiAffinity != nil {
			existingAssemblyNode, err := c.info.GetNodeInfo("") // existingAssembly.NodeName
			if err != nil {
				return nil, err
			}
			for _, term := range getAssemblyAntiAffinityTerms(affinity.AssemblyAntiAffinity) {
				namespaces := priorityutil.GetNamespacesFromAssemblyFactoryAffinityTerm(existingAssembly, &term)
				selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
				if err != nil {
					return nil, err
				}
				if priorityutil.FactoryMatchesTermsNamespaceAndSelector(assemblyfactory, namespaces, selector) {
					result = append(result, matchingAssemblyAntiAffinityTerm{term: &term, node: existingAssemblyNode})
				}
			}
		}
	}
	return result, nil
}

// Checks if scheduling the assemblyfactory onto this node would break any anti-affinity
// rules indicated by the existing assemblys.
func (c *AssemblyAffinityChecker) satisfiesExistingAssemblysAntiAffinity(assemblyfactory *v1.AssemblyFactory, meta interface{}, node *v1.Node) bool {
	var matchingTerms []matchingAssemblyAntiAffinityTerm
	if predicateMeta, ok := meta.(*predicateMetadata); ok {
		matchingTerms = predicateMeta.matchingAntiAffinityTerms
	} else {
		allAssemblyfactorys, err := c.assemblyFactoryLister.List(labels.Everything())
		if err != nil {
			glog.Errorf("Failed to get all assemblys, %+v", err)
			return false
		}
		if matchingTerms, err = c.getMatchingAntiAffinityTerms(assemblyfactory, allAssemblyfactorys); err != nil {
			glog.Errorf("Failed to get all terms that assemblyfactory %+v matches, err: %+v", assemblyfactoryName(assemblyfactory), err)
			return false
		}
	}
	for _, term := range matchingTerms {
		if len(term.term.TopologyKey) == 0 {
			glog.Error("Empty topologyKey is not allowed except for PreferredDuringScheduling assemblyfactory anti-affinity")
			return false
		}
		if priorityutil.NodesHaveSameTopologyKey(node, term.node, term.term.TopologyKey) {
			glog.V(10).Infof("Cannot schedule assemblyfactory %+v onto node %v,because of AssemblyAntiAffinityTerm %v",
				assemblyfactoryName(assemblyfactory), node.Name, term.term)
			return false
		}
	}
	if glog.V(10) {
		// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
		// not logged. There is visible performance gain from it.
		glog.Infof("Schedule Assembly %+v on Node %+v is allowed, existing assemblys anti-affinity rules satisfied.",
			assemblyfactoryName(assemblyfactory), node.Name)
	}
	return true
}

// Checks if scheduling the assemblyfactory onto this node would break any rules of this assemblyfactory.
func (c *AssemblyAffinityChecker) satisfiesAssemblysAffinityAntiAffinity(assemblyfactory *v1.AssemblyFactory, node *v1.Node, affinity *v1.Affinity) bool {
	allAssemblyfactorys, err := c.assemblyFactoryLister.List(labels.Everything())
	if err != nil {
		return false
	}

	// Check all affinity terms.
	for _, term := range getAssemblyAffinityTerms(affinity.AssemblyAffinity) {
		termMatches, matchingAssemblyExists, err := c.anyAssemblyMatchesAssemblyAffinityTerm(assemblyfactory, allAssemblyfactorys, node, &term)
		if err != nil {
			glog.Errorf("Cannot schedule assemblyfactory %+v onto node %v,because of AssemblyAffinityTerm %v, err: %v",
				assemblyfactoryName(assemblyfactory), node.Name, term, err)
			return false
		}
		if !termMatches {
			// If the requirement matches a assemblyfactory's own labels are namespace, and there are
			// no other such assemblys, then disregard the requirement. This is necessary to
			// not block forever because the first assemblyfactory of the collection can't be scheduled.
			if matchingAssemblyExists {
				glog.V(10).Infof("Cannot schedule assemblyfactory %+v onto node %v,because of AssemblyAffinityTerm %v, err: %v",
					assemblyfactoryName(assemblyfactory), node.Name, term, err)
				return false
			}
			namespaces := priorityutil.GetNamespacesFromAssemblyFactoryAffinityTerm(assemblyfactory, &term)
			selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
			if err != nil {
				glog.Errorf("Cannot parse selector on term %v for assemblyfactory %v. Details %v",
					term, assemblyfactoryName(assemblyfactory), err)
				return false
			}
			match := priorityutil.FactoryMatchesTermsNamespaceAndSelector(assemblyfactory, namespaces, selector)
			if !match {
				glog.V(10).Infof("Cannot schedule assemblyfactory %+v onto node %v,because of AssemblyAffinityTerm %v, err: %v",
					assemblyfactoryName(assemblyfactory), node.Name, term, err)
				return false
			}
		}
	}

	// Check all anti-affinity terms.
	for _, term := range getAssemblyAntiAffinityTerms(affinity.AssemblyAntiAffinity) {
		termMatches, _, err := c.anyAssemblyMatchesAssemblyAffinityTerm(assemblyfactory, allAssemblyfactorys, node, &term)
		if err != nil || termMatches {
			glog.V(10).Infof("Cannot schedule assemblyfactory %+v onto node %v,because of AssemblyAntiAffinityTerm %v, err: %v",
				assemblyfactoryName(assemblyfactory), node.Name, term, err)
			return false
		}
	}

	if glog.V(10) {
		// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
		// not logged. There is visible performance gain from it.
		glog.Infof("Schedule Assembly %+v on Node %+v is allowed, assemblyfactory afinnity/anti-affinity constraints satisfied.",
			assemblyfactoryName(assemblyfactory), node.Name)
	}
	return true
}

// AssemblyToleratesNodeTaints checks if a assemblyfactory tolertaions can tolerate the node taints
func AssemblyToleratesNodeTaints(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	return assemblyToleratesNodeTaints(assemblyfactory, nodeInfo, func(t *v1.Taint) bool {
		// AssemblyToleratesNodeTaints is only interested in NoSchedule and NoExecute taints.
		return t.Effect == v1.TaintEffectNoSchedule || t.Effect == v1.TaintEffectNoExecute
	})
}

// AssemblyToleratesNodeNoExecuteTaints checks if a assemblyfactory tolertaions can tolerate the node's NoExecute taints
func AssemblyToleratesNodeNoExecuteTaints(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	return assemblyToleratesNodeTaints(assemblyfactory, nodeInfo, func(t *v1.Taint) bool {
		return t.Effect == v1.TaintEffectNoExecute
	})
}

func assemblyToleratesNodeTaints(assemblyfactory *v1.AssemblyFactory, nodeInfo *schedulercache.NodeInfo, filter func(t *v1.Taint) bool) (bool, []algorithm.PredicateFailureReason, error) {
	taints, err := nodeInfo.Taints()
	if err != nil {
		return false, nil, err
	}

	if v1helper.TolerationsTolerateTaintsWithFilter(assemblyfactory.Spec.Tolerations, taints, filter) {
		return true, nil, nil
	}
	return false, []algorithm.PredicateFailureReason{ErrTaintsTolerationsNotMatch}, nil
}

// isAssemblyBestEffort checks if assemblyfactory is scheduled with best-effort QoS
func isAssemblyBestEffort(assemblyfactory *v1.AssemblyFactory) bool {
	return v1qos.GetAssemblyFactoryQOS(assemblyfactory) == v1.AssemblyQOSBestEffort
}

// CheckNodeMemoryPressurePredicate checks if a assemblyfactory can be scheduled on a node
// reporting memory pressure condition.
func CheckNodeMemoryPressurePredicate(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	var assemblyBestEffort bool
	if predicateMeta, ok := meta.(*predicateMetadata); ok {
		assemblyBestEffort = predicateMeta.assemblyBestEffort
	} else {
		// We couldn't parse metadata - fallback to computing it.
		assemblyBestEffort = isAssemblyBestEffort(assemblyfactory)
	}
	// assemblyfactory is not BestEffort assemblyfactory
	if !assemblyBestEffort {
		return true, nil, nil
	}

	// check if node is under memory preasure
	if nodeInfo.MemoryPressureCondition() == v1.ConditionTrue {
		return false, []algorithm.PredicateFailureReason{ErrNodeUnderMemoryPressure}, nil
	}
	return true, nil, nil
}

// CheckNodeDiskPressurePredicate checks if a assemblyfactory can be scheduled on a node
// reporting disk pressure condition.
func CheckNodeDiskPressurePredicate(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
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

// VolumeNodeChecker evaluates if a assemblyfactory can fit due to the volumes it requests, given
// that some volumes have node topology constraints, particularly when using Local PVs.
// The requirement is that any assemblyfactory that uses a PVC that is bound to a PV with topology constraints
// must be scheduled to a node that satisfies the PV's topology labels.
func NewVolumeNodePredicate(pvInfo PersistentVolumeInfo, pvcInfo PersistentVolumeClaimInfo, client clientset.Interface) algorithm.FitPredicate {
	c := &VolumeNodeChecker{
		pvInfo:  pvInfo,
		pvcInfo: pvcInfo,
		client:  client,
	}
	return c.predicate
}

func (c *VolumeNodeChecker) predicate(assemblyfactory *v1.AssemblyFactory, meta interface{}, nodeInfo *schedulercache.NodeInfo) (bool, []algorithm.PredicateFailureReason, error) {
	if !utilfeature.DefaultFeatureGate.Enabled(features.PersistentLocalVolumes) {
		return true, nil, nil
	}

	// If a assemblyfactory doesn't have any volume attached to it, the predicate will always be true.
	// Thus we make a fast path for it, to avoid unnecessary computations in this case.
	// if len(assemblyfactory.Spec.Volumes) == 0 {
	// 	return true, nil, nil
	// }

	node := nodeInfo.Node()
	if node == nil {
		return false, nil, fmt.Errorf("node not found")
	}

	// glog.V(2).Infof("Checking for prebound volumes with node affinity")
	// namespace := assemblyfactory.Namespace
	// manifest := &(assemblyfactory.Spec)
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
	// 	// 	glog.V(2).Infof("Won't schedule assemblyfactory %q onto node %q due to volume %q node mismatch: %v", assemblyfactory.Name, node.Name, pvName, err.Error())
	// 	// 	return false, []algorithm.PredicateFailureReason{ErrVolumeNodeConflict}, nil
	// 	// }
	// 	glog.V(4).Infof("VolumeNode predicate allows node %q for assemblyfactory %q due to volume %q", node.Name, assemblyfactory.Name, pvName)
	// }
	return true, nil, nil
}

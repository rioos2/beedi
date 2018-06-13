/*Copyright (c) 2018 Rio Advancement Inc.*/

/*
Package populator implements interfaces that monitor and keep the states of the
caches in sync with the "ground truth".
*/
package populator

import (
	"fmt"
	"sync"
	"time"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	rioassembly "gitlab.com/rioos/beedi/pkg/nodelet/assembly"
	"gitlab.com/rioos/beedi/pkg/nodelet/config"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/status"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/nodelet/volumemanager/cache"
	"gitlab.com/rioos/beedi/pkg/volume"
	volumetypes "gitlab.com/rioos/beedi/pkg/volume/util/types"
	"gitlab.com/rioos/beedi/pkg/volume/util/volumehelper"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)

// DesiredStateOfWorldPopulator periodically loops through the list of active
// assemblys and ensures that each one exists in the desired state of the world cache
// if it has volumes. It also verifies that the assemblys in the desired state of the
// world cache still exist, if not, it removes them.
type DesiredStateOfWorldPopulator interface {
	Run(sourcesReady config.SourcesReady, stopCh <-chan struct{})

	// ReprocessAssembly removes the specified assembly from the list of processedAssemblys
	// (if it exists) forcing it to be reprocessed. This is required to enable
	// remounting volumes on assembly updates (volumes like Downward API volumes
	// depend on this behavior to ensure volume content is updated).
	ReprocessAssembly(AssemblyName volumetypes.UniqueAssemblyName)

	// HasAddedAssemblys returns whether the populator has looped through the list
	// of active assemblys and added them to the desired state of the world cache,
	// at a time after sources are all ready, at least once. It does not
	// return true before sources are all ready because before then, there is
	// a chance many or all assemblys are missing from the list of active assemblys and
	// so few to none will have been added.
	HasAddedAssemblys() bool
}

// NewDesiredStateOfWorldPopulator returns a new instance of
// DesiredStateOfWorldPopulator.
//
// rioClient - used to fetch PV and PVC objects from the API server
// loopSleepDuration - the amount of time the populator loop sleeps between
//     successive executions
// assemblyManager - the nodelet assemblyManager that is the source of truth for the assemblys
//     that exist on this host
// desiredStateOfWorld - the cache to populate
func NewDesiredStateOfWorldPopulator(
	rioClient clientset.Interface,
	loopSleepDuration time.Duration,
	getAssemblyStatusRetryDuration time.Duration,
	assemblyManager rioassembly.Manager,
	assemblyStatus status.Manager,
	desiredStateOfWorld cache.DesiredStateOfWorld,
	rioContainerRuntime riocontainer.Containers,
	keepTerminatedAssemblyVolumes bool) DesiredStateOfWorldPopulator {
	return &desiredStateOfWorldPopulator{
		rioClient:                      rioClient,
		loopSleepDuration:              loopSleepDuration,
		getAssemblyStatusRetryDuration: getAssemblyStatusRetryDuration,
		assemblyManager:                assemblyManager,
		assemblyStatus:                 assemblyStatus,
		desiredStateOfWorld:            desiredStateOfWorld,
		assemblys: processedAssemblys{
			processedAssemblys: make(map[volumetypes.UniqueAssemblyName]bool)},
		rioContainerRuntime:           rioContainerRuntime,
		keepTerminatedAssemblyVolumes: keepTerminatedAssemblyVolumes,
		hasAddedAssemblys:             false,
		hasAddedAssemblysLock:         sync.RWMutex{},
	}
}

type desiredStateOfWorldPopulator struct {
	rioClient                      clientset.Interface
	loopSleepDuration              time.Duration
	getAssemblyStatusRetryDuration time.Duration
	assemblyManager                rioassembly.Manager
	assemblyStatus                 status.Manager
	desiredStateOfWorld            cache.DesiredStateOfWorld
	assemblys                      processedAssemblys
	rioContainerRuntime            riocontainer.Containers
	timeOfLastGetAssemblyStatus    time.Time
	keepTerminatedAssemblyVolumes  bool
	hasAddedAssemblys              bool
	hasAddedAssemblysLock          sync.RWMutex
}

type processedAssemblys struct {
	processedAssemblys map[volumetypes.UniqueAssemblyName]bool
	sync.RWMutex
}

func (dswp *desiredStateOfWorldPopulator) Run(sourcesReady config.SourcesReady, stopCh <-chan struct{}) {
	// Wait for the completion of a loop that started after sources are all ready, then set hasAddedAssemblys accordingly
	wait.PollUntil(dswp.loopSleepDuration, func() (bool, error) {
		done := sourcesReady.AllReady()
		dswp.populatorLoopFunc()()
		return done, nil
	}, stopCh)
	dswp.hasAddedAssemblysLock.Lock()
	dswp.hasAddedAssemblys = true
	dswp.hasAddedAssemblysLock.Unlock()
	wait.Until(dswp.populatorLoopFunc(), dswp.loopSleepDuration, stopCh)
}

func (dswp *desiredStateOfWorldPopulator) ReprocessAssembly(
	AssemblyName volumetypes.UniqueAssemblyName) {
	dswp.deleteProcessedAssembly(AssemblyName)
}

func (dswp *desiredStateOfWorldPopulator) HasAddedAssemblys() bool {
	dswp.hasAddedAssemblysLock.RLock()
	defer dswp.hasAddedAssemblysLock.RUnlock()
	return dswp.hasAddedAssemblys
}

func (dswp *desiredStateOfWorldPopulator) populatorLoopFunc() func() {
	return func() {
		dswp.findAndAddNewAssemblys()

		// findAndRemoveDeletedAssemblys() calls out to the container runtime to
		// determine if the containers for a given assembly are terminated. This is
		// an expensive operation, therefore we limit the rate that
		// findAndRemoveDeletedAssemblys() is called independently of the main
		// populator loop.
		if time.Since(dswp.timeOfLastGetAssemblyStatus) < dswp.getAssemblyStatusRetryDuration {
			glog.V(5).Infof(
				"Skipping findAndRemoveDeletedAssemblys(). Not permitted until %v (getAssemblyStatusRetryDuration %v).",
				dswp.timeOfLastGetAssemblyStatus.Add(dswp.getAssemblyStatusRetryDuration),
				dswp.getAssemblyStatusRetryDuration)

			return
		}

		dswp.findAndRemoveDeletedAssemblys()
	}
}

func (dswp *desiredStateOfWorldPopulator) isAssemblyTerminated(assembly *v1.Assembly) bool {
	// AssemblyStatus, found := dswp.assemblyStatus.GetAssemblyStatus(rioassembly.Id)
	// if !found {
	// 	AssemblyStatus = rioassembly.Status
	// }
	// return volumehelper.IsAssemblyTerminated(assembly, AssemblyStatus)
	return false
}

// Iterate through all assemblys and add to desired state of world if they don't
// exist but should
func (dswp *desiredStateOfWorldPopulator) findAndAddNewAssemblys() {
	// for _, assembly := range dswp.assemblyManager.GetAssemblys() {
	// 	if dswp.isAssemblyTerminated(assembly) {
	// 		// Do not (re)add volumes for terminated assemblys
	// 		continue
	// 	}
	// 	dswp.processAssemblyVolumes(assembly)
	// }
}

// Iterate through all assemblys in desired state of world, and remove if they no
// longer exist
func (dswp *desiredStateOfWorldPopulator) findAndRemoveDeletedAssemblys() {
	var runningAssemblys []*riocontainer.Assembly

	runningAssemblysFetched := false
	for _, volumeToMount := range dswp.desiredStateOfWorld.GetVolumesToMount() {
		// assembly, AssemblyExists := dswp.assemblyManager.GetAssemblyByUID(volumeToMount.Assembly.UID)
		assembly := &v1.Assembly{}
		AssemblyExists := false
		if AssemblyExists {
			// Skip running assemblys
			if !dswp.isAssemblyTerminated(assembly) {
				continue
			}
			if dswp.keepTerminatedAssemblyVolumes {
				continue
			}
		}

		// Once a assembly has been deleted from nodelet assembly manager, do not delete
		// it immediately from volume manager. Instead, check the nodelet
		// containerRuntime to verify that all containers in the assembly have been
		// terminated.
		if !runningAssemblysFetched {
			var getAssemblysErr error
			runningAssemblys, getAssemblysErr = dswp.rioContainerRuntime.GetAssemblys(false)
			if getAssemblysErr != nil {
				glog.Errorf(
					"rioContainerRuntime.findAndRemoveDeletedAssemblys returned error %v.",
					getAssemblysErr)
				continue
			}

			runningAssemblysFetched = true
			dswp.timeOfLastGetAssemblyStatus = time.Now()
		}

		runningContainers := false
		for _, runningAssembly := range runningAssemblys {
			if runningAssembly.ID == volumeToMount.Assembly.UID {
				if len(runningAssembly.Containers) > 0 {
					runningContainers = true
				}

				break
			}
		}

		if runningContainers {
			glog.V(5).Infof(
				"Assembly %q has been removed from assembly manager. However, it still has one or more containers in the non-exited state. Therefore, it will not be removed from volume manager.",
				format.Assembly(volumeToMount.Assembly))
			continue
		}

		glog.V(5).Infof(volumeToMount.GenerateMsgDetailed("Removing volume from desired state", ""))

		dswp.desiredStateOfWorld.DeleteAssemblyFromVolume(
			volumeToMount.AssemblyName, volumeToMount.VolumeName)
		dswp.deleteProcessedAssembly(volumeToMount.AssemblyName)
	}
}

// processAssemblyVolumes processes the volumes in the given assembly and adds them to the
// desired state of the world.
func (dswp *desiredStateOfWorldPopulator) processAssemblyVolumes(assembly *v1.Assembly) {
	if assembly == nil {
		return
	}

	uniqueAssemblyName := volumehelper.GetUniqueAssemblyName(assembly)
	if dswp.AssemblyPreviouslyProcessed(uniqueAssemblyName) {
		return
	}

	// // Process volume spec for each volume defined in assembly
	// for _, AssemblyVolume := range rioassembly.Spec.Volumes {
	// 	volumeSpec, volumeGidValue, err :=
	// 		dswp.createVolumeSpec(AssemblyVolume, rioassembly.Namespace)
	// 	if err != nil {
	// 		glog.Errorf(
	// 			"Error processing volume %q for assembly %q: %v",
	// 			AssemblyVolume.Name,
	// 			format.Assembly(assembly),
	// 			err)
	// 		continue
	// 	}
	//
	// 	// Add volume to desired state of world
	// 	_, err = dswp.desiredStateOfWorld.AddAssemblyToVolume(
	// 		uniqueAssemblyName, assembly, volumeSpec, AssemblyVolume.Name, volumeGidValue)
	// 	if err != nil {
	// 		glog.Errorf(
	// 			"Failed to add volume %q (specName: %q) for assembly %q to desiredStateOfWorld. err=%v",
	// 			AssemblyVolume.Name,
	// 			volumeSpec.Name(),
	// 			uniqueAssemblyName,
	// 			err)
	// 	}
	//
	// 	glog.V(10).Infof(
	// 		"Added volume %q (volSpec=%q) for assembly %q to desired state.",
	// 		AssemblyVolume.Name,
	// 		volumeSpec.Name(),
	// 		uniqueAssemblyName)
	// }

	dswp.markAssemblyProcessed(uniqueAssemblyName)
}

// AssemblyPreviouslyProcessed returns true if the volumes for this assembly have already
// been processed by the populator
func (dswp *desiredStateOfWorldPopulator) AssemblyPreviouslyProcessed(
	AssemblyName volumetypes.UniqueAssemblyName) bool {
	dswp.assemblys.RLock()
	defer dswp.assemblys.RUnlock()

	_, exists := dswp.assemblys.processedAssemblys[AssemblyName]
	return exists
}

// markAssemblyProcessed records that the volumes for the specified assembly have been
// processed by the populator
func (dswp *desiredStateOfWorldPopulator) markAssemblyProcessed(
	AssemblyName volumetypes.UniqueAssemblyName) {
	dswp.assemblys.Lock()
	defer dswp.assemblys.Unlock()

	dswp.assemblys.processedAssemblys[AssemblyName] = true
}

// markAssemblyProcessed removes the specified assembly from processedAssemblys
func (dswp *desiredStateOfWorldPopulator) deleteProcessedAssembly(
	AssemblyName volumetypes.UniqueAssemblyName) {
	dswp.assemblys.Lock()
	defer dswp.assemblys.Unlock()

	delete(dswp.assemblys.processedAssemblys, AssemblyName)
}

// createVolumeSpec creates and returns a mutatable volume.Spec object for the
// specified volume. It dereference any PVC to get PV objects, if needed.
func (dswp *desiredStateOfWorldPopulator) createVolumeSpec(
	AssemblyVolume v1.Volume, AssemblyNamespace string) (*volume.Spec, string, error) {
	if pvcSource :=
		AssemblyVolume.VolumeSource.PersistentVolumeClaim; pvcSource != nil {
		glog.V(10).Infof(
			"Found PVC, ClaimName: %q/%q",
			AssemblyNamespace,
			pvcSource.ClaimName)

		// If AssemblyVolume is a PVC, fetch the real PV behind the claim
		pvName, pvcUID, err := dswp.getPVCExtractPV(
			AssemblyNamespace, pvcSource.ClaimName)
		if err != nil {
			return nil, "", fmt.Errorf(
				"error processing PVC %q/%q: %v",
				AssemblyNamespace,
				pvcSource.ClaimName,
				err)
		}

		glog.V(10).Infof(
			"Found bound PV for PVC (ClaimName %q/%q pvcUID %v): pvName=%q",
			AssemblyNamespace,
			pvcSource.ClaimName,
			pvcUID,
			pvName)

		// Fetch actual PV object
		volumeSpec, volumeGidValue, err :=
			dswp.getPVSpec(pvName, pvcSource.ReadOnly, pvcUID)
		if err != nil {
			return nil, "", fmt.Errorf(
				"error processing PVC %q/%q: %v",
				AssemblyNamespace,
				pvcSource.ClaimName,
				err)
		}

		glog.V(10).Infof(
			"Extracted volumeSpec (%v) from bound PV (pvName %q) and PVC (ClaimName %q/%q pvcUID %v)",
			volumeSpec.Name,
			pvName,
			AssemblyNamespace,
			pvcSource.ClaimName,
			pvcUID)

		return volumeSpec, volumeGidValue, nil
	}

	// Do not return the original volume object, since the source could mutate it
	clonedAssemblyVolumeObj, err := api.Scheme.DeepCopy(&AssemblyVolume)
	if err != nil || clonedAssemblyVolumeObj == nil {
		return nil, "", fmt.Errorf(
			"failed to deep copy %q volume object. err=%v", AssemblyVolume.Name, err)
	}

	clonedAssemblyVolume, ok := clonedAssemblyVolumeObj.(*v1.Volume)
	if !ok {
		return nil, "", fmt.Errorf(
			"failed to cast clonedAssemblyVolume %#v to v1.Volume",
			clonedAssemblyVolumeObj)
	}

	return volume.NewSpecFromVolume(clonedAssemblyVolume), "", nil
}

// getPVCExtractPV fetches the PVC object with the given namespace and name from
// the API server extracts the name of the PV it is pointing to and returns it.
// An error is returned if the PVC object's phase is not "Bound".
func (dswp *desiredStateOfWorldPopulator) getPVCExtractPV(
	namespace string, claimName string) (string, string, error) {
	pvc, err :=
		dswp.rioClient.Core().PersistentVolumeClaims(namespace).Get(claimName, metav1.GetOptions{})
	if err != nil || pvc == nil {
		return "", "", fmt.Errorf(
			"failed to fetch PVC %s/%s from API server. err=%v",
			namespace,
			claimName,
			err)
	}

	if pvc.Status.Phase != v1.ClaimBound || pvc.Spec.VolumeName == "" {
		return "", "", fmt.Errorf(
			"PVC %s/%s has non-bound phase (%q) or empty pvc.Spec.VolumeName (%q)",
			namespace,
			claimName,
			pvc.Status.Phase,
			pvc.Spec.VolumeName)
	}

	return pvc.Spec.VolumeName, pvc.UID, nil
}

// getPVSpec fetches the PV object with the given name from the API server
// and returns a volume.Spec representing it.
// An error is returned if the call to fetch the PV object fails.
func (dswp *desiredStateOfWorldPopulator) getPVSpec(
	name string,
	pvcReadOnly bool,
	expectedClaimUID string) (*volume.Spec, string, error) {
	pv, err := dswp.rioClient.Core().PersistentVolumes().Get(name, metav1.GetOptions{})
	if err != nil || pv == nil {
		return nil, "", fmt.Errorf(
			"failed to fetch PV %q from API server. err=%v", name, err)
	}

	if pv.Spec.ClaimRef == nil {
		return nil, "", fmt.Errorf(
			"found PV object %q but it has a nil pv.Spec.ClaimRef indicating it is not yet bound to the claim",
			name)
	}

	if pv.Spec.ClaimRef.UID != expectedClaimUID {
		return nil, "", fmt.Errorf(
			"found PV object %q but its pv.Spec.ClaimRef.UID (%q) does not point to claim.UID (%q)",
			name,
			pv.Spec.ClaimRef.UID,
			expectedClaimUID)
	}

	volumeGidValue := getPVVolumeGidAnnotationValue(pv)
	return volume.NewSpecFromPersistentVolume(pv, pvcReadOnly), volumeGidValue, nil
}

func getPVVolumeGidAnnotationValue(pv *v1.PersistentVolume) string {
	if volumeGid, ok := pv.Annotations[volumehelper.VolumeGidAnnotationKey]; ok {
		return volumeGid
	}

	return ""
}

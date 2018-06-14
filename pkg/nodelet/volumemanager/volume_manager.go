/*
Copyright (c) 2018 Rio Advancement Inc.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package volumemanager

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	rioassembly "gitlab.com/rioos/beedi/pkg/nodelet/assembly"
	"gitlab.com/rioos/beedi/pkg/nodelet/config"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"

	"gitlab.com/rioos/beedi/pkg/nodelet/status"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/nodelet/volumemanager/cache"
	"gitlab.com/rioos/beedi/pkg/nodelet/volumemanager/populator"
	"gitlab.com/rioos/beedi/pkg/nodelet/volumemanager/reconciler"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/volume/util/operationexecutor"
	"gitlab.com/rioos/beedi/pkg/volume/util/types"
	"gitlab.com/rioos/beedi/pkg/volume/util/volumehelper"
	corev1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

const (
	// reconcilerLoopSleepPeriod is the amount of time the reconciler loop waits
	// between successive executions
	reconcilerLoopSleepPeriod time.Duration = 100 * time.Millisecond

	// reconcilerSyncStatesSleepPeriod is the amount of time the reconciler reconstruct process
	// waits between successive executions
	reconcilerSyncStatesSleepPeriod time.Duration = 3 * time.Minute

	// desiredStateOfWorldPopulatorLoopSleepPeriod is the amount of time the
	// DesiredStateOfWorldPopulator loop waits between successive executions
	desiredStateOfWorldPopulatorLoopSleepPeriod time.Duration = 100 * time.Millisecond

	// desiredStateOfWorldPopulatorGetAssemblyStatusRetryDuration is the amount of
	// time the DesiredStateOfWorldPopulator loop waits between successive assembly
	// cleanup calls (to prevent calling containerruntime.GetAssemblyStatus too
	// frequently).
	desiredStateOfWorldPopulatorGetAssemblyStatusRetryDuration time.Duration = 2 * time.Second

	// AssemblyAttachAndMountTimeout is the maximum amount of time the
	// WaitForAttachAndMount call will wait for all volumes in the specified assembly
	// to be attached and mounted. Even though cloud operations can take several
	// minutes to complete, we set the timeout to 2 minutes because nodelet
	// will retry in the next sync iteration. This frees the associated
	// goroutine of the assembly to process newer updates if needed (e.g., a delete
	// request to the assembly).
	// Value is slightly offset from 2 minutes to make timeouts due to this
	// constant recognizable.
	assemblyAttachAndMountTimeout time.Duration = 2*time.Minute + 3*time.Second

	// assemblyAttachAndMountRetryInterval is the amount of time the GetVolumesForassembly
	// call waits before retrying
	assemblyAttachAndMountRetryInterval time.Duration = 300 * time.Millisecond

	// waitForAttachTimeout is the maximum amount of time a
	// operationexecutor.Mount call will wait for a volume to be attached.
	// Set to 10 minutes because we've seen attach operations take several
	// minutes to complete for some volume plugins in some cases. While this
	// operation is waiting it only blocks other operations on the same device,
	// other devices are not affected.
	waitForAttachTimeout time.Duration = 10 * time.Minute
)

// VolumeManager runs a set of asynchronous loops that figure out which volumes
// need to be attached/mounted/unmounted/detached based on the assemblys scheduled on
// this node and makes it so.
type VolumeManager interface {
	// Starts the volume manager and all the asynchronous loops that it controls
	Run(sourcesReady config.SourcesReady, stopCh <-chan struct{})

	// WaitForAttachAndMount processes the volumes referenced in the specified
	// assembly and blocks until they are all attached and mounted (reflected in
	// actual state of the world).
	// An error is returned if all volumes are not attached and mounted within
	// the duration defined in assemblyAttachAndMountTimeout.
	WaitForAttachAndMount(assembly *v1.Assembly) error

	// GetMountedVolumesForassembly returns a VolumeMap containing the volumes
	// referenced by the specified assembly that are successfully attached and
	// mounted. The key in the map is the OuterVolumeSpecName (i.e.
	// assembly.Spec.Volumes[x].Name). It returns an empty VolumeMap if assembly has no
	// volumes.
	GetMountedVolumesForAssembly(assemblyName types.UniqueAssemblyName) riocontainer.VolumeMap

	// GetExtraSupplementalGroupsForAssembly returns a list of the extra
	// supplemental groups for the Assembly. These extra supplemental groups come
	// from annotations on persistent volumes that the assembly depends on.
	GetExtraSupplementalGroupsForAssembly(assembly *v1.Assembly) []int64

	// GetVolumesInUse returns a list of all volumes that implement the volume.Attacher
	// interface and are currently in use according to the actual and desired
	// state of the world caches. A volume is considered "in use" as soon as it
	// is added to the desired state of world, indicating it *should* be
	// attached to this node and remains "in use" until it is removed from both
	// the desired state of the world and the actual state of the world, or it
	// has been unmounted (as indicated in actual state of world).
	GetVolumesInUse() []v1.UniqueVolumeName

	// ReconcilerStatesHasBeenSynced returns true only after the actual states in reconciler
	// has been synced at least once after nodelet starts so that it is safe to update mounted
	// volume list retrieved from actual state.
	ReconcilerStatesHasBeenSynced() bool

	// VolumeIsAttached returns true if the given volume is attached to this
	// node.
	VolumeIsAttached(volumeName v1.UniqueVolumeName) bool

	// Marks the specified volume as having successfully been reported as "in
	// use" in the nodes's volume status.
	MarkVolumesAsReportedInUse(volumesReportedAsInUse []v1.UniqueVolumeName)
}

// NewVolumeManager returns a new concrete instance implementing the
// VolumeManager interface.
//
// rioClient - rioClient is the rio API client used by DesiredStateOfWorldPopulator
//   to communicate with the API server to fetch PV and PVC objects
// volumePluginMgr - the volume plugin manager used to access volume plugins.
//   Must be pre-initialized.
func NewVolumeManager(
	controllerAttachDetachEnabled bool,
	nodeName corev1.NodeName,
	assemblyManager rioassembly.Manager,
	statusManager status.Manager,
	rioClient clientset.Interface,
	volumePluginMgr *volume.VolumePluginMgr,
	mounter mount.Interface,
	recorder record.EventRecorder,
	keepTerminatedAssemblyVolumes bool,
	checkNodeCapabilitiesBeforeMount bool,
	rioContainerRuntime riocontainer.Containers,
	nodeletAssemblysDir string) VolumeManager {

	vm := &volumeManager{
		rioClient:           rioClient,
		volumePluginMgr:     volumePluginMgr,
		desiredStateOfWorld: cache.NewDesiredStateOfWorld(volumePluginMgr),
		actualStateOfWorld:  cache.NewActualStateOfWorld(nodeName, volumePluginMgr),
		operationExecutor: operationexecutor.NewOperationExecutor(operationexecutor.NewOperationGenerator(
			rioClient,
			volumePluginMgr,
			recorder,
			checkNodeCapabilitiesBeforeMount),
		),
	}

	vm.desiredStateOfWorldPopulator = populator.NewDesiredStateOfWorldPopulator(
		rioClient,
		desiredStateOfWorldPopulatorLoopSleepPeriod,
		desiredStateOfWorldPopulatorGetAssemblyStatusRetryDuration,
		assemblyManager,
		statusManager,
		vm.desiredStateOfWorld,
		rioContainerRuntime,
		keepTerminatedAssemblyVolumes)
	vm.reconciler = reconciler.NewReconciler(
		rioClient,
		controllerAttachDetachEnabled,
		reconcilerLoopSleepPeriod,
		reconcilerSyncStatesSleepPeriod,
		waitForAttachTimeout,
		nodeName,
		vm.desiredStateOfWorld,
		vm.actualStateOfWorld,
		vm.desiredStateOfWorldPopulator.HasAddedAssemblys,
		vm.operationExecutor,
		mounter,
		volumePluginMgr,
		nodeletAssemblysDir)

	return vm
}

// volumeManager implements the VolumeManager interface
type volumeManager struct {
	// rioClient is the rio API client used by DesiredStateOfWorldPopulator to
	// communicate with the API server to fetch PV and PVC objects
	rioClient clientset.Interface

	// volumePluginMgr is the volume plugin manager used to access volume
	// plugins. It must be pre-initialized.
	volumePluginMgr *volume.VolumePluginMgr

	// desiredStateOfWorld is a data structure containing the desired state of
	// the world according to the volume manager: i.e. what volumes should be
	// attached and which Assemblys are referencing the volumes).
	// The data structure is populated by the desired state of the world
	// populator using the nodelet assembly manager.
	desiredStateOfWorld cache.DesiredStateOfWorld

	// actualStateOfWorld is a data structure containing the actual state of
	// the world according to the manager: i.e. which volumes are attached to
	// this node and what Assemblys the volumes are mounted to.
	// The data structure is populated upon successful completion of attach,
	// detach, mount, and unmount actions triggered by the reconciler.
	actualStateOfWorld cache.ActualStateOfWorld

	// operationExecutor is used to start asynchronous attach, detach, mount,
	// and unmount operations.
	operationExecutor operationexecutor.OperationExecutor

	// reconciler runs an asynchronous periodic loop to reconcile the
	// desiredStateOfWorld with the actualStateOfWorld by triggering attach,
	// detach, mount, and unmount operations using the operationExecutor.
	reconciler reconciler.Reconciler

	// desiredStateOfWorldPopulator runs an asynchronous periodic loop to
	// populate the desiredStateOfWorld using the nodelet AssemblyManager.
	desiredStateOfWorldPopulator populator.DesiredStateOfWorldPopulator
}

func (vm *volumeManager) Run(sourcesReady config.SourcesReady, stopCh <-chan struct{}) {
	defer runtime.HandleCrash()

	go vm.desiredStateOfWorldPopulator.Run(sourcesReady, stopCh)
	glog.V(2).Infof("The desired_state_of_world populator starts")

	glog.Infof("Starting Nodelet Volume Manager")
	go vm.reconciler.Run(stopCh)

	<-stopCh
	glog.Infof("Shutting down Nodelet Volume Manager")
}

func (vm *volumeManager) GetMountedVolumesForAssembly(assemblyName types.UniqueAssemblyName) riocontainer.VolumeMap {
	assemblyVolumes := make(riocontainer.VolumeMap)
	for _, mountedVolume := range vm.actualStateOfWorld.GetMountedVolumesForAssembly(assemblyName) {
		assemblyVolumes[mountedVolume.OuterVolumeSpecName] = riocontainer.VolumeInfo{Mounter: mountedVolume.Mounter}
	}
	return assemblyVolumes
}

func (vm *volumeManager) GetExtraSupplementalGroupsForAssembly(assembly *v1.Assembly) []int64 {
	assemblyName := volumehelper.GetUniqueAssemblyName(assembly)
	supplementalGroups := sets.NewString()

	for _, mountedVolume := range vm.actualStateOfWorld.GetMountedVolumesForAssembly(assemblyName) {
		if mountedVolume.VolumeGidValue != "" {
			supplementalGroups.Insert(mountedVolume.VolumeGidValue)
		}
	}

	result := make([]int64, 0, supplementalGroups.Len())
	for _, group := range supplementalGroups.List() {
		iGroup, extra := getExtraSupplementalGid(group, assembly)
		if !extra {
			continue
		}

		result = append(result, int64(iGroup))
	}

	return result
}

func (vm *volumeManager) GetVolumesInUse() []v1.UniqueVolumeName {
	// Report volumes in desired state of world and actual state of world so
	// that volumes are marked in use as soon as the decision is made that the
	// volume *should* be attached to this node until it is safely unmounted.
	desiredVolumes := vm.desiredStateOfWorld.GetVolumesToMount()
	mountedVolumes := vm.actualStateOfWorld.GetGloballyMountedVolumes()
	volumesToReportInUse :=
		make(
			[]v1.UniqueVolumeName,
			0, /* len */
			len(desiredVolumes)+len(mountedVolumes) /* cap */)
	desiredVolumesMap :=
		make(
			map[v1.UniqueVolumeName]bool,
			len(desiredVolumes)+len(mountedVolumes) /* cap */)

	for _, volume := range desiredVolumes {
		if volume.PluginIsAttachable {
			if _, exists := desiredVolumesMap[volume.VolumeName]; !exists {
				desiredVolumesMap[volume.VolumeName] = true
				volumesToReportInUse = append(volumesToReportInUse, volume.VolumeName)
			}
		}
	}

	for _, volume := range mountedVolumes {
		if volume.PluginIsAttachable {
			if _, exists := desiredVolumesMap[volume.VolumeName]; !exists {
				volumesToReportInUse = append(volumesToReportInUse, volume.VolumeName)
			}
		}
	}

	return volumesToReportInUse
}

func (vm *volumeManager) ReconcilerStatesHasBeenSynced() bool {
	return vm.reconciler.StatesHasBeenSynced()
}

func (vm *volumeManager) VolumeIsAttached(
	volumeName v1.UniqueVolumeName) bool {
	return vm.actualStateOfWorld.VolumeExists(volumeName)
}

func (vm *volumeManager) MarkVolumesAsReportedInUse(
	volumesReportedAsInUse []v1.UniqueVolumeName) {
	vm.desiredStateOfWorld.MarkVolumesReportedInUse(volumesReportedAsInUse)
}

func (vm *volumeManager) WaitForAttachAndMount(assembly *v1.Assembly) error {
	expectedVolumes := getExpectedVolumes(assembly)
	if len(expectedVolumes) == 0 {
		// No volumes to verify
		return nil
	}

	glog.V(3).Infof("Waiting for volumes to attach and mount for assembly %q", format.Assembly(assembly))
	UniqueAssemblyName := volumehelper.GetUniqueAssemblyName(assembly)

	// Some assemblys expect to have Setup called over and over again to update.
	// Remount plugins for which this is true. (Atomically updating volumes,
	// like Downward API, depend on this to update the contents of the volume).
	vm.desiredStateOfWorldPopulator.ReprocessAssembly(UniqueAssemblyName)
	vm.actualStateOfWorld.MarkRemountRequired(UniqueAssemblyName)

	err := wait.Poll(
		assemblyAttachAndMountRetryInterval,
		assemblyAttachAndMountTimeout,
		vm.verifyVolumesMountedFunc(UniqueAssemblyName, expectedVolumes))

	if err != nil {
		// Timeout expired
		unmountedVolumes :=
			vm.getUnmountedVolumes(UniqueAssemblyName, expectedVolumes)
		if len(unmountedVolumes) == 0 {
			return nil
		}

		return fmt.Errorf(
			"timeout expired waiting for volumes to attach/mount for assembly %q/%q. list of unattached/unmounted volumes=%v",
			assembly.Namespace,
			assembly.Name,
			unmountedVolumes)
	}

	glog.V(3).Infof("All volumes are attached and mounted for assembly %q", format.Assembly(assembly))
	return nil
}

// verifyVolumesMountedFunc returns a method that returns true when all expected
// volumes are mounted.
func (vm *volumeManager) verifyVolumesMountedFunc(assemblyName types.UniqueAssemblyName, expectedVolumes []string) wait.ConditionFunc {
	return func() (done bool, err error) {
		return len(vm.getUnmountedVolumes(assemblyName, expectedVolumes)) == 0, nil
	}
}

// getUnmountedVolumes fetches the current list of mounted volumes from
// the actual state of the world, and uses it to process the list of
// expectedVolumes. It returns a list of unmounted volumes.
func (vm *volumeManager) getUnmountedVolumes(assemblyName types.UniqueAssemblyName, expectedVolumes []string) []string {
	mountedVolumes := sets.NewString()
	for _, mountedVolume := range vm.actualStateOfWorld.GetMountedVolumesForAssembly(assemblyName) {
		mountedVolumes.Insert(mountedVolume.OuterVolumeSpecName)
	}
	return filterUnmountedVolumes(mountedVolumes, expectedVolumes)
}

// filterUnmountedVolumes adds each element of expectedVolumes that is not in
// mountedVolumes to a list of unmountedVolumes and returns it.
func filterUnmountedVolumes(mountedVolumes sets.String, expectedVolumes []string) []string {
	unmountedVolumes := []string{}
	for _, expectedVolume := range expectedVolumes {
		if !mountedVolumes.Has(expectedVolume) {
			unmountedVolumes = append(unmountedVolumes, expectedVolume)
		}
	}
	return unmountedVolumes
}

// getExpectedVolumes returns a list of volumes that must be mounted in order to
// consider the volume setup step for this assembly satisfied.
func getExpectedVolumes(assembly *v1.Assembly) []string {
	expectedVolumes := []string{}
	if assembly == nil {
		return expectedVolumes
	}

	for _, assemblyVolume := range assembly.Spec.Volumes {
		expectedVolumes = append(expectedVolumes, assemblyVolume.Name)
	}

	return expectedVolumes
}

// getExtraSupplementalGid returns the value of an extra supplemental GID as
// defined by an annotation on a volume and a boolean indicating whether the
// volume defined a GID that the assembly doesn't already request.
func getExtraSupplementalGid(volumeGidValue string, assembly *v1.Assembly) (int64, bool) {
	if volumeGidValue == "" {
		return 0, false
	}

	gid, err := strconv.ParseInt(volumeGidValue, 10, 64)
	if err != nil {
		return 0, false
	}

	// if assembly.Spec.SecurityContext != nil {
	// 	for _, existingGid := range assembly.Spec.SecurityContext.SupplementalGroups {
	// 		if gid == int64(existingGid) {
	// 			return 0, false
	// 		}
	// 	}
	// }

	return gid, true
}

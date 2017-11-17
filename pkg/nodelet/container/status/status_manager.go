/*
Copyright 2014 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package status

import (
	// "sort"
	"sync"
	"time"

	"gitlab.com/rioos/beedi/pkg/client/clientset"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	rioassembly "gitlab.com/rioos/beedi/pkg/nodelet/assembly"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
	// riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	apiequality "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/equality"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/diff"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)

// A wrapper around v1.AssemblyStatus that includes a version to enforce that stale assembly statuses are
// not sent to the API server.
type versionedAssemblyStatus struct {
	status v1.AssemblyStatus
	// Monotonically increasing version number (per assembly).
	version uint64
	// Assembly name & namespace, for sending updates to API server.
	assemblyName      string
	assemblyNamespace string
}

type assemblyStatusSyncRequest struct {
	assemblyUID types.UID
	status      versionedAssemblyStatus
}

// Updates assembly statuses in apiserver. Writes only when new status has changed.
// All methods are thread-safe.
type manager struct {
	rioClient       clientset.Interface
	assemblyManager rioassembly.Manager
	// Map from assembly UID to sync status of the corresponding assembly.
	assemblyStatuses      map[types.UID]versionedAssemblyStatus
	assemblyStatusesLock  sync.RWMutex
	assemblyStatusChannel chan assemblyStatusSyncRequest
	// Map from (mirror) assembly UID to latest status version successfully sent to the API server.
	// apiStatusVersions must only be accessed from the sync thread.
	apiStatusVersions      map[types.UID]uint64
	assemblyDeletionSafety AssemblyDeletionSafetyProvider
}

// AssemblyStatusProvider knows how to provide status for a assembly.  It's intended to be used by other components
// that need to introspect status.
type AssemblyStatusProvider interface {
	// GetAssemblyStatus returns the cached status for the provided assembly UID, as well as whether it
	// was a cache hit.
	GetAssemblyStatus(uid types.UID) (*v1.AssemblyStatus, bool)
}

// An object which provides guarantees that a assembly can be saftely deleted.
type AssemblyDeletionSafetyProvider interface {
	// A function which returns true if the assembly can safely be deleted
	AssemblyResourcesAreReclaimed(assembly *v1.Assembly, status v1.AssemblyStatus) bool
}

// Manager is the Source of truth for nodelet assembly status, and should be kept up-to-date with
// the latest v1.AssemblyStatus. It also syncs updates back to the API server.
type Manager interface {
	AssemblyStatusProvider

	// Start the API server status sync loop.
	Start()

	// SetAssemblyStatus caches updates the cached status for the given assembly, and triggers a status update.
	SetAssemblyStatus(assembly *v1.Assembly, status v1.AssemblyStatus)

	// SetContainerReadiness updates the cached container status with the given readiness, and
	// triggers a status update.
	SetContainerReadiness(assemblyUID types.UID, containerID riocontainer.ContainerID, ready bool)

	// TerminateAssembly resets the container status for the provided assembly to terminated and triggers
	// a status update.
	TerminateAssembly(assembly *v1.Assembly)

	// RemoveOrphanedStatuses scans the status cache and removes any entries for assemblys not included in
	// the provided assemblyUIDs.
	RemoveOrphanedStatuses(assemblyUIDs map[types.UID]bool)
}

const syncPeriod = 10 * time.Second

func NewManager(rioClient clientset.Interface, assemblyManager rioassembly.Manager, assemblyDeletionSafety AssemblyDeletionSafetyProvider) Manager {
	return &manager{
		rioClient:              rioClient,
		assemblyManager:        assemblyManager,
		assemblyStatuses:       make(map[types.UID]versionedAssemblyStatus),
		assemblyStatusChannel:  make(chan assemblyStatusSyncRequest, 1000), // Buffer up to 1000 statuses
		apiStatusVersions:      make(map[types.UID]uint64),
		assemblyDeletionSafety: assemblyDeletionSafety,
	}
}

// isStatusEqual returns true if the given assembly statuses are equal, false otherwise.
// This method normalizes the status before comparing so as to make sure that meaningless
// changes will be ignored.
func isStatusEqual(oldStatus, status *v1.AssemblyStatus) bool {
	return apiequality.Semantic.DeepEqual(status, oldStatus)
}

func (m *manager) Start() {
	// Don't start the status manager if we don't have a client. This will happen
	// on the master, where the nodelet is responsible for bootstrapping the assemblys
	// of the master components.
	if m.rioClient == nil {
		glog.Infof("Rioos client is nil, not starting status manager.")
		return
	}

	glog.Info("Starting to sync assembly status with apiserver")
	syncTicker := time.Tick(syncPeriod)
	// syncAssembly and syncBatch share the same go routine to avoid sync races.
	go wait.Forever(func() {
		select {
		case syncRequest := <-m.assemblyStatusChannel:
			glog.V(5).Infof("Status Manager: syncing assembly: %q, with status: (%d, %v) from assemblyStatusChannel",
				syncRequest.assemblyUID, syncRequest.status.version, syncRequest.status.status)
			m.syncAssembly(syncRequest.assemblyUID, syncRequest.status)
		case <-syncTicker:
			m.syncBatch()
		}
	}, 0)
}

func (m *manager) GetAssemblyStatus(uid types.UID) (*v1.AssemblyStatus, bool) {
	m.assemblyStatusesLock.RLock()
	defer m.assemblyStatusesLock.RUnlock()
	status, ok := m.assemblyStatuses[m.assemblyManager.TranslateAssemblyUID(uid)]
	return &status.status, ok
}

func (m *manager) SetAssemblyStatus(assembly *v1.Assembly, status v1.AssemblyStatus) {
	m.assemblyStatusesLock.Lock()
	defer m.assemblyStatusesLock.Unlock()
	// Make sure we're caching a deep copy.
	status, err := copyStatus(&status)
	if err != nil {
		return
	}
	// Force a status update if deletion timestamp is set. This is necessary
	// because if the assembly is in the non-running state, the assembly worker still
	// needs to be able to trigger an update and/or deletion.
	m.updateStatusInternal(assembly, status, assembly.DeletionTimestamp != nil)
}

func (m *manager) SetContainerReadiness(assemblyUID types.UID, containerID riocontainer.ContainerID, ready bool) {
	m.assemblyStatusesLock.Lock()
	defer m.assemblyStatusesLock.Unlock()

	assembly, ok := m.assemblyManager.GetAssemblyByUID(assemblyUID)
	if !ok {
		glog.V(4).Infof("Assembly %q has been deleted, no need to update readiness", string(assemblyUID))
		return
	}

	oldStatus, found := m.assemblyStatuses[assembly.UID]
	if !found {
		glog.Warningf("Container readiness changed before assembly has synced: %q - %q",
			format.Assembly(assembly), containerID.String())
		return
	}

	// Find the container to update.
	containerStatus, _, ok := findContainerStatus(&oldStatus.status, containerID.String())
	if !ok {
		glog.Warningf("Container readiness changed for unknown container: %q - %q",
			format.Assembly(assembly), containerID.String())
		return
	}

	if containerStatus.Ready == ready {
		glog.V(4).Infof("Container readiness unchanged (%v): %q - %q", ready,
			format.Assembly(assembly), containerID.String())
		return
	}

	// Make sure we're not updating the cached version.
	status, err := copyStatus(&oldStatus.status)
	if err != nil {
		return
	}
	containerStatus, _, _ = findContainerStatus(&status, containerID.String())
	containerStatus.Ready = ready

	// Update assembly condition.
	readyConditionIndex := -1
	for i, condition := range status.Conditions {
		if condition.ConditionType == v1.AssemblyNetworkReady {
			readyConditionIndex = i
			break
		}
	}
	readyCondition := GenerateAssemblyReadyCondition(assembly.Spec, []v1.ContainerStatus{}, status.Phase)
	if readyConditionIndex != -1 {
		status.Conditions[readyConditionIndex] = readyCondition
	} else {
		glog.Warningf("AssemblyStatus missing AssemblyReady condition: %+v", status)
		status.Conditions = append(status.Conditions, readyCondition)
	}

	m.updateStatusInternal(assembly, status, false)
}

func findContainerStatus(status *v1.AssemblyStatus, containerID string) (containerStatus *v1.ContainerStatus, init bool, ok bool) {
	// Find the container to update.
	// for i, c := range status.ContainerStatuses {
	// 	if c.ContainerID == containerID {
	// 		return &status.ContainerStatuses[i], false, true
	// 	}
	// }

	// for i, c := range status.InitContainerStatuses {
	// 	if c.ContainerID == containerID {
	// 		return &status.InitContainerStatuses[i], true, true
	// 	}
	// }

	return nil, false, false

}

func (m *manager) TerminateAssembly(assembly *v1.Assembly) {
	m.assemblyStatusesLock.Lock()
	defer m.assemblyStatusesLock.Unlock()
	oldStatus := assembly.Status
	if cachedStatus, ok := m.assemblyStatuses[assembly.UID]; ok {
		oldStatus = &cachedStatus.status
	}
	status, err := copyStatus(oldStatus)
	if err != nil {
		return
	}
	// for i := range status.ContainerStatuses {
	// 	status.ContainerStatuses[i].State = v1.ContainerState{
	// 		Terminated: &v1.ContainerStateTerminated{},
	// 	}
	// }
	// for i := range status.InitContainerStatuses {
	// 	status.InitContainerStatuses[i].State = v1.ContainerState{
	// 		Terminated: &v1.ContainerStateTerminated{},
	// 	}
	// }
	m.updateStatusInternal(assembly, status, true)
}

// updateStatusInternal updates the internal status cache, and queues an update to the api server if
// necessary. Returns whether an update was triggered.
// This method IS NOT THREAD SAFE and must be called from a locked function.
func (m *manager) updateStatusInternal(assembly *v1.Assembly, status v1.AssemblyStatus, forceUpdate bool) bool {
	var oldStatus v1.AssemblyStatus
	cachedStatus, isCached := m.assemblyStatuses[assembly.UID]
	if isCached {
		oldStatus = cachedStatus.status
	} else {
		oldStatus = *assembly.Status
	}

	// Set ReadyCondition.LastTransitionTime.
	if _, readyCondition := assemblyutil.GetAssemblyCondition(&status, v1.AssemblyReady); readyCondition != nil {
		// Need to set LastTransitionTime.
		// lastTransitionTime := metav1.Now()
		_, oldReadyCondition := assemblyutil.GetAssemblyCondition(&oldStatus, v1.AssemblyReady)
		if oldReadyCondition != nil && readyCondition.Status == oldReadyCondition.Status {
			// lastTransitionTime = oldReadyCondition.LastTransitionTime
		}
		readyCondition.LastTransitionTime = "" //lastTransitionTime
	}

	// Set InitializedCondition.LastTransitionTime.
	if _, initCondition := assemblyutil.GetAssemblyCondition(&status, v1.AssemblyConditionInitialized); initCondition != nil {
		// Need to set LastTransitionTime.
		// lastTransitionTime := metav1.Now()
		_, oldInitCondition := assemblyutil.GetAssemblyCondition(&oldStatus, v1.AssemblyConditionInitialized)
		if oldInitCondition != nil && initCondition.Status == oldInitCondition.Status {
			// lastTransitionTime = oldInitCondition.LastTransitionTime
		}
		initCondition.LastTransitionTime = "" //lastTransitionTime
	}

	// // ensure that the start time does not change across updates.
	// if oldStatus.StartTime != nil && !oldStatus.StartTime.IsZero() {
	// 	status.StartTime = oldStatus.StartTime
	// } else if status.StartTime.IsZero() {
	// 	// if the status has no start time, we need to set an initial time
	// 	now := metav1.Now()
	// 	status.StartTime = &now
	// }

	normalizeStatus(assembly, &status)
	// The intent here is to prevent concurrent updates to a assembly's status from
	// clobbering each other so the phase of a assembly progresses monotonically.
	if isCached && isStatusEqual(&cachedStatus.status, &status) && !forceUpdate {
		glog.V(3).Infof("Ignoring same status for assembly %q, status: %+v", format.Assembly(assembly), status)
		return false // No new status.
	}

	newStatus := versionedAssemblyStatus{
		status:            status,
		version:           cachedStatus.version + 1,
		assemblyName:      assembly.Name,
		assemblyNamespace: assembly.Namespace,
	}
	m.assemblyStatuses[assembly.UID] = newStatus

	select {
	case m.assemblyStatusChannel <- assemblyStatusSyncRequest{assembly.UID, newStatus}:
		glog.V(5).Infof("Status Manager: adding assembly: %q, with status: (%q, %v) to assemblyStatusChannel",
			assembly.UID, newStatus.version, newStatus.status)
		return true
	default:
		// Let the periodic syncBatch handle the update if the channel is full.
		// We can't block, since we hold the mutex lock.
		glog.V(4).Infof("Skpping the status update for assembly %q for now because the channel is full; status: %+v",
			format.Assembly(assembly), status)
		return false
	}
}

// deleteAssemblyStatus simply removes the given assembly from the status cache.
func (m *manager) deleteAssemblyStatus(uid types.UID) {
	m.assemblyStatusesLock.Lock()
	defer m.assemblyStatusesLock.Unlock()
	delete(m.assemblyStatuses, uid)
}

// TODO(filipg): It'd be cleaner if we can do this without signal from user.
func (m *manager) RemoveOrphanedStatuses(assemblyUIDs map[types.UID]bool) {
	m.assemblyStatusesLock.Lock()
	defer m.assemblyStatusesLock.Unlock()
	for key := range m.assemblyStatuses {
		if _, ok := assemblyUIDs[key]; !ok {
			glog.V(5).Infof("Removing %q from status map.", key)
			delete(m.assemblyStatuses, key)
		}
	}
}

// syncBatch syncs assemblys statuses with the apiserver.
func (m *manager) syncBatch() {
	var updatedStatuses []assemblyStatusSyncRequest
	assemblyToMirror, mirrorToAssembly := m.assemblyManager.GetUIDTranslations()
	func() { // Critical section
		m.assemblyStatusesLock.RLock()
		defer m.assemblyStatusesLock.RUnlock()

		// Clean up orphaned versions.
		for uid := range m.apiStatusVersions {
			_, hasAssembly := m.assemblyStatuses[uid]
			_, hasMirror := mirrorToAssembly[uid]
			if !hasAssembly && !hasMirror {
				delete(m.apiStatusVersions, uid)
			}
		}

		for uid, status := range m.assemblyStatuses {
			syncedUID := uid
			if mirrorUID, ok := assemblyToMirror[uid]; ok {
				if mirrorUID == "" {
					glog.V(5).Infof("Static assembly %q (%s/%s) does not have a corresponding mirror assembly; skipping", uid, status.assemblyName, status.assemblyNamespace)
					continue
				}
				syncedUID = mirrorUID
			}
			if m.needsUpdate(syncedUID, status) {
				updatedStatuses = append(updatedStatuses, assemblyStatusSyncRequest{uid, status})
			} else if m.needsReconcile(uid, status.status) {
				// Delete the apiStatusVersions here to force an update on the assembly status
				// In most cases the deleted apiStatusVersions here should be filled
				// soon after the following syncAssembly() [If the syncAssembly() sync an update
				// successfully].
				delete(m.apiStatusVersions, syncedUID)
				updatedStatuses = append(updatedStatuses, assemblyStatusSyncRequest{uid, status})
			}
		}
	}()

	for _, update := range updatedStatuses {
		glog.V(5).Infof("Status Manager: syncAssembly in syncbatch. assembly UID: %q", update.assemblyUID)
		m.syncAssembly(update.assemblyUID, update.status)
	}
}

// syncAssembly syncs the given status with the API server. The caller must not hold the lock.
func (m *manager) syncAssembly(uid types.UID, status versionedAssemblyStatus) {
	if !m.needsUpdate(uid, status) {
		glog.V(1).Infof("Status for assembly %q is up-to-date; skipping", uid)
		return
	}

	// TODO: make me easier to express from client code
	assembly, err := m.rioClient.Core().Assemblys().Get(status.assemblyName, metav1.GetOptions{})
	if errors.IsNotFound(err) {
		glog.V(3).Infof("Assembly %q (%s) does not exist on the server", status.assemblyName, uid)
		// If the Assembly is deleted the status will be cleared in
		// RemoveOrphanedStatuses, so we just ignore the update here.
		return
	}
	if err != nil {
		glog.Warningf("Failed to get status for assembly %q: %v", format.AssemblyDesc(status.assemblyName, status.assemblyNamespace, uid), err)
		return
	}

	translatedUID := m.assemblyManager.TranslateAssemblyUID(assembly.UID)
	if len(translatedUID) > 0 && translatedUID != uid {
		glog.V(2).Infof("Assembly %q was deleted and then recreated, skipping status update; old UID %q, new UID %q", format.Assembly(assembly), uid, translatedUID)
		m.deleteAssemblyStatus(uid)
		return
	}
	assembly.Status = &status.status
	// if err := assemblyutil.SetInitContainersStatusesAnnotations(assembly); err != nil {
	// 	glog.Error(err)
	// }
	// TODO: handle conflict as a retry, make that easier too.
	newAssembly, err := m.rioClient.Core().Assemblys().UpdateStatus(assembly)
	if err != nil {
		glog.Warningf("Failed to update status for assembly %q: %v", format.Assembly(assembly), err)
		return
	}
	assembly = newAssembly

	glog.V(3).Infof("Status for assembly %q updated successfully: (%d, %+v)", format.Assembly(assembly), status.version, status.status)
	m.apiStatusVersions[assembly.UID] = status.version

	// We don't handle graceful deletion of mirror assemblys.
	if m.canBeDeleted(assembly, status.status) {
		deleteOptions := metav1.NewDeleteOptions(0)
		// Use the assembly UID as the precondition for deletion to prevent deleting a newly created assembly with the same name and namespace.
		deleteOptions.Preconditions = metav1.NewUIDPreconditions(string(assembly.UID))
		err = m.rioClient.Core().Assemblys().Delete(assembly.Name, deleteOptions)
		if err != nil {
			glog.Warningf("Failed to delete status for assembly %q: %v", format.Assembly(assembly), err)
			return
		}
		glog.V(3).Infof("Assembly %q fully terminated and removed from etcd", format.Assembly(assembly))
		m.deleteAssemblyStatus(uid)
	}
}

// needsUpdate returns whether the status is stale for the given assembly UID.
// This method is not thread safe, and most only be accessed by the sync thread.
func (m *manager) needsUpdate(uid types.UID, status versionedAssemblyStatus) bool {
	latest, ok := m.apiStatusVersions[uid]
	if !ok || latest < status.version {
		return true
	}
	assembly, ok := m.assemblyManager.GetAssemblyByUID(uid)
	if !ok {
		return false
	}
	return m.canBeDeleted(assembly, status.status)
}

func (m *manager) canBeDeleted(assembly *v1.Assembly, status v1.AssemblyStatus) bool {
	if assembly.DeletionTimestamp == nil { // || rioassembly.IsMirrorAssembly(assembly)
		return false
	}
	return m.assemblyDeletionSafety.AssemblyResourcesAreReclaimed(assembly, status)
}

// needsReconcile compares the given status with the status in the assembly manager (which
// in fact comes from apiserver), returns whether the status needs to be reconciled with
// the apiserver. Now when assembly status is inconsistent between apiserver and nodelet,
// nodelet should forcibly send an update to reconcile the inconsistence, because nodelet
// should be the source of truth of assembly status.
// NOTE(random-liu): It's simpler to pass in mirror assembly uid and get mirror assembly by uid, but
// now the assembly manager only supports getting mirror assembly by static assembly, so we have to pass
// static assembly uid here.
// TODO(random-liu): Simplify the logic when mirror assembly manager is added.
func (m *manager) needsReconcile(uid types.UID, status v1.AssemblyStatus) bool {
	// The assembly could be a static assembly, so we should translate first.
	assembly, ok := m.assemblyManager.GetAssemblyByUID(uid)
	if !ok {
		glog.V(4).Infof("Assembly %q has been deleted, no need to reconcile", string(uid))
		return false
	}
	// If the assembly is a static assembly, we should check its mirror assembly, because only status in mirror assembly is meaningful to us.
	if rioassembly.IsStaticAssembly(assembly) {
		// mirrorAssembly, ok := m.assemblyManager.GetMirrorAssemblyByAssembly(assembly)
		// if !ok {
		// 	glog.V(4).Infof("Static assembly %q has no corresponding mirror assembly, no need to reconcile", format.Assembly(assembly))
		// 	return false
		// }
		// assembly = mirrorAssembly
	}

	assemblyStatus, err := copyStatus(assembly.Status)
	if err != nil {
		return false
	}
	normalizeStatus(assembly, &assemblyStatus)

	if isStatusEqual(&assemblyStatus, &status) {
		// If the status from the source is the same with the cached status,
		// reconcile is not needed. Just return.
		return false
	}
	glog.V(3).Infof("Assembly status is inconsistent with cached status for assembly %q, a reconciliation should be triggered:\n %+v", format.Assembly(assembly),
		diff.ObjectDiff(assemblyStatus, status))

	return true
}

// We add this function, because apiserver only supports *RFC3339* now, which means that the timestamp returned by
// apiserver has no nanosecond information. However, the timestamp returned by metav1.Now() contains nanosecond,
// so when we do comparison between status from apiserver and cached status, isStatusEqual() will always return false.
// There is related issue #15262 and PR #15263 about this.
// In fact, the best way to solve this is to do it on api side. However, for now, we normalize the status locally in
// nodelet temporarily.
// TODO(random-liu): Remove timestamp related logic after apiserver supports nanosecond or makes it consistent.
func normalizeStatus(assembly *v1.Assembly, status *v1.AssemblyStatus) *v1.AssemblyStatus {
	// bytesPerStatus := riocontainer.MaxAssemblyTerminationMessageLogLength
	// if containers := len(assembly.Spec.Containers) + len(assembly.Spec.InitContainers); containers > 0 {
	// 	bytesPerStatus = bytesPerStatus / containers
	// }
	// normalizeTimeStamp := func(t *metav1.Time) {
	// 	*t = t.Rfc3339Copy()
	// }
	// normalizeContainerState := func(c *v1.ContainerState) {
	// 	if c.Running != nil {
	// 		normalizeTimeStamp(&c.Running.StartedAt)
	// 	}
	// 	if c.Terminated != nil {
	// 		normalizeTimeStamp(&c.Terminated.StartedAt)
	// 		normalizeTimeStamp(&c.Terminated.FinishedAt)
	// 		if len(c.Terminated.Message) > bytesPerStatus {
	// 			c.Terminated.Message = c.Terminated.Message[:bytesPerStatus]
	// 		}
	// 	}
	// }
	//
	// if status.StartTime != nil {
	// 	normalizeTimeStamp(status.StartTime)
	// }
	// for i := range status.Conditions {
	// 	condition := &status.Conditions[i]
	// 	normalizeTimeStamp(&condition.LastProbeTime)
	// 	normalizeTimeStamp(&condition.LastTransitionTime)
	// }
	//
	// // update container statuses
	// for i := range status.ContainerStatuses {
	// 	cstatus := &status.ContainerStatuses[i]
	// 	normalizeContainerState(&cstatus.State)
	// 	normalizeContainerState(&cstatus.LastTerminationState)
	// }
	// // Sort the container statuses, so that the order won't affect the result of comparison
	// // sort.Sort(riotypes.SortedContainerStatuses(status.ContainerStatuses))
	//
	// // update init container statuses
	// for i := range status.InitContainerStatuses {
	// 	cstatus := &status.InitContainerStatuses[i]
	// 	normalizeContainerState(&cstatus.State)
	// 	normalizeContainerState(&cstatus.LastTerminationState)
	// }
	// // Sort the container statuses, so that the order won't affect the result of comparison
	// riotypes.SortInitContainerStatuses(assembly, status.InitContainerStatuses)
	return status
}

func copyStatus(source *v1.AssemblyStatus) (v1.AssemblyStatus, error) {
	clone, err := api.Scheme.DeepCopy(source)
	if err != nil {
		glog.Errorf("Failed to clone status %+v: %v", source, err)
		return v1.AssemblyStatus{}, err
	}
	status := *clone.(*v1.AssemblyStatus)
	return status, nil
}

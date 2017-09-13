/*
Copyright 2014 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package config

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/apimachinery/pkg/util/validation/field"
	"k8s.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/pkg/api"
	// k8s_api_v1 "gitlab.com/rioos/beedi/pkg/api/v1"
	assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	// "gitlab.com/rioos/beedi/pkg/api/validation"
	// kubecontainer "gitlab.com/rioos/beedi/pkg/nodelet/container/container"
  riovirt "gitlab.com/rioos/beedi/pkg/nodelet/virtruntime"
	// "gitlab.com/rioos/beedi/pkg/nodelet/events"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/util/config"
)

// AssemblyConfigNotificationMode describes how changes are sent to the update channel.
type AssemblyConfigNotificationMode int

const (
	// AssemblyConfigNotificationUnknown is the default value for
	// AssemblyConfigNotificationMode when uninitialized.
	AssemblyConfigNotificationUnknown = iota
	// AssemblyConfigNotificationSnapshot delivers the full configuration as a SET whenever
	// any change occurs.
	AssemblyConfigNotificationSnapshot
	// AssemblyConfigNotificationSnapshotAndUpdates delivers an UPDATE and DELETE message whenever assemblys are
	// changed, and a SET message if there are any additions or removals.
	AssemblyConfigNotificationSnapshotAndUpdates
	// AssemblyConfigNotificationIncremental delivers ADD, UPDATE, DELETE, REMOVE, RECONCILE to the update channel.
	AssemblyConfigNotificationIncremental
)

// AssemblyConfig is a configuration mux that merges many sources of assembly configuration into a single
// consistent structure, and then delivers incremental change notifications to listeners
// in order.
type AssemblyConfig struct {
	assemblys *assemblyStorage
	mux  *config.Mux

	// the channel of denormalized changes passed to listeners
	updates chan nodetypes.AssemblyUpdate

	// contains the list of all configured sources
	sourcesLock sync.Mutex
	sources     sets.String
}

// NewAssemblyConfig creates an object that can merge many configuration sources into a stream
// of normalized updates to a assembly configuration.
func NewAssemblyConfig(mode AssemblyConfigNotificationMode, recorder record.EventRecorder) *AssemblyConfig {
	updates := make(chan nodetypes.AssemblyUpdate, 50)
	storage := newAssemblyStorage(updates, mode, recorder)
	assemblyConfig := &AssemblyConfig{
		assemblys:    storage,
		mux:     config.NewMux(storage),
		updates: updates,
		sources: sets.String{},
	}
	return assemblyConfig
}

// Channel creates or returns a config source channel.  The channel
// only accepts AssemblyUpdates
func (c *AssemblyConfig) Channel(source string) chan<- interface{} {
	c.sourcesLock.Lock()
	defer c.sourcesLock.Unlock()
	c.sources.Insert(source)
	return c.mux.Channel(source)
}

// SeenAllSources returns true if seenSources contains all sources in the
// config, and also this config has received a SET message from each source.
func (c *AssemblyConfig) SeenAllSources(seenSources sets.String) bool {
	if c.assemblys == nil {
		return false
	}
	glog.V(6).Infof("Looking for %v, have seen %v", c.sources.List(), seenSources)
	return seenSources.HasAll(c.sources.List()...) && c.assemblys.seenSources(c.sources.List()...)
}

// Updates returns a channel of updates to the configuration, properly denormalized.
func (c *AssemblyConfig) Updates() <-chan nodetypes.AssemblyUpdate {
	return c.updates
}

// Sync requests the full configuration be delivered to the update channel.
func (c *AssemblyConfig) Sync() {
	c.assemblys.Sync()
}

// assemblyStorage manages the current assembly state at any point in time and ensures updates
// to the channel are delivered in order.  Note that this object is an in-memory source of
// "truth" and on creation contains zero entries.  Once all previously read sources are
// available, then this object should be considered authoritative.
type assemblyStorage struct {
	assemblyLock sync.RWMutex
	// map of source name to assembly uid to assembly reference
	assemblys map[string]map[types.UID]*v1.Assembly
	mode AssemblyConfigNotificationMode

	// ensures that updates are delivered in strict order
	// on the updates channel
	updateLock sync.Mutex
	updates    chan<- nodetypes.AssemblyUpdate

	// contains the set of all sources that have sent at least one SET
	sourcesSeenLock sync.RWMutex
	sourcesSeen     sets.String

	// the EventRecorder to use
	recorder record.EventRecorder
}

// TODO: AssemblyConfigNotificationMode could be handled by a listener to the updates channel
// in the future, especially with multiple listeners.
// TODO: allow initialization of the current state of the store with snapshotted version.
func newAssemblyStorage(updates chan<- nodetypes.AssemblyUpdate, mode AssemblyConfigNotificationMode, recorder record.EventRecorder) *assemblyStorage {
	return &assemblyStorage{
		assemblys:        make(map[string]map[types.UID]*v1.Assembly),
		mode:        mode,
		updates:     updates,
		sourcesSeen: sets.String{},
		recorder:    recorder,
	}
}

// Merge normalizes a set of incoming changes from different sources into a map of all Assemblys
// and ensures that redundant changes are filtered out, and then pushes zero or more minimal
// updates onto the update channel.  Ensures that updates are delivered in order.
func (s *assemblyStorage) Merge(source string, change interface{}) error {
	s.updateLock.Lock()
	defer s.updateLock.Unlock()
  fmt.Println("**********assemblyStorage****Merge*****",source)
	seenBefore := s.sourcesSeen.Has(source)
	fmt.Println("****seenBefore**** : ",seenBefore)
	adds, updates, deletes, removes, reconciles := s.merge(source, change)
	fmt.Println("*******************after merge gets splited assemblys ********")
	firstSet := !seenBefore && s.sourcesSeen.Has(source)
  fmt.Println("****firstSet**** : ",firstSet)
	// deliver update notifications
	switch s.mode {
	case AssemblyConfigNotificationIncremental:
		if len(removes.Assemblys) > 0 {
			s.updates <- *removes
		}
		if len(adds.Assemblys) > 0 {
			s.updates <- *adds
		}
		if len(updates.Assemblys) > 0 {
			s.updates <- *updates
		}
		if len(deletes.Assemblys) > 0 {
			fmt.Println("**********************")
			s.updates <- *deletes
		}
		if firstSet && len(adds.Assemblys) == 0 && len(updates.Assemblys) == 0 && len(deletes.Assemblys) == 0 {
			// Send an empty update when first seeing the source and there are
			// no ADD or UPDATE or DELETE assemblys from the source. This signals nodelet that
			// the source is ready.
			fmt.Println("************firstSet********all empty*****signals nodelet that the source is ready.******")
			s.updates <- *adds
		}
		// Only add reconcile support here, because nodelet doesn't support Snapshot update now.
		if len(reconciles.Assemblys) > 0 {
			s.updates <- *reconciles
		}

	case AssemblyConfigNotificationSnapshotAndUpdates:
		if len(removes.Assemblys) > 0 || len(adds.Assemblys) > 0 || firstSet {
			s.updates <- nodetypes.AssemblyUpdate{Assemblys: s.MergedState().([]*v1.Assembly), Op: nodetypes.SET, Source: source}
		}
		if len(updates.Assemblys) > 0 {
			s.updates <- *updates
		}
		if len(deletes.Assemblys) > 0 {
			s.updates <- *deletes
		}

	case AssemblyConfigNotificationSnapshot:
		if len(updates.Assemblys) > 0 || len(deletes.Assemblys) > 0 || len(adds.Assemblys) > 0 || len(removes.Assemblys) > 0 || firstSet {
			s.updates <- nodetypes.AssemblyUpdate{Assemblys: s.MergedState().([]*v1.Assembly), Op: nodetypes.SET, Source: source}
		}

	case AssemblyConfigNotificationUnknown:
		fallthrough
	default:
		panic(fmt.Sprintf("unsupported AssemblyConfigNotificationMode: %#v", s.mode))
	}

	return nil
}

func (s *assemblyStorage) merge(source string, change interface{}) (adds, updates, deletes, removes, reconciles *nodetypes.AssemblyUpdate) {
	s.assemblyLock.Lock()
	defer s.assemblyLock.Unlock()

	addAssemblys := []*v1.Assembly{}
	updateAssemblys := []*v1.Assembly{}
	deleteAssemblys := []*v1.Assembly{}
	removeAssemblys := []*v1.Assembly{}
	reconcileAssemblys := []*v1.Assembly{}

	assemblys := s.assemblys[source]
	if assemblys == nil {
		assemblys = make(map[types.UID]*v1.Assembly)
	}

	// updateAssemblyFunc is the local function which updates the assembly cache *oldAssemblys* with new assemblys *newAssemblys*.
	// After updated, new assembly will be stored in the assembly cache *assemblys*.
	// Notice that *assemblys* and *oldAssemblys* could be the same cache.
	updateAssemblysFunc := func(newAssemblys []*v1.Assembly, oldAssemblys, assemblys map[types.UID]*v1.Assembly) {
		filtered := filterInvalidAssemblys(newAssemblys, source, s.recorder)
		for _, ref := range filtered {
			// Annotate the assembly with the source before any comparison.
			if ref.Annotations == nil {
				ref.Annotations = make(map[string]string)
			}
			ref.Annotations[nodetypes.ConfigSourceAnnotationKey] = source
			if existing, found := oldAssemblys[ref.UID]; found {
				assemblys[ref.UID] = existing
				needUpdate, needReconcile, needGracefulDelete := checkAndUpdateAssembly(existing, ref)
				if needUpdate {
					updateAssemblys = append(updateAssemblys, existing)
				} else if needReconcile {
					reconcileAssemblys = append(reconcileAssemblys, existing)
				} else if needGracefulDelete {
					deleteAssemblys = append(deleteAssemblys, existing)
				}
				continue
			}
			recordAssemblyFirstSeenTime(ref)
			assemblys[ref.UID] = ref
			addAssemblys = append(addAssemblys, ref)
		}
	}

	update := change.(nodetypes.AssemblyUpdate)
	// The InitContainers and InitContainerStatuses fields are lost during
	// serialization and deserialization. They are conveyed via Annotations.
	// Setting these fields here so that nodelet doesn't have to check for
	// annotations.
	if source == nodetypes.ApiserverSource {
		for _, assembly := range update.Assemblys {
			if err := assemblyutil.SetInitContainersAndStatuses(assembly); err != nil {
				glog.Error(err)
			}
		}
	}
	switch update.Op {
	case nodetypes.ADD, nodetypes.UPDATE, nodetypes.DELETE:
		if update.Op == nodetypes.ADD {
			glog.V(4).Infof("Adding new assemblys from source %s : %v", source, update.Assemblys)
		} else if update.Op == nodetypes.DELETE {
			glog.V(4).Infof("Graceful deleting assemblys from source %s : %v", source, update.Assemblys)
		} else {
			glog.V(4).Infof("Updating assemblys from source %s : %v", source, update.Assemblys)
		}
		updateAssemblysFunc(update.Assemblys, assemblys, assemblys)

	case nodetypes.REMOVE:
		glog.V(4).Infof("Removing assemblys from source %s : %v", source, update.Assemblys)
		for _, value := range update.Assemblys {
			if existing, found := assemblys[value.UID]; found {
				// this is a delete
				delete(assemblys, value.UID)
				removeAssemblys = append(removeAssemblys, existing)
				continue
			}
			// this is a no-op
		}

	case nodetypes.SET:
		glog.V(4).Infof("Setting assemblys for source %s", source)
		s.markSourceSet(source)
		// Clear the old map entries by just creating a new map
		oldAssemblys := assemblys
		assemblys = make(map[types.UID]*v1.Assembly)
		updateAssemblysFunc(update.Assemblys, oldAssemblys, assemblys)
		for uid, existing := range oldAssemblys {
			if _, found := assemblys[uid]; !found {
				// this is a delete
				removeAssemblys = append(removeAssemblys, existing)
			}
		}

	default:
		glog.Warningf("Received invalid update type: %v", update)

	}

	s.assemblys[source] = assemblys

	adds = &nodetypes.AssemblyUpdate{Op: nodetypes.ADD, Assemblys: copyAssemblys(addAssemblys), Source: source}
	updates = &nodetypes.AssemblyUpdate{Op: nodetypes.UPDATE, Assemblys: copyAssemblys(updateAssemblys), Source: source}
	deletes = &nodetypes.AssemblyUpdate{Op: nodetypes.DELETE, Assemblys: copyAssemblys(deleteAssemblys), Source: source}
	removes = &nodetypes.AssemblyUpdate{Op: nodetypes.REMOVE, Assemblys: copyAssemblys(removeAssemblys), Source: source}
	reconciles = &nodetypes.AssemblyUpdate{Op: nodetypes.RECONCILE, Assemblys: copyAssemblys(reconcileAssemblys), Source: source}

	return adds, updates, deletes, removes, reconciles
}

func (s *assemblyStorage) markSourceSet(source string) {
	s.sourcesSeenLock.Lock()
	defer s.sourcesSeenLock.Unlock()
	s.sourcesSeen.Insert(source)
}

func (s *assemblyStorage) seenSources(sources ...string) bool {
	s.sourcesSeenLock.RLock()
	defer s.sourcesSeenLock.RUnlock()
	return s.sourcesSeen.HasAll(sources...)
}

func filterInvalidAssemblys(assemblys []*v1.Assembly, source string, recorder record.EventRecorder) (filtered []*v1.Assembly) {
	names := sets.String{}
	for i, assembly := range assemblys {
    glog.Infof("validating Assembly[%d] (%s) from %s : %v", i+1, assembly.Name /* format.Assembly(assembly)*/, source)
		var errlist field.ErrorList
    /** RioOS  we dont need conversion **/
		// TODO: remove the conversion when validation is performed on versioned objects.
		// internalAssembly := &api.Assembly{}
		// if err := k8s_api_v1.Convert_v1_Assembly_To_api_Assembly(assembly, internalAssembly, nil); err != nil {
		// 	glog.Warningf("Assembly[%d] (%s) from %s failed to convert to v1, ignoring: %v", i+1, format.Assembly(assembly), source, err)
		// 	recorder.Eventf(assembly, v1.EventTypeWarning, "FailedConversion", "Error converting assembly %s from %s, ignoring: %v", format.Assembly(assembly), source, err)
		// 	continue
		// }
		// if errs := validation.ValidateAssembly(internalAssembly); len(errs) != 0 {
		// 	errlist = append(errlist, errs...)
		// 	// If validation fails, don't trust it any further -
		// 	// even Name could be bad.
		// } else {
			name := riovirt.GetAssemblyFullName(assembly)
			if names.Has(name) {
				// TODO: when validation becomes versioned, this gets a bit
				// more complicated.
			 	errlist = append(errlist, field.Duplicate(field.NewPath("metadata", "name"), assembly.Name))
			} else {
				names.Insert(name)
			}
		// }
		// if len(errlist) > 0 {
		// 	err := errlist.ToAggregate()
		// 	glog.Warningf("Assembly[%d] (%s) from %s failed validation, ignoring: %v", i+1, format.Assembly(assembly), source, err)
		// 	recorder.Eventf(assembly, v1.EventTypeWarning, events.FailedValidation, "Error validating assembly %s from %s, ignoring: %v", format.Assembly(assembly), source, err)
		// 	continue
		// }
		filtered = append(filtered, assembly)
	}
	return
}

// Annotations that the nodelet adds to the assembly.
var localAnnotations = []string{
	nodetypes.ConfigSourceAnnotationKey,
	nodetypes.ConfigMirrorAnnotationKey,
	nodetypes.ConfigFirstSeenAnnotationKey,
}

func isLocalAnnotationKey(key string) bool {
	for _, localKey := range localAnnotations {
		if key == localKey {
			return true
		}
	}
	return false
}

// isAnnotationMapEqual returns true if the existing annotation Map is equal to candidate except
// for local annotations.
func isAnnotationMapEqual(existingMap, candidateMap map[string]string) bool {
	if candidateMap == nil {
		candidateMap = make(map[string]string)
	}
	for k, v := range candidateMap {
		if isLocalAnnotationKey(k) {
			continue
		}
		if existingValue, ok := existingMap[k]; ok && existingValue == v {
			continue
		}
		return false
	}
	for k := range existingMap {
		if isLocalAnnotationKey(k) {
			continue
		}
		// stale entry in existing map.
		if _, exists := candidateMap[k]; !exists {
			return false
		}
	}
	return true
}

// recordAssemblyFirstSeenTime records the first seen time of this assembly.
func recordAssemblyFirstSeenTime(assembly *v1.Assembly) {
	glog.V(4).Infof("Receiving a new assembly %q", format.Assembly(assembly))
	assembly.Annotations[nodetypes.ConfigFirstSeenAnnotationKey] = nodetypes.NewTimestamp().GetString()
}

// updateAssemblyAnnotations returns an Annotation map containing the api annotation map plus
// locally managed annotations
func updateAssemblyAnnotations(existing, ref *v1.Assembly) {
	annotations := make(map[string]string, len(ref.Annotations)+len(localAnnotations))
	for k, v := range ref.Annotations {
		annotations[k] = v
	}
	for _, k := range localAnnotations {
		if v, ok := existing.Annotations[k]; ok {
			annotations[k] = v
		}
	}
	existing.Annotations = annotations
}

func assemblysDifferSemantically(existing, ref *v1.Assembly) bool {
	if reflect.DeepEqual(existing.Spec, ref.Spec) &&
		reflect.DeepEqual(existing.Labels, ref.Labels) &&
		reflect.DeepEqual(existing.DeletionTimestamp, ref.DeletionTimestamp) &&
		reflect.DeepEqual(existing.DeletionGracePeriodSeconds, ref.DeletionGracePeriodSeconds) &&
		isAnnotationMapEqual(existing.Annotations, ref.Annotations) {
		return false
	}
	return true
}

// checkAndUpdateAssembly updates existing, and:
//   * if ref makes a meaningful change, returns needUpdate=true
//   * if ref makes a meaningful change, and this change is graceful deletion, returns needGracefulDelete=true
//   * if ref makes no meaningful change, but changes the assembly status, returns needReconcile=true
//   * else return all false
//   Now, needUpdate, needGracefulDelete and needReconcile should never be both true
func checkAndUpdateAssembly(existing, ref *v1.Assembly) (needUpdate, needReconcile, needGracefulDelete bool) {

	// 1. this is a reconcile
	// TODO: it would be better to update the whole object and only preserve certain things
	//       like the source annotation or the UID (to ensure safety)
	if !assemblysDifferSemantically(existing, ref) {
		// this is not an update
		// Only check reconcile when it is not an update, because if the assembly is going to
		// be updated, an extra reconcile is unnecessary
		if !reflect.DeepEqual(existing.Status, ref.Status) {
			// Assembly with changed assembly status needs reconcile, because nodelet should
			// be the source of truth of assembly status.
			existing.Status = ref.Status
			needReconcile = true
		}
		return
	}

	// Overwrite the first-seen time with the existing one. This is our own
	// internal annotation, there is no need to update.
	ref.Annotations[nodetypes.ConfigFirstSeenAnnotationKey] = existing.Annotations[nodetypes.ConfigFirstSeenAnnotationKey]

	existing.Spec = ref.Spec
	existing.Labels = ref.Labels
	existing.DeletionTimestamp = ref.DeletionTimestamp
	existing.DeletionGracePeriodSeconds = ref.DeletionGracePeriodSeconds
	existing.Status = ref.Status
	updateAssemblyAnnotations(existing, ref)

	// 2. this is an graceful delete
	if ref.DeletionTimestamp != nil {
		needGracefulDelete = true
	} else {
		// 3. this is an update
		needUpdate = true
	}

	return
}

// Sync sends a copy of the current state through the update channel.
func (s *assemblyStorage) Sync() {
	s.updateLock.Lock()
	defer s.updateLock.Unlock()
	s.updates <- nodetypes.AssemblyUpdate{Assemblys: s.MergedState().([]*v1.Assembly), Op: nodetypes.SET, Source: nodetypes.AllSource}
}

// Object implements config.Accessor
func (s *assemblyStorage) MergedState() interface{} {
	s.assemblyLock.RLock()
	defer s.assemblyLock.RUnlock()
	assemblys := make([]*v1.Assembly, 0)
	for _, sourceAssemblys := range s.assemblys {
		for _, assemblyRef := range sourceAssemblys {
			assembly, err := api.Scheme.Copy(assemblyRef)
			if err != nil {
				glog.Errorf("unable to copy assembly: %v", err)
			}
			assemblys = append(assemblys, assembly.(*v1.Assembly))
		}
	}
	return assemblys
}

func copyAssemblys(sourceAssemblys []*v1.Assembly) []*v1.Assembly {
	assemblys := []*v1.Assembly{}
	for _, source := range sourceAssemblys {
		// Use a deep copy here just in case
		assembly, err := api.Scheme.Copy(source)
		if err != nil {
			glog.Errorf("unable to copy assembly: %v", err)
		}
		assemblys = append(assemblys, assembly.(*v1.Assembly))
	}
	return assemblys
}

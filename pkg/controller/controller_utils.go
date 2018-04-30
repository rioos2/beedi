// Copyright (c) 2018 Rio Advancement Inc.

package controller

import (
	"encoding/binary"
	"encoding/json"
	"fmt"
	"hash/fnv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
	"gitlab.com/rioos/beedi/pkg/api/v1/ref"
	"gitlab.com/rioos/beedi/pkg/api/validation"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	extensions "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	clientretry "gitlab.com/rioos/beedi/pkg/client/retry"
	hashutil "gitlab.com/rioos/beedi/pkg/util/hash"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/meta"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/clock"
	utilruntime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/strategicpatch"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	// "gitlab.com/rioos/beedi/rio.io/client-go/util/integer"
)

const (
	// If a watch drops a delete event for a assembly, it'll take this long
	// before a dormant controller waiting for those packets is woken up anyway. It is
	// specifically targeted at the case where some problem prevents an update
	// of expectations, without it the controller could stay asleep forever. This should
	// be set based on the expected latency of watch events.
	//
	// Currently a controller can service (create *and* observe the watch events for said
	// creation) about 10 assemblys a second, so it takes about 1 min to service
	// 500 assemblys. Just creation is limited to 20qps, and watching happens with ~10-30s
	// latency/assembly at the scale of 3000 assemblys over 100 nodes.
	ExpectationsTimeout = 5 * time.Minute
	// When batching pod creates, SlowStartInitialBatchSize is the size of the
	// inital batch.  The size of each successive batch is twice the size of
	// the previous batch.  For example, for a value of 1, batch sizes would be
	// 1, 2, 4, 8, ...  and for a value of 10, batch sizes would be
	// 10, 20, 40, 80, ...  Setting the value higher means that quota denials
	// will result in more doomed API calls and associated event spam.  Setting
	// the value lower will result in more API call round trip periods for
	// large batches.
	//
	// Given a number of pods to start "N":
	// The number of doomed calls per sync once quota is exceeded is given by:
	//      min(N,SlowStartInitialBatchSize)
	// The number of batches is given by:
	//      1+floor(log_2(ceil(N/SlowStartInitialBatchSize)))
	SlowStartInitialBatchSize = 1
)

var UpdateTaintBackoff = wait.Backoff{
	Steps:    5,
	Duration: 100 * time.Millisecond,
	Jitter:   1.0,
}

var (
	OriginKeyFunc  = cache.DeletionHandlingMetaOriginKeyFunc
	AccountKeyFunc = cache.DeletionHandlingMetaAccountKeyFunc
)

type ResyncPeriodFunc func() time.Duration

// Returns 0 for resyncPeriod in case resyncing is not needed.
func NoResyncPeriodFunc() time.Duration {
	return 0
}

// StaticResyncPeriodFunc returns the resync period specified
func StaticResyncPeriodFunc(resyncPeriod time.Duration) ResyncPeriodFunc {
	return func() time.Duration {
		return resyncPeriod
	}
}

// Expectations are a way for controllers to tell the controller manager what they expect. eg:
//	ControllerExpectations: {
//		controller1: expects  2 adds in 2 minutes
//		controller2: expects  2 dels in 2 minutes
//		controller3: expects -1 adds in 2 minutes => controller3's expectations have already been met
//	}
//
// Implementation:
//	ControlleeExpectation = pair of atomic counters to track controllee's creation/deletion
//	ControllerExpectationsStore = TTLStore + a ControlleeExpectation per controller
//
// * Once set expectations can only be lowered
// * A controller isn't synced till its expectations are either fulfilled, or expire
// * Controllers that don't set expectations will get woken up for every matching controllee

// ExpKeyFunc to parse out the key from a ControlleeExpectation
var ExpKeyFunc = func(obj interface{}) (string, error) {
	if e, ok := obj.(*ControlleeExpectations); ok {
		return e.key, nil
	}
	return "", fmt.Errorf("Could not find key for obj %#v", obj)
}

// ControllerExpectationsInterface is an interface that allows users to set and wait on expectations.
// Only abstracted out for testing.
// Warning: if using KeyFunc it is not safe to use a single ControllerExpectationsInterface with different
// types of controllers, because the keys might conflict across types.
type ControllerExpectationsInterface interface {
	GetExpectations(controllerKey string) (*ControlleeExpectations, bool, error)
	SatisfiedExpectations(controllerKey string) bool
	DeleteExpectations(controllerKey string)
	SetExpectations(controllerKey string, add, del int) error
	ExpectCreations(controllerKey string, adds int) error
	ExpectDeletions(controllerKey string, dels int) error
	CreationObserved(controllerKey string)
	DeletionObserved(controllerKey string)
	RaiseExpectations(controllerKey string, add, del int)
	LowerExpectations(controllerKey string, add, del int)
}

// ControllerExpectations is a cache mapping controllers to what they expect to see before being woken up for a sync.
type ControllerExpectations struct {
	cache.Store
}

// GetExpectations returns the ControlleeExpectations of the given controller.
func (r *ControllerExpectations) GetExpectations(controllerKey string) (*ControlleeExpectations, bool, error) {
	if exp, exists, err := r.GetByKey(controllerKey); err == nil && exists {
		return exp.(*ControlleeExpectations), true, nil
	} else {
		return nil, false, err
	}
}

// DeleteExpectations deletes the expectations of the given controller from the TTLStore.
func (r *ControllerExpectations) DeleteExpectations(controllerKey string) {
	if exp, exists, err := r.GetByKey(controllerKey); err == nil && exists {
		if err := r.Delete(exp); err != nil {
			glog.V(2).Infof("Error deleting expectations for controller %v: %v", controllerKey, err)
		}
	}
}

// SatisfiedExpectations returns true if the required adds/dels for the given controller have been observed.
// Add/del counts are established by the controller at sync time, and updated as controllees are observed by the controller
// manager.
func (r *ControllerExpectations) SatisfiedExpectations(controllerKey string) bool {
	if exp, exists, err := r.GetExpectations(controllerKey); exists {
		if exp.Fulfilled() {
			glog.V(4).Infof("Controller expectations fulfilled %#v", exp)
			return true
		} else if exp.isExpired() {
			glog.V(4).Infof("Controller expectations expired %#v", exp)
			return true
		} else {
			glog.V(4).Infof("Controller still waiting on expectations %#v", exp)
			return false
		}
	} else if err != nil {
		glog.V(2).Infof("Error encountered while checking expectations %#v, forcing sync", err)
	} else {
		// When a new controller is created, it doesn't have expectations.
		// When it doesn't see expected watch events for > TTL, the expectations expire.
		//	- In this case it wakes up, creates/deletes controllees, and sets expectations again.
		// When it has satisfied expectations and no controllees need to be created/destroyed > TTL, the expectations expire.
		//	- In this case it continues without setting expectations till it needs to create/delete controllees.
		glog.V(4).Infof("Controller %v either never recorded expectations, or the ttl expired.", controllerKey)
	}
	// Trigger a sync if we either encountered and error (which shouldn't happen since we're
	// getting from local store) or this controller hasn't established expectations.
	return true
}

// TODO: Extend ExpirationCache to support explicit expiration.
// TODO: Make this possible to disable in tests.
// TODO: Support injection of clock.
func (exp *ControlleeExpectations) isExpired() bool {
	return clock.RealClock{}.Since(exp.timestamp) > ExpectationsTimeout
}

// SetExpectations registers new expectations for the given controller. Forgets existing expectations.
func (r *ControllerExpectations) SetExpectations(controllerKey string, add, del int) error {
	exp := &ControlleeExpectations{add: int64(add), del: int64(del), key: controllerKey, timestamp: clock.RealClock{}.Now()}
	glog.V(4).Infof("Setting expectations %#v", exp)
	return r.Add(exp)
}

func (r *ControllerExpectations) ExpectCreations(controllerKey string, adds int) error {
	return r.SetExpectations(controllerKey, adds, 0)
}

func (r *ControllerExpectations) ExpectDeletions(controllerKey string, dels int) error {
	return r.SetExpectations(controllerKey, 0, dels)
}

// Decrements the expectation counts of the given controller.
func (r *ControllerExpectations) LowerExpectations(controllerKey string, add, del int) {
	if exp, exists, err := r.GetExpectations(controllerKey); err == nil && exists {
		exp.Add(int64(-add), int64(-del))
		// The expectations might've been modified since the update on the previous line.
		glog.V(4).Infof("Lowered expectations %#v", exp)
	}
}

// Increments the expectation counts of the given controller.
func (r *ControllerExpectations) RaiseExpectations(controllerKey string, add, del int) {
	if exp, exists, err := r.GetExpectations(controllerKey); err == nil && exists {
		exp.Add(int64(add), int64(del))
		// The expectations might've been modified since the update on the previous line.
		glog.V(4).Infof("Raised expectations %#v", exp)
	}
}

// CreationObserved atomically decrements the `add` expectation count of the given controller.
func (r *ControllerExpectations) CreationObserved(controllerKey string) {
	r.LowerExpectations(controllerKey, 1, 0)
}

// DeletionObserved atomically decrements the `del` expectation count of the given controller.
func (r *ControllerExpectations) DeletionObserved(controllerKey string) {
	r.LowerExpectations(controllerKey, 0, 1)
}

// Expectations are either fulfilled, or expire naturally.
type Expectations interface {
	Fulfilled() bool
}

// ControlleeExpectations track controllee creates/deletes.
type ControlleeExpectations struct {
	// Important: Since these two int64 fields are using sync/atomic, they have to be at the top of the struct due to a bug on 32-bit platforms
	// See: https://golang.org/pkg/sync/atomic/ for more information
	add       int64
	del       int64
	key       string
	timestamp time.Time
}

// Add increments the add and del counters.
func (e *ControlleeExpectations) Add(add, del int64) {
	atomic.AddInt64(&e.add, add)
	atomic.AddInt64(&e.del, del)
}

// Fulfilled returns true if this expectation has been fulfilled.
func (e *ControlleeExpectations) Fulfilled() bool {
	// TODO: think about why this line being atomic doesn't matter
	return atomic.LoadInt64(&e.add) <= 0 && atomic.LoadInt64(&e.del) <= 0
}

// GetExpectations returns the add and del expectations of the controllee.
func (e *ControlleeExpectations) GetExpectations() (int64, int64) {
	return atomic.LoadInt64(&e.add), atomic.LoadInt64(&e.del)
}

// NewControllerExpectations returns a store for ControllerExpectations.
func NewControllerExpectations() *ControllerExpectations {
	return &ControllerExpectations{cache.NewStore(ExpKeyFunc)}
}

// UIDSetKeyFunc to parse out the key from a UIDSet.
var UIDSetKeyFunc = func(obj interface{}) (string, error) {
	if u, ok := obj.(*UIDSet); ok {
		return u.key, nil
	}
	return "", fmt.Errorf("Could not find key for obj %#v", obj)
}

// UIDSet holds a key and a set of UIDs. Used by the
// UIDTrackingControllerExpectations to remember which UID it has seen/still
// waiting for.
type UIDSet struct {
	sets.String
	key string
}

// UIDTrackingControllerExpectations tracks the UID of the assemblys it deletes.
// This cache is needed over plain old expectations to safely handle graceful
// deletion. The desired behavior is to treat an update that sets the
// DeletionTimestamp on an object as a delete. To do so consistently, one needs
// to remember the expected deletes so they aren't double counted.
// TODO: Track creates as well (#22599)
type UIDTrackingControllerExpectations struct {
	ControllerExpectationsInterface
	// TODO: There is a much nicer way to do this that involves a single store,
	// a lock per entry, and a ControlleeExpectationsInterface type.
	uidStoreLock sync.Mutex
	// Store used for the UIDs associated with any expectation tracked via the
	// ControllerExpectationsInterface.
	uidStore cache.Store
}

// GetUIDs is a convenience method to avoid exposing the set of expected uids.
// The returned set is not thread safe, all modifications must be made holding
// the uidStoreLock.
func (u *UIDTrackingControllerExpectations) GetUIDs(controllerKey string) sets.String {
	if uid, exists, err := u.uidStore.GetByKey(controllerKey); err == nil && exists {
		return uid.(*UIDSet).String
	}
	return nil
}

// ExpectDeletions records expectations for the given deleteKeys, against the given controller.
func (u *UIDTrackingControllerExpectations) ExpectDeletions(rcKey string, deletedKeys []string) error {
	u.uidStoreLock.Lock()
	defer u.uidStoreLock.Unlock()

	if existing := u.GetUIDs(rcKey); existing != nil && existing.Len() != 0 {
		glog.Errorf("Clobbering existing delete keys: %+v", existing)
	}
	expectedUIDs := sets.NewString()
	for _, k := range deletedKeys {
		expectedUIDs.Insert(k)
	}
	glog.V(4).Infof("Controller %v waiting on deletions for: %+v", rcKey, deletedKeys)
	if err := u.uidStore.Add(&UIDSet{expectedUIDs, rcKey}); err != nil {
		return err
	}
	return u.ControllerExpectationsInterface.ExpectDeletions(rcKey, expectedUIDs.Len())
}

// DeletionObserved records the given deleteKey as a deletion, for the given rc.
func (u *UIDTrackingControllerExpectations) DeletionObserved(rcKey, deleteKey string) {
	u.uidStoreLock.Lock()
	defer u.uidStoreLock.Unlock()

	uids := u.GetUIDs(rcKey)
	if uids != nil && uids.Has(deleteKey) {
		glog.V(4).Infof("Controller %v received delete for assembly %v", rcKey, deleteKey)
		u.ControllerExpectationsInterface.DeletionObserved(rcKey)
		uids.Delete(deleteKey)
	}
}

// DeleteExpectations deletes the UID set and invokes DeleteExpectations on the
// underlying ControllerExpectationsInterface.
func (u *UIDTrackingControllerExpectations) DeleteExpectations(rcKey string) {
	u.uidStoreLock.Lock()
	defer u.uidStoreLock.Unlock()

	u.ControllerExpectationsInterface.DeleteExpectations(rcKey)
	if uidExp, exists, err := u.uidStore.GetByKey(rcKey); err == nil && exists {
		if err := u.uidStore.Delete(uidExp); err != nil {
			glog.V(2).Infof("Error deleting uid expectations for controller %v: %v", rcKey, err)
		}
	}
}

// NewUIDTrackingControllerExpectations returns a wrapper around
// ControllerExpectations that is aware of deleteKeys.
func NewUIDTrackingControllerExpectations(ce ControllerExpectationsInterface) *UIDTrackingControllerExpectations {
	return &UIDTrackingControllerExpectations{ControllerExpectationsInterface: ce, uidStore: cache.NewStore(UIDSetKeyFunc)}
}

// Reasons for assembly events
const (
	// FailedCreateAssemblyReason is added in an event and in a replica set condition
	// when a assembly for a replica set is failed to be created.
	FailedCreateAssemblyReason = "FailedCreate"
	// SuccessfulCreateAssemblyReason is added in an event when a assembly for a replica set
	// is successfully created.
	SuccessfulCreateAssemblyReason = "SuccessfulCreate"
	// FailedDeleteAssemblyReason is added in an event and in a replica set condition
	// when a assembly for a replica set is failed to be deleted.
	FailedDeleteAssemblyReason = "FailedDelete"
	// SuccessfulDeleteAssemblyReason is added in an event when a assembly for a replica set
	// is successfully deleted.
	SuccessfulDeleteAssemblyReason = "SuccessfulDelete"
)

// RSControlInterface is an interface that knows how to add or delete
// ReplicaSets, as well as increment or decrement them. It is used
// by the deployment controller to ease testing of actions that it takes.
type RSControlInterface interface {
	PatchReplicaSet(namespace, name string, data []byte) error
}

// RealRSControl is the default implementation of RSControllerInterface.
type RealRSControl struct {
	AranClient clientset.Interface
	Recorder   record.EventRecorder
}

var _ RSControlInterface = &RealRSControl{}

func (r RealRSControl) PatchReplicaSet(namespace, name string, data []byte) error {
	_, err := r.AranClient.Extensions().ReplicaSets(namespace).Patch(name, types.StrategicMergePatchType, data)
	return err
}

// TODO: merge the controller revision interface in controller_history.go with this one
// ControllerRevisionControlInterface is an interface that knows how to patch
// ControllerRevisions, as well as increment or decrement them. It is used
// by the daemonset controller to ease testing of actions that it takes.
type ControllerRevisionControlInterface interface {
	PatchControllerRevision(namespace, name string, data []byte) error
}

// RealControllerRevisionControl is the default implementation of ControllerRevisionControlInterface.
type RealControllerRevisionControl struct {
	AranClient clientset.Interface
}

var _ ControllerRevisionControlInterface = &RealControllerRevisionControl{}

func (r RealControllerRevisionControl) PatchControllerRevision(namespace, name string, data []byte) error {
	return nil
}

// AssemblyControlInterface is an interface that knows how to add or delete assemblys
// created as an interface to allow testing.
type AssemblyControlInterface interface {
	// CreateAssemblys creates new assemblys according to the spec.
	CreateAssemblys(namespace string, template *v1.AssemblyTemplateSpec, object runtime.Object) error
	// CreateAssemblysOnNode creates a new assembly according to the spec on the specified node,
	// and sets the ControllerRef.
	CreateAssemblysOnNode(nodeName, namespace string, template *v1.AssemblyTemplateSpec, object runtime.Object, controllerRef *metav1.OwnerReference) error
	// CreateAssemblysWithControllerRef creates new assemblys according to the spec, and sets object as the assembly's controller.
	CreateAssemblysWithControllerRef(namespace string, template *v1.AssemblyTemplateSpec, object runtime.Object, controllerRef *metav1.OwnerReference) error
	// DeleteAssembly deletes the assembly identified by assemblyID.
	DeleteAssembly(namespace string, assemblyID string, object runtime.Object) error
	// PatchAssembly patches the assembly.
	PatchAssembly(namespace, name string, data []byte) error
}

// RealAssemblyControl is the default implementation of AssemblyControlInterface.
type RealAssemblyControl struct {
	AranClient clientset.Interface
	Recorder   record.EventRecorder
}

var _ AssemblyControlInterface = &RealAssemblyControl{}

func getAssemblysLabelSet(template *v1.AssemblyTemplateSpec) labels.Set {
	desiredLabels := make(labels.Set)
	for k, v := range template.Labels {
		desiredLabels[k] = v
	}
	return desiredLabels
}

func getAssemblysFinalizers(template *v1.AssemblyTemplateSpec) []string {
	desiredFinalizers := make([]string, len(template.Finalizers))
	copy(desiredFinalizers, template.Finalizers)
	return desiredFinalizers
}

func getAssemblysAnnotationSet(template *v1.AssemblyTemplateSpec, object runtime.Object) (labels.Set, error) {
	desiredAnnotations := make(labels.Set)
	for k, v := range template.Annotations {
		desiredAnnotations[k] = v
	}
	createdByRef, err := ref.GetReference(api.Scheme, object)
	if err != nil {
		return desiredAnnotations, fmt.Errorf("unable to get controller reference: %v", err)
	}

	// TODO: this code was not safe previously - as soon as new code came along that switched to v2, old clients
	//   would be broken upon reading it. This is explicitly hardcoded to v1 to guarantee predictable deployment.
	//   We need to consistently handle this case of annotation versioning.
	codec := api.Codecs.LegacyCodec(schema.GroupVersion{Group: v1.GroupName, Version: "v1"})

	createdByRefJson, err := runtime.Encode(codec, &v1.SerializedReference{
		Reference: *createdByRef,
	})
	if err != nil {
		return desiredAnnotations, fmt.Errorf("unable to serialize controller reference: %v", err)
	}
	desiredAnnotations[v1.CreatedByAnnotation] = string(createdByRefJson)
	return desiredAnnotations, nil
}

func getAssemblysPrefix(controllerName string) string {
	// use the dash (if the name isn't too long) to make the assembly name a bit prettier
	prefix := fmt.Sprintf("%s-", controllerName)
	if len(validation.ValidateAssemblyName(prefix, true)) != 0 {
		prefix = controllerName
	}
	return prefix
}

func validateControllerRef(controllerRef *metav1.OwnerReference) error {
	if controllerRef == nil {
		return fmt.Errorf("controllerRef is nil")
	}
	if len(controllerRef.APIVersion) == 0 {
		return fmt.Errorf("controllerRef has empty APIVersion")
	}
	if len(controllerRef.Kind) == 0 {
		return fmt.Errorf("controllerRef has empty Kind")
	}
	if controllerRef.Controller == nil || *controllerRef.Controller != true {
		return fmt.Errorf("controllerRef.Controller is not set to true")
	}
	if controllerRef.BlockOwnerDeletion == nil || *controllerRef.BlockOwnerDeletion != true {
		return fmt.Errorf("controllerRef.BlockOwnerDeletion is not set")
	}
	return nil
}

func (r RealAssemblyControl) CreateAssemblys(namespace string, template *v1.AssemblyTemplateSpec, object runtime.Object) error {
	return r.createAssemblys("", namespace, template, object, nil)
}

func (r RealAssemblyControl) CreateAssemblysWithControllerRef(namespace string, template *v1.AssemblyTemplateSpec, controllerObject runtime.Object, controllerRef *metav1.OwnerReference) error {
	if err := validateControllerRef(controllerRef); err != nil {
		return err
	}
	return r.createAssemblys("", namespace, template, controllerObject, controllerRef)
}

func (r RealAssemblyControl) CreateAssemblysOnNode(nodeName, namespace string, template *v1.AssemblyTemplateSpec, object runtime.Object, controllerRef *metav1.OwnerReference) error {
	if err := validateControllerRef(controllerRef); err != nil {
		return err
	}
	return r.createAssemblys(nodeName, namespace, template, object, controllerRef)
}

func (r RealAssemblyControl) PatchAssembly(namespace, name string, data []byte) error {
	_, err := r.AranClient.Core().Assemblys().Patch(name, types.StrategicMergePatchType, data)
	return err
}

func GetAssemblyFromTemplate(template *v1.AssemblyTemplateSpec, parentObject runtime.Object, controllerRef *metav1.OwnerReference) (*v1.Assembly, error) {
	desiredLabels := getAssemblysLabelSet(template)
	desiredFinalizers := getAssemblysFinalizers(template)
	desiredAnnotations, err := getAssemblysAnnotationSet(template, parentObject)
	if err != nil {
		return nil, err
	}
	accessor, err := meta.Accessor(parentObject)
	if err != nil {
		return nil, fmt.Errorf("parentObject does not have ObjectMeta, %v", err)
	}
	prefix := getAssemblysPrefix(accessor.GetName())

	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Labels:       desiredLabels,
			Annotations:  desiredAnnotations,
			GenerateName: prefix,
			Finalizers:   desiredFinalizers,
		},
	}
	if controllerRef != nil {
		assembly.OwnerReferences = append(assembly.OwnerReferences, *controllerRef)
	}
	// clone, err := api.Scheme.DeepCopy(&template.Spec)
	// if err != nil {
	// 	return nil, err
	// }
	// TODO: have to change based on AssemblyTemplateSpec
	// assembly.Spec = clone.(v1.AssemblySpec)
	return assembly, nil
}

func (r RealAssemblyControl) createAssemblys(nodeName, namespace string, template *v1.AssemblyTemplateSpec, object runtime.Object, controllerRef *metav1.OwnerReference) error {
	assembly, err := GetAssemblyFromTemplate(template, object, controllerRef)
	if err != nil {
		return err
	}
	if len(nodeName) != 0 {
		assembly.Metadata[v1.RioosAssemblyNode] = nodeName
	}
	if labels.Set(assembly.Labels).AsSelectorPreValidated().Empty() {
		return fmt.Errorf("unable to create assemblys, no labels")
	}
	if newAssembly, err := r.AranClient.Core().Assemblys().Create(assembly); err != nil {
		r.Recorder.Eventf(object, v1.EventTypeWarning, FailedCreateAssemblyReason, "Error creating: %v", err)
		return fmt.Errorf("unable to create assemblys: %v", err)
	} else {
		accessor, err := meta.Accessor(object)
		if err != nil {
			glog.Errorf("parentObject does not have ObjectMeta, %v", err)
			return nil
		}
		glog.V(4).Infof("Controller %v created assembly %v", accessor.GetName(), newAssembly.Name)
		r.Recorder.Eventf(object, v1.EventTypeNormal, SuccessfulCreateAssemblyReason, "Created assembly: %v", newAssembly.Name)
	}
	return nil
}

func (r RealAssemblyControl) DeleteAssembly(namespace string, assemblyID string, object runtime.Object) error {
	accessor, err := meta.Accessor(object)
	if err != nil {
		return fmt.Errorf("object does not have ObjectMeta, %v", err)
	}
	glog.V(2).Infof("Controller %v deleting assembly %v/%v", accessor.GetName(), namespace, assemblyID)
	if err := r.AranClient.Core().Assemblys().Delete(assemblyID, nil); err != nil {
		r.Recorder.Eventf(object, v1.EventTypeWarning, FailedDeleteAssemblyReason, "Error deleting: %v", err)
		return fmt.Errorf("unable to delete assemblys: %v", err)
	} else {
		r.Recorder.Eventf(object, v1.EventTypeNormal, SuccessfulDeleteAssemblyReason, "Deleted assembly: %v", assemblyID)
	}
	return nil
}

type FakeAssemblyControl struct {
	sync.Mutex
	Templates          []v1.AssemblyTemplateSpec
	ControllerRefs     []metav1.OwnerReference
	DeleteAssemblyName []string
	Patches            [][]byte
	Err                error
}

var _ AssemblyControlInterface = &FakeAssemblyControl{}

func (f *FakeAssemblyControl) PatchAssembly(namespace, name string, data []byte) error {
	f.Lock()
	defer f.Unlock()
	f.Patches = append(f.Patches, data)
	if f.Err != nil {
		return f.Err
	}
	return nil
}

func (f *FakeAssemblyControl) CreateAssemblys(namespace string, spec *v1.AssemblyTemplateSpec, object runtime.Object) error {
	f.Lock()
	defer f.Unlock()
	f.Templates = append(f.Templates, *spec)
	if f.Err != nil {
		return f.Err
	}
	return nil
}

func (f *FakeAssemblyControl) CreateAssemblysWithControllerRef(namespace string, spec *v1.AssemblyTemplateSpec, object runtime.Object, controllerRef *metav1.OwnerReference) error {
	f.Lock()
	defer f.Unlock()
	f.Templates = append(f.Templates, *spec)
	f.ControllerRefs = append(f.ControllerRefs, *controllerRef)
	if f.Err != nil {
		return f.Err
	}
	return nil
}

func (f *FakeAssemblyControl) CreateAssemblysOnNode(nodeName, namespace string, template *v1.AssemblyTemplateSpec, object runtime.Object, controllerRef *metav1.OwnerReference) error {
	f.Lock()
	defer f.Unlock()
	f.Templates = append(f.Templates, *template)
	f.ControllerRefs = append(f.ControllerRefs, *controllerRef)
	if f.Err != nil {
		return f.Err
	}
	return nil
}

func (f *FakeAssemblyControl) DeleteAssembly(namespace string, assemblyID string, object runtime.Object) error {
	f.Lock()
	defer f.Unlock()
	f.DeleteAssemblyName = append(f.DeleteAssemblyName, assemblyID)
	if f.Err != nil {
		return f.Err
	}
	return nil
}

func (f *FakeAssemblyControl) Clear() {
	f.Lock()
	defer f.Unlock()
	f.DeleteAssemblyName = []string{}
	f.Templates = []v1.AssemblyTemplateSpec{}
	f.ControllerRefs = []metav1.OwnerReference{}
	f.Patches = [][]byte{}
}

// ByLogging allows custom sorting of assemblys so the best one can be picked for getting its logs.
type ByLogging []*v1.Assembly

func (s ByLogging) Len() int      { return len(s) }
func (s ByLogging) Swap(i, j int) { s[i], s[j] = s[j], s[i] }

func (s ByLogging) Less(i, j int) bool {
	// 1. assigned < unassigned
	if s[i].NodeName() != s[j].NodeName() && (len(s[i].NodeName()) == 0 || len(s[j].NodeName()) == 0) {
		return len(s[i].NodeName()) > 0
	}
	// 2. AssemblyRunning < AssemblyUnknown < AssemblyPending
	m := map[v1.AssemblyPhase]int{v1.AssemblyRunning: 0, v1.AssemblyUnknown: 1, v1.AssemblyPending: 2}
	if m[s[i].Status.Phase] != m[s[j].Status.Phase] {
		return m[s[i].Status.Phase] < m[s[j].Status.Phase]
	}
	// 3. ready < not ready
	if s[i].IsAssemblyReady() != s[j].IsAssemblyReady() {
		return s[i].IsAssemblyReady()
	}
	// TODO: take availability into account when we push minReadySeconds information from deployment into assemblys,
	//       see https://github.com/rioos/rioos/issues/22065
	// 4. Been ready for more time < less time < empty time
	if s[i].IsAssemblyReady() && s[j].IsAssemblyReady() && !assemblyReadyTime(s[i]).Equal(assemblyReadyTime(s[j])) {
		return afterOrZero(assemblyReadyTime(s[j]), assemblyReadyTime(s[i]))
	}
	// 5. Assemblys with containers with higher restart counts < lower restart counts
	if maxContainerRestarts(s[i]) != maxContainerRestarts(s[j]) {
		return maxContainerRestarts(s[i]) > maxContainerRestarts(s[j])
	}
	// 6. older assemblys < newer assemblys < empty timestamp assemblys
	if !s[i].CreationTimestamp.Equal(s[j].CreationTimestamp) {
		return afterOrZero(s[j].CreationTimestamp, s[i].CreationTimestamp)
	}
	return false
}

// ActiveAssemblys type allows custom sorting of assemblys so a controller can pick the best ones to delete.
type ActiveAssemblys []*v1.Assembly

func (s ActiveAssemblys) Len() int      { return len(s) }
func (s ActiveAssemblys) Swap(i, j int) { s[i], s[j] = s[j], s[i] }

func (s ActiveAssemblys) Less(i, j int) bool {
	// 1. Unassigned < assigned
	// If only one of the assemblys is unassigned, the unassigned one is smaller
	if s[i].NodeName() != s[j].NodeName() && (len(s[i].NodeName()) == 0 || len(s[j].NodeName()) == 0) {
		return len(s[i].NodeName()) == 0
	}
	// 2. AssemblyPending < AssemblyUnknown < AssemblyRunning
	m := map[v1.AssemblyPhase]int{v1.AssemblyPending: 0, v1.AssemblyUnknown: 1, v1.AssemblyRunning: 2}
	if m[s[i].Status.Phase] != m[s[j].Status.Phase] {
		return m[s[i].Status.Phase] < m[s[j].Status.Phase]
	}
	// 3. Not ready < ready
	// If only one of the assemblys is not ready, the not ready one is smaller
	if s[i].IsAssemblyReady() != s[j].IsAssemblyReady() {
		return !s[i].IsAssemblyReady()
	}
	// TODO: take availability into account when we push minReadySeconds information from deployment into assemblys,
	//       see https://github.com/rioos/rioos/issues/22065
	// 4. Been ready for empty time < less time < more time
	// If both assemblys are ready, the latest ready one is smaller
	if s[i].IsAssemblyReady() && s[j].IsAssemblyReady() && !assemblyReadyTime(s[i]).Equal(assemblyReadyTime(s[j])) {
		return afterOrZero(assemblyReadyTime(s[i]), assemblyReadyTime(s[j]))
	}
	// 5. Assemblys with containers with higher restart counts < lower restart counts
	if maxContainerRestarts(s[i]) != maxContainerRestarts(s[j]) {
		return maxContainerRestarts(s[i]) > maxContainerRestarts(s[j])
	}
	// 6. Empty creation time assemblys < newer assemblys < older assemblys
	if !s[i].CreationTimestamp.Equal(s[j].CreationTimestamp) {
		return afterOrZero(s[i].CreationTimestamp, s[j].CreationTimestamp)
	}
	return false
}

// afterOrZero checks if time t1 is after time t2; if one of them
// is zero, the zero time is seen as after non-zero time.
func afterOrZero(t1, t2 metav1.Time) bool {
	if t1.Time.IsZero() || t2.Time.IsZero() {
		return t1.Time.IsZero()
	}
	return t1.After(t2.Time)
}

func assemblyReadyTime(assembly *v1.Assembly) metav1.Time {
	if assembly.IsAssemblyReady() {
		for _, c := range assembly.Status.Conditions {
			// we only care about assembly ready conditions
			if c.ConditionType == v1.AssemblyReady && c.Status == v1.ConditionTrue {
				// TODO: have to convert string to timestamp
				return metav1.Time{} // c.LastTransitionTime
			}
		}
	}
	return metav1.Time{}
}

func maxContainerRestarts(assembly *v1.Assembly) int {
	maxRestarts := 0
	// for _, c := range assembly.Status.ContainerStatuses {
	// 	maxRestarts = integer.IntMax(maxRestarts, int(c.RestartCount))
	// }
	return maxRestarts
}

// FilterActiveAssemblys returns assemblys that have not terminated.
func FilterActiveAssemblys(assemblys []*v1.Assembly) []*v1.Assembly {
	var result []*v1.Assembly
	for _, p := range assemblys {
		if IsAssemblyActive(p) {
			result = append(result, p)
		} else {
			glog.V(4).Infof("Ignoring inactive assembly %v/%v in state %v, deletion time %v",
				p.Namespace, p.Name, p.Status.Phase, p.DeletionTimestamp)
		}
	}
	return result
}

// IsAssemblyActive in the sence state inprogress (state between success and failure)
func IsAssemblyActive(p *v1.Assembly) bool {
	return v1.AssemblyRunning != p.Status.Phase &&
		v1.AssemblyFailed != p.Status.Phase &&
		p.DeletionTimestamp == nil
}

// FilterActiveReplicaSets returns replica sets that have (or at least ought to have) assemblys.
func FilterActiveReplicaSets(replicaSets []*extensions.ReplicaSet) []*extensions.ReplicaSet {
	activeFilter := func(rs *extensions.ReplicaSet) bool {
		return rs != nil && *(rs.Spec.Replicas) > 0
	}
	return FilterReplicaSets(replicaSets, activeFilter)
}

type filterRS func(rs *extensions.ReplicaSet) bool

// FilterReplicaSets returns replica sets that are filtered by filterFn (all returned ones should match filterFn).
func FilterReplicaSets(RSes []*extensions.ReplicaSet, filterFn filterRS) []*extensions.ReplicaSet {
	var filtered []*extensions.ReplicaSet
	for i := range RSes {
		if filterFn(RSes[i]) {
			filtered = append(filtered, RSes[i])
		}
	}
	return filtered
}

// AssemblyKey returns a key unique to the given assembly within a cluster.
// It's used so we consistently use the same key scheme in this module.
// It does exactly what cache.MetaOriginKeyFunc would have done
// except there's not possibility for error since we know the exact type.
func AssemblyKey(assembly *v1.Assembly) string {
	return fmt.Sprintf("%v/%v", assembly.Namespace, assembly.Name)
}

// ControllersByCreationTimestamp sorts a list of ReplicationControllers by creation timestamp, using their names as a tie breaker.
type ControllersByCreationTimestamp []*v1.ReplicationController

func (o ControllersByCreationTimestamp) Len() int      { return len(o) }
func (o ControllersByCreationTimestamp) Swap(i, j int) { o[i], o[j] = o[j], o[i] }
func (o ControllersByCreationTimestamp) Less(i, j int) bool {
	if o[i].CreationTimestamp.Equal(o[j].CreationTimestamp) {
		return o[i].Name < o[j].Name
	}
	return o[i].CreationTimestamp.Before(o[j].CreationTimestamp)
}

// ReplicaSetsByCreationTimestamp sorts a list of ReplicaSet by creation timestamp, using their names as a tie breaker.
type ReplicaSetsByCreationTimestamp []*extensions.ReplicaSet

func (o ReplicaSetsByCreationTimestamp) Len() int      { return len(o) }
func (o ReplicaSetsByCreationTimestamp) Swap(i, j int) { o[i], o[j] = o[j], o[i] }
func (o ReplicaSetsByCreationTimestamp) Less(i, j int) bool {
	if o[i].CreationTimestamp.Equal(o[j].CreationTimestamp) {
		return o[i].Name < o[j].Name
	}
	return o[i].CreationTimestamp.Before(o[j].CreationTimestamp)
}

// ReplicaSetsBySizeOlder sorts a list of ReplicaSet by size in descending order, using their creation timestamp or name as a tie breaker.
// By using the creation timestamp, this sorts from old to new replica sets.
type ReplicaSetsBySizeOlder []*extensions.ReplicaSet

func (o ReplicaSetsBySizeOlder) Len() int      { return len(o) }
func (o ReplicaSetsBySizeOlder) Swap(i, j int) { o[i], o[j] = o[j], o[i] }
func (o ReplicaSetsBySizeOlder) Less(i, j int) bool {
	if *(o[i].Spec.Replicas) == *(o[j].Spec.Replicas) {
		return ReplicaSetsByCreationTimestamp(o).Less(i, j)
	}
	return *(o[i].Spec.Replicas) > *(o[j].Spec.Replicas)
}

// ReplicaSetsBySizeNewer sorts a list of ReplicaSet by size in descending order, using their creation timestamp or name as a tie breaker.
// By using the creation timestamp, this sorts from new to old replica sets.
type ReplicaSetsBySizeNewer []*extensions.ReplicaSet

func (o ReplicaSetsBySizeNewer) Len() int      { return len(o) }
func (o ReplicaSetsBySizeNewer) Swap(i, j int) { o[i], o[j] = o[j], o[i] }
func (o ReplicaSetsBySizeNewer) Less(i, j int) bool {
	if *(o[i].Spec.Replicas) == *(o[j].Spec.Replicas) {
		return ReplicaSetsByCreationTimestamp(o).Less(j, i)
	}
	return *(o[i].Spec.Replicas) > *(o[j].Spec.Replicas)
}

func AddOrUpdateTaintOnNode(c clientset.Interface, nodeName string, taint *v1.Taint) error {
	firstTry := true
	return clientretry.RetryOnConflict(UpdateTaintBackoff, func() error {
		var err error
		var oldNode *v1.Node
		// First we try getting node from the API server cache, as it's cheaper. If it fails
		// we get it from etcd to be sure to have fresh data.
		if firstTry {
			oldNode, err = c.Core().Nodes().Get(nodeName, metav1.GetOptions{ResourceVersion: "0"})
			firstTry = false
		} else {
			oldNode, err = c.Core().Nodes().Get(nodeName, metav1.GetOptions{})
		}
		if err != nil {
			return err
		}
		newNode, ok, err := v1helper.AddOrUpdateTaint(oldNode, taint)
		if err != nil {
			return fmt.Errorf("Failed to update taint annotation!")
		}
		if !ok {
			return nil
		}
		return PatchNodeTaints(c, nodeName, oldNode, newNode)
	})
}

// RemoveTaintOffNode is for cleaning up taints temporarily added to node,
// won't fail if target taint doesn't exist or has been removed.
// If passed a node it'll check if there's anything to be done, if taint is not present it won't issue
// any API calls.
func RemoveTaintOffNode(c clientset.Interface, nodeName string, taint *v1.Taint, node *v1.Node) error {
	// Short circuit for limiting amount of API calls.
	if node != nil {
		match := false
		for i := range node.Spec.Taints {
			if node.Spec.Taints[i].MatchTaint(taint) {
				match = true
				break
			}
		}
		if !match {
			return nil
		}
	}
	firstTry := true
	return clientretry.RetryOnConflict(UpdateTaintBackoff, func() error {
		var err error
		var oldNode *v1.Node
		// First we try getting node from the API server cache, as it's cheaper. If it fails
		// we get it from etcd to be sure to have fresh data.
		if firstTry {
			oldNode, err = c.Core().Nodes().Get(nodeName, metav1.GetOptions{ResourceVersion: "0"})
			firstTry = false
		} else {
			oldNode, err = c.Core().Nodes().Get(nodeName, metav1.GetOptions{})
		}
		if err != nil {
			return err
		}
		newNode, ok, err := v1helper.RemoveTaint(oldNode, taint)
		if err != nil {
			return fmt.Errorf("Failed to update taint annotation!")
		}
		if !ok {
			return nil
		}
		return PatchNodeTaints(c, nodeName, oldNode, newNode)
	})
}

// PatchNodeTaints patches node's taints.
func PatchNodeTaints(c clientset.Interface, nodeName string, oldNode *v1.Node, newNode *v1.Node) error {
	oldData, err := json.Marshal(oldNode)
	if err != nil {
		return fmt.Errorf("failed to marshal old node %#v for node %q: %v", oldNode, nodeName, err)
	}

	newTaints := newNode.Spec.Taints
	objCopy, err := api.Scheme.DeepCopy(oldNode)
	if err != nil {
		return fmt.Errorf("failed to copy node object %#v: %v", oldNode, err)
	}
	newNode, ok := (objCopy).(*v1.Node)
	if !ok {
		return fmt.Errorf("failed to cast copy onto node object %#v: %v", newNode, err)
	}
	newNode.Spec.Taints = newTaints
	newData, err := json.Marshal(newNode)
	if err != nil {
		return fmt.Errorf("failed to marshal new node %#v for node %q: %v", newNode, nodeName, err)
	}

	patchBytes, err := strategicpatch.CreateTwoWayMergePatch(oldData, newData, v1.Node{})
	if err != nil {
		return fmt.Errorf("failed to create patch for node %q: %v", nodeName, err)
	}

	_, err = c.Core().Nodes().Patch(string(nodeName), types.StrategicMergePatchType, patchBytes)
	return err
}

// WaitForCacheSync is a wrapper around cache.WaitForCacheSync that generates log messages
// indicating that the controller identified by controllerName is waiting for syncs, followed by
// either a successful or failed sync.
func WaitForCacheSync(controllerName string, stopCh <-chan struct{}, cacheSyncs ...cache.InformerSynced) bool {
	glog.Infof("Waiting for caches to sync for %s controller", controllerName)

	if !cache.WaitForCacheSync(stopCh, cacheSyncs...) {

		utilruntime.HandleError(fmt.Errorf("Unable to sync caches for %s controller", controllerName))
		return false
	}

	glog.Infof("Caches are synced for %s controller", controllerName)
	return true
}

// WaitForCacheSyncMap is a wrapper around cache.WaitForCacheSyncMap that generates log messages
// indicating that the controller identified by controllerName is waiting for syncs with specific name, followed by
// either a successful or failed sync.
func WaitForCacheSyncMap(controllerName string, stopCh <-chan struct{}, cacheSyncs cache.InformerSyncedMap) bool {
	glog.Infof("Waiting for caches to sync for (%s) controller", controllerName)
	if cacheSyncs == nil {
		glog.Infof("Nothing to wait for sync for (%s) controller", controllerName)
		return true
	}
	if !cache.WaitForCacheSyncMap(controllerName, stopCh, cacheSyncs) {

		utilruntime.HandleError(fmt.Errorf("Unable to sync caches for %s controller", controllerName))
		return false
	}

	glog.Infof(pp.Colorfy(fmt.Sprintf("Caches are synced for (%s) controller", controllerName), "cyan", "", "bold"))
	return true
}

// ComputeHash returns a hash value calculated from assembly template and a collisionCount to avoid hash collision
func ComputeHash(template *v1.AssemblyTemplateSpec, collisionCount *int64) uint32 {
	assemblyTemplateSpecHasher := fnv.New32a()
	hashutil.DeepHashObject(assemblyTemplateSpecHasher, *template)

	// Add collisionCount in the hash if it exists.
	if collisionCount != nil {
		collisionCountBytes := make([]byte, 8)
		binary.LittleEndian.PutUint64(collisionCountBytes, uint64(*collisionCount))
		assemblyTemplateSpecHasher.Write(collisionCountBytes)
	}

	return assemblyTemplateSpecHasher.Sum32()
}

func Assembly() *clientv1.Assembly {
	BlockOwnerDeletion := true
	assembly := &clientv1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			OwnerReferences: []metav1.OwnerReference{{
				APIVersion:         "v1",
				BlockOwnerDeletion: &BlockOwnerDeletion,
				Kind:               "AssemblyFactory",
				Name:               "",
				UID:                "",
			},
			},
			Annotations: map[string]string{"rioos.sh/assembly": ""},
			Labels:      map[string]string{"group": "development"},
		},
		Spec: &clientv1.AssemblySpec{
			Volumes: []clientv1.Volume{clientv1.Volume{}},
		},
		Status: &clientv1.AssemblyStatus{
			Conditions: []clientv1.AssemblyCondition{},
			Phase:      clientv1.AssemblyPending,
		},
	}
	return assembly
}

func Service() *clientv1.Service {
	BlockOwnerDeletion := true
	service := &clientv1.Service{
		ObjectMeta: metav1.ObjectMeta{
			OwnerReferences: []metav1.OwnerReference{{
				APIVersion:         "v1",
				BlockOwnerDeletion: &BlockOwnerDeletion,
				Kind:               "Service",
				Name:               "",
				UID:                "",
			},
			},
			Annotations: map[string]string{"rioos.sh/service": ""},
			Labels:      map[string]string{"group": "service", "key2": "value2"},
		},
		Metadata: map[string]string{},
		Spec: clientv1.ServiceSpec{
			Names:          map[string]string{},
			ExternalNames:  map[string]string{},
			LoadBalancerIP: "",
			Type:           "",
		},
		Status: clientv1.ServiceStatus{
			Conditions: []clientv1.ServiceCondition{},
			Phase:      clientv1.ServiceInitialized,
		},
	}
	return service
}

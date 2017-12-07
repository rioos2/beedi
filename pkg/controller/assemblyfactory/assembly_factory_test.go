/*
 Copyright (c) 2017 RioCorp Inc.
*/

// If you make changes to this file, you should also make the corresponding change in ReplicationController.

package assemblyfactory

import (
	"errors"
	"fmt"
	"math/rand"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	extensions "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	apiequality "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/equality"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	utiltesting "gitlab.com/rioos/beedi/rio.io/client-go/util/testing"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/api/testapi"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	fakeclientset "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	"gitlab.com/rioos/beedi/pkg/securitycontext"
)

func testNewAssemblyFactoryControllerFromClient(client clientset.Interface, stopCh chan struct{}, burstReplicas int) (*AssemblyFactoryController, informers.SharedInformerFactory) {
	informers := informers.NewSharedInformerFactory(client, controller.NoResyncPeriodFunc())

	ret := NewAssemblyFactoryController(
		informers.Core().V1beta1().AssemblyFactorys(),
		informers.Core().V1().Assemblys(),
		client,
		burstReplicas,
	)

	ret.assemblyListerSynced = alwaysReady
	ret.rsListerSynced = alwaysReady

	return ret, informers
}

func filterInformerActions(actions []core.Action) []core.Action {
	ret := []core.Action{}
	for _, action := range actions {
		if len(action.GetNamespace()) == 0 &&
			(action.Matches("list", "assemblys") ||
				action.Matches("list", "replicasets") ||
				action.Matches("watch", "assemblys") ||
				action.Matches("watch", "replicasets")) {
			continue
		}
		ret = append(ret, action)
	}

	return ret
}

func skipListerFunc(verb string, url url.URL) bool {
	if verb != "GET" {
		return false
	}
	if strings.HasSuffix(url.Path, "/assemblys") || strings.Contains(url.Path, "/replicasets") {
		return true
	}
	return false
}

var alwaysReady = func() bool { return true }

func getKey(rs *v1.AssemblyFactory, t *testing.T) string {
	if key, err := controller.KeyFunc(rs); err != nil {
		t.Errorf("Unexpected error getting key for AssemblyFactory %v: %v", rs.Name, err)
		return ""
	} else {
		return key
	}
}

func newAssemblyFactory(replicas int, selectorMap map[string]string) *v1.AssemblyFactory {
	rs := &v1.AssemblyFactory{
		TypeMeta: metav1.TypeMeta{APIVersion: api.Registry.GroupOrDie(v1.GroupName).GroupVersion.String()},
		ObjectMeta: metav1.ObjectMeta{
			UID:             uuid.NewUUID(),
			Name:            "foobar",
			Namespace:       metav1.NamespaceDefault,
			ResourceVersion: "18",
		},
		Spec: v1.AssemblyFactorySpec{
			Replicas: func() *int32 { i := int32(replicas); return &i }(),
			Selector: &metav1.LabelSelector{MatchLabels: selectorMap},
			Template: v1.AssemblyTemplateSpec{
				ObjectMeta: metav1.ObjectMeta{
					Labels: map[string]string{
						"name": "foo",
						"type": "production",
					},
				},
				Spec: v1.AssemblySpec{
					Containers: []v1.Container{
						{
							Image: "foo/bar",
							TerminationMessagePath: v1.TerminationMessagePathDefault,
							ImagePullPolicy:        v1.PullIfNotPresent,
							SecurityContext:        securitycontext.ValidSecurityContextWithContainerDefaults(),
						},
					},
					RestartPolicy: v1.RestartPolicyAlways,
					DNSPolicy:     v1.DNSDefault,
					NodeSelector: map[string]string{
						"baz": "blah",
					},
				},
			},
		},
	}
	return rs
}

// create a assembly with the given phase for the given rs (same selectors and namespace)
func newAssembly(name string, rs *v1.AssemblyFactory, status v1.AssemblyPhase, lastTransitionTime *metav1.Time, properlyOwned bool) *v1.Assembly {
	var conditions []v1.AssemblyCondition
	if status == v1.AssemblyRunning {
		condition := v1.AssemblyCondition{Type: v1.AssemblyReady, Status: v1.ConditionTrue}
		if lastTransitionTime != nil {
			condition.LastTransitionTime = *lastTransitionTime
		}
		conditions = append(conditions, condition)
	}
	var controllerReference metav1.OwnerReference
	if properlyOwned {
		var trueVar = true
		controllerReference = metav1.OwnerReference{UID: rs.UID, APIVersion: "v1beta1", Kind: "AssemblyFactory", Name: rs.Name, Controller: &trueVar}
	}
	return &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:            name,
			Namespace:       rs.Namespace,
			Labels:          rs.Spec.Selector.MatchLabels,
			OwnerReferences: []metav1.OwnerReference{controllerReference},
		},
		Status: v1.AssemblyStatus{Phase: status, Conditions: conditions},
	}
}

// create count assemblys with the given phase for the given AssemblyFactory (same selectors and namespace), and add them to the store.
func newAssemblyList(store cache.Store, count int, status v1.AssemblyPhase, labelMap map[string]string, rs *v1.AssemblyFactory, name string) *v1.AssemblyList {
	assemblys := []v1.Assembly{}
	var trueVar = true
	controllerReference := metav1.OwnerReference{UID: rs.UID, APIVersion: "v1beta1", Kind: "AssemblyFactory", Name: rs.Name, Controller: &trueVar}
	for i := 0; i < count; i++ {
		assembly := newAssembly(fmt.Sprintf("%s%d", name, i), rs, status, nil, false)
		assembly.ObjectMeta.Labels = labelMap
		assembly.OwnerReferences = []metav1.OwnerReference{controllerReference}
		if store != nil {
			store.Add(assembly)
		}
		assemblys = append(assemblys, *assembly)
	}
	return &v1.AssemblyList{
		Items: assemblys,
	}
}

// processSync initiates a sync via processNextWorkItem() to test behavior that
// depends on both functions (such as re-queueing on sync error).
func processSync(rsc *AssemblyFactoryController, key string) error {
	// Save old syncHandler and replace with one that captures the error.
	oldSyncHandler := rsc.syncHandler
	defer func() {
		rsc.syncHandler = oldSyncHandler
	}()
	var syncErr error
	rsc.syncHandler = func(key string) error {
		syncErr = oldSyncHandler(key)
		return syncErr
	}
	rsc.queue.Add(key)
	rsc.processNextWorkItem()
	return syncErr
}

func validateSyncAssemblyFactory(t *testing.T, fakeAssemblyControl *controller.FakeAssemblyControl, expectedCreates, expectedDeletes, expectedPatches int) {
	if e, a := expectedCreates, len(fakeAssemblyControl.Templates); e != a {
		t.Errorf("Unexpected number of creates.  Expected %d, saw %d\n", e, a)
	}
	if e, a := expectedDeletes, len(fakeAssemblyControl.DeleteAssemblyName); e != a {
		t.Errorf("Unexpected number of deletes.  Expected %d, saw %d\n", e, a)
	}
	if e, a := expectedPatches, len(fakeAssemblyControl.Patches); e != a {
		t.Errorf("Unexpected number of patches.  Expected %d, saw %d\n", e, a)
	}
}

func replicaSetResourceName() string {
	return "replicasets"
}

type serverResponse struct {
	statusCode int
	obj        interface{}
}

func TestSyncAssemblyFactoryDoesNothing(t *testing.T) {
	client := clientset.NewForConfigOrDie(&restclient.Config{Host: "", ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	fakeAssemblyControl := controller.FakeAssemblyControl{}
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	// 2 running assemblys, a controller with 2 replicas, sync is a no-op
	labelMap := map[string]string{"foo": "bar"}
	rsSpec := newAssemblyFactory(2, labelMap)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rsSpec)
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 2, v1.AssemblyRunning, labelMap, rsSpec, "assembly")

	manager.assemblyControl = &fakeAssemblyControl
	manager.syncAssemblyFactory(getKey(rsSpec, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 0, 0)
}

func TestSyncAssemblyFactoryDeletes(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rsSpec := newAssemblyFactory(1, labelMap)
	client := fake.NewSimpleClientset(rsSpec)
	fakeAssemblyControl := controller.FakeAssemblyControl{}
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)
	manager.assemblyControl = &fakeAssemblyControl

	// 2 running assemblys and a controller with 1 replica, one assembly delete expected
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rsSpec)
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 2, v1.AssemblyRunning, labelMap, rsSpec, "assembly")

	manager.syncAssemblyFactory(getKey(rsSpec, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 1, 0)
}

func TestDeleteFinalStateUnknown(t *testing.T) {
	client := clientset.NewForConfigOrDie(&restclient.Config{Host: "", ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	fakeAssemblyControl := controller.FakeAssemblyControl{}
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)
	manager.assemblyControl = &fakeAssemblyControl

	received := make(chan string)
	manager.syncHandler = func(key string) error {
		received <- key
		return nil
	}

	// The DeletedFinalStateUnknown object should cause the AssemblyFactory manager to insert
	// the controller matching the selectors of the deleted assembly into the work queue.
	labelMap := map[string]string{"foo": "bar"}
	rsSpec := newAssemblyFactory(1, labelMap)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rsSpec)
	assemblys := newAssemblyList(nil, 1, v1.AssemblyRunning, labelMap, rsSpec, "assembly")
	manager.deleteAssembly(cache.DeletedFinalStateUnknown{Key: "foo", Obj: &assemblys.Items[0]})

	go manager.worker()

	expected := getKey(rsSpec, t)
	select {
	case key := <-received:
		if key != expected {
			t.Errorf("Unexpected sync all for AssemblyFactory %v, expected %v", key, expected)
		}
	case <-time.After(wait.ForeverTestTimeout):
		t.Errorf("Processing DeleteFinalStateUnknown took longer than expected")
	}
}

func TestSyncAssemblyFactoryCreates(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	client := fake.NewSimpleClientset(rs)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	// A controller with 2 replicas and no active assemblys in the store.
	// Inactive assemblys should be ignored. 2 creates expected.
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	failedAssembly := newAssembly("failed-assembly", rs, v1.AssemblyFailed, nil, true)
	deletedAssembly := newAssembly("deleted-assembly", rs, v1.AssemblyRunning, nil, true)
	deletedAssembly.DeletionTimestamp = &metav1.Time{Time: time.Now()}
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(failedAssembly)
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(deletedAssembly)

	fakeAssemblyControl := controller.FakeAssemblyControl{}
	manager.assemblyControl = &fakeAssemblyControl
	manager.syncAssemblyFactory(getKey(rs, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 2, 0, 0)
}

func TestStatusUpdatesWithoutReplicasChange(t *testing.T) {
	// Setup a fake server to listen for requests, and run the AssemblyFactory controller in steady state
	fakeHandler := utiltesting.FakeHandler{
		StatusCode:    200,
		ResponseBody:  "{}",
		SkipRequestFn: skipListerFunc,
	}
	testServer := httptest.NewServer(&fakeHandler)
	defer testServer.Close()
	client := clientset.NewForConfigOrDie(&restclient.Config{Host: testServer.URL, ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	// Steady state for the AssemblyFactory, no Status.Replicas updates expected
	activeAssemblys := 5
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(activeAssemblys, labelMap)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	rs.Status = v1.AssemblyFactoryStatus{Replicas: int32(activeAssemblys), ReadyReplicas: int32(activeAssemblys), AvailableReplicas: int32(activeAssemblys)}
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), activeAssemblys, v1.AssemblyRunning, labelMap, rs, "assembly")

	fakeAssemblyControl := controller.FakeAssemblyControl{}
	manager.assemblyControl = &fakeAssemblyControl
	manager.syncAssemblyFactory(getKey(rs, t))

	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 0, 0)
	if fakeHandler.RequestReceived != nil {
		t.Errorf("Unexpected update when assemblys and AssemblyFactorys are in a steady state")
	}

	// This response body is just so we don't err out decoding the http response, all
	// we care about is the request body sent below.
	response := runtime.EncodeOrDie(testapi.Extensions.Codec(), &v1.AssemblyFactory{})
	fakeHandler.SetResponseBody(response)

	rs.Generation = rs.Generation + 1
	manager.syncAssemblyFactory(getKey(rs, t))

	// rs.Status.ObservedGeneration = rs.Generation
	updatedRc := runtime.EncodeOrDie(testapi.Extensions.Codec(), rs)
	fakeHandler.ValidateRequest(t, testapi.Extensions.ResourcePath(replicaSetResourceName(), rs.Namespace, rs.Name)+"/status", "PUT", &updatedRc)
}

func TestControllerUpdateReplicas(t *testing.T) {
	// This is a happy server just to record the PUT request we expect for status.Replicas
	fakeHandler := utiltesting.FakeHandler{
		StatusCode:    200,
		ResponseBody:  "{}",
		SkipRequestFn: skipListerFunc,
	}
	testServer := httptest.NewServer(&fakeHandler)
	defer testServer.Close()

	client := clientset.NewForConfigOrDie(&restclient.Config{Host: testServer.URL, ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	// Insufficient number of assemblys in the system, and Status.Replicas is wrong;
	// Status.Replica should update to match number of assemblys in system, 1 new assembly should be created.
	labelMap := map[string]string{"foo": "bar"}
	extraLabelMap := map[string]string{"foo": "bar", "extraKey": "extraValue"}
	rs := newAssemblyFactory(5, labelMap)
	rs.Spec.Template.Labels = extraLabelMap
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	rs.Status = v1.AssemblyFactoryStatus{Replicas: 2, FullyLabeledReplicas: 6, ReadyReplicas: 2, AvailableReplicas: 2, ObservedGeneration: 0}
	rs.Generation = 1
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 2, v1.AssemblyRunning, labelMap, rs, "assembly")
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 2, v1.AssemblyRunning, extraLabelMap, rs, "assemblyWithExtraLabel")

	// This response body is just so we don't err out decoding the http response
	response := runtime.EncodeOrDie(testapi.Extensions.Codec(), &v1.AssemblyFactory{})
	fakeHandler.SetResponseBody(response)

	fakeAssemblyControl := controller.FakeAssemblyControl{}
	manager.assemblyControl = &fakeAssemblyControl

	manager.syncAssemblyFactory(getKey(rs, t))

	// 1. Status.Replicas should go up from 2->4 even though we created 5-4=1 assembly.
	// 2. Status.FullyLabeledReplicas should equal to the number of assemblys that
	// has the extra labels, i.e., 2.
	// 3. Every update to the status should include the Generation of the spec.
	rs.Status = v1.AssemblyFactoryStatus{Replicas: 4, FullyLabeledReplicas: 2, ReadyReplicas: 4, AvailableReplicas: 4, ObservedGeneration: 1}

	decRc := runtime.EncodeOrDie(testapi.Extensions.Codec(), rs)
	fakeHandler.ValidateRequest(t, testapi.Extensions.ResourcePath(replicaSetResourceName(), rs.Namespace, rs.Name)+"/status", "PUT", &decRc)
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 1, 0, 0)
}

func TestSyncAssemblyFactoryDormancy(t *testing.T) {
	// Setup a test server so we can lie about the current state of assemblys
	fakeHandler := utiltesting.FakeHandler{
		StatusCode:    200,
		ResponseBody:  "{}",
		SkipRequestFn: skipListerFunc,
		T:             t,
	}
	testServer := httptest.NewServer(&fakeHandler)
	defer testServer.Close()
	client := clientset.NewForConfigOrDie(&restclient.Config{Host: testServer.URL, ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})

	fakeAssemblyControl := controller.FakeAssemblyControl{}
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	manager.assemblyControl = &fakeAssemblyControl

	labelMap := map[string]string{"foo": "bar"}
	rsSpec := newAssemblyFactory(2, labelMap)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rsSpec)
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 1, v1.AssemblyRunning, labelMap, rsSpec, "assembly")

	// Creates a replica and sets expectations
	rsSpec.Status.Replicas = 1
	rsSpec.Status.ReadyReplicas = 1
	rsSpec.Status.AvailableReplicas = 1
	manager.syncAssemblyFactory(getKey(rsSpec, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 1, 0, 0)

	// Expectations prevents replicas but not an update on status
	rsSpec.Status.Replicas = 0
	rsSpec.Status.ReadyReplicas = 0
	rsSpec.Status.AvailableReplicas = 0
	fakeAssemblyControl.Clear()
	manager.syncAssemblyFactory(getKey(rsSpec, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 0, 0)

	// Get the key for the controller
	rsKey, err := controller.KeyFunc(rsSpec)
	if err != nil {
		t.Errorf("Couldn't get key for object %#v: %v", rsSpec, err)
	}

	// Lowering expectations should lead to a sync that creates a replica, however the
	// fakeAssemblyControl error will prevent this, leaving expectations at 0, 0
	manager.expectations.CreationObserved(rsKey)
	rsSpec.Status.Replicas = 1
	rsSpec.Status.ReadyReplicas = 1
	rsSpec.Status.AvailableReplicas = 1
	fakeAssemblyControl.Clear()
	fakeAssemblyControl.Err = fmt.Errorf("Fake Error")

	manager.syncAssemblyFactory(getKey(rsSpec, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 1, 0, 0)

	// This replica should not need a Lowering of expectations, since the previous create failed
	fakeAssemblyControl.Clear()
	fakeAssemblyControl.Err = nil
	manager.syncAssemblyFactory(getKey(rsSpec, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 1, 0, 0)

	// 2 PUT for the AssemblyFactory status during dormancy window.
	// Note that the assembly creates go through assembly control so they're not recorded.
	fakeHandler.ValidateRequestCount(t, 2)
}

func TestAssemblyControllerLookup(t *testing.T) {
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(clientset.NewForConfigOrDie(&restclient.Config{Host: "", ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}}), stopCh, BurstReplicas)
	testCases := []struct {
		inRSs     []*v1.AssemblyFactory
		assembly       *v1.Assembly
		outRSName string
	}{
		// assemblys without labels don't match any AssemblyFactorys
		{
			inRSs: []*v1.AssemblyFactory{
				{ObjectMeta: metav1.ObjectMeta{Name: "basic"}}},
			assembly:       &v1.Assembly{ObjectMeta: metav1.ObjectMeta{Name: "foo1", Namespace: metav1.NamespaceAll}},
			outRSName: "",
		},
		// Matching labels, not namespace
		{
			inRSs: []*v1.AssemblyFactory{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "foo"},
					Spec: v1.AssemblyFactorySpec{
						Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"foo": "bar"}},
					},
				},
			},
			assembly: &v1.Assembly{
				ObjectMeta: metav1.ObjectMeta{
					Name: "foo2", Namespace: "ns", Labels: map[string]string{"foo": "bar"}}},
			outRSName: "",
		},
		// Matching ns and labels returns the key to the AssemblyFactory, not the AssemblyFactory name
		{
			inRSs: []*v1.AssemblyFactory{
				{
					ObjectMeta: metav1.ObjectMeta{Name: "bar", Namespace: "ns"},
					Spec: v1.AssemblyFactorySpec{
						Selector: &metav1.LabelSelector{MatchLabels: map[string]string{"foo": "bar"}},
					},
				},
			},
			assembly: &v1.Assembly{
				ObjectMeta: metav1.ObjectMeta{
					Name: "foo3", Namespace: "ns", Labels: map[string]string{"foo": "bar"}}},
			outRSName: "bar",
		},
	}
	for _, c := range testCases {
		for _, r := range c.inRSs {
			informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(r)
		}
		if rss := manager.getAssemblyAssemblyFactorys(c.assembly); rss != nil {
			if len(rss) != 1 {
				t.Errorf("len(rss) = %v, want %v", len(rss), 1)
				continue
			}
			rs := rss[0]
			if c.outRSName != rs.Name {
				t.Errorf("Got replica set %+v expected %+v", rs.Name, c.outRSName)
			}
		} else if c.outRSName != "" {
			t.Errorf("Expected a replica set %v assembly %v, found none", c.outRSName, c.assembly.Name)
		}
	}
}

type FakeWatcher struct {
	w *watch.FakeWatcher
	*fake.Clientset
}

func TestWatchControllers(t *testing.T) {
	fakeWatch := watch.NewFake()
	client := fake.NewSimpleClientset()
	client.PrependWatchReactor("replicasets", core.DefaultWatchReactor(fakeWatch, nil))
	stopCh := make(chan struct{})
	defer close(stopCh)
	informers := informers.NewSharedInformerFactory(client, controller.NoResyncPeriodFunc())
	manager := NewAssemblyFactoryController(
		informers.Core().V1beta1().AssemblyFactorys(),
		informers.Core().V1().Assemblys(),
		client,
		BurstReplicas,
	)
	informers.Start(stopCh)

	var testRSSpec v1.AssemblyFactory
	received := make(chan string)

	// The update sent through the fakeWatcher should make its way into the workqueue,
	// and eventually into the syncHandler. The handler validates the received controller
	// and closes the received channel to indicate that the test can finish.
	manager.syncHandler = func(key string) error {
		obj, exists, err := informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().GetByKey(key)
		if !exists || err != nil {
			t.Errorf("Expected to find replica set under key %v", key)
		}
		rsSpec := *obj.(*v1.AssemblyFactory)
		if !apiequality.Semantic.DeepDerivative(rsSpec, testRSSpec) {
			t.Errorf("Expected %#v, but got %#v", testRSSpec, rsSpec)
		}
		close(received)
		return nil
	}
	// Start only the AssemblyFactory watcher and the workqueue, send a watch event,
	// and make sure it hits the sync method.
	go wait.Until(manager.worker, 10*time.Millisecond, stopCh)

	testRSSpec.Name = "foo"
	fakeWatch.Add(&testRSSpec)

	select {
	case <-received:
	case <-time.After(wait.ForeverTestTimeout):
		t.Errorf("unexpected timeout from result channel")
	}
}

func TestWatchAssemblys(t *testing.T) {
	client := fake.NewSimpleClientset()

	fakeWatch := watch.NewFake()
	client.PrependWatchReactor("assemblys", core.DefaultWatchReactor(fakeWatch, nil))

	stopCh := make(chan struct{})
	defer close(stopCh)

	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	// Put one AssemblyFactory into the shared informer
	labelMap := map[string]string{"foo": "bar"}
	testRSSpec := newAssemblyFactory(1, labelMap)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(testRSSpec)

	received := make(chan string)
	// The assembly update sent through the fakeWatcher should figure out the managing AssemblyFactory and
	// send it into the syncHandler.
	manager.syncHandler = func(key string) error {
		namespace, name, err := cache.SplitMetaNamespaceKey(key)
		if err != nil {
			t.Errorf("Error splitting key: %v", err)
		}
		rsSpec, err := manager.rsLister.AssemblyFactorys(namespace).Get(name)
		if err != nil {
			t.Errorf("Expected to find replica set under key %v: %v", key, err)
		}
		if !apiequality.Semantic.DeepDerivative(rsSpec, testRSSpec) {
			t.Errorf("\nExpected %#v,\nbut got %#v", testRSSpec, rsSpec)
		}
		close(received)
		return nil
	}

	// Start only the assembly watcher and the workqueue, send a watch event,
	// and make sure it hits the sync method for the right AssemblyFactory.
	go informers.Core().V1().Assemblys().Informer().Run(stopCh)
	go manager.Run(1, stopCh)

	assemblys := newAssemblyList(nil, 1, v1.AssemblyRunning, labelMap, testRSSpec, "assembly")
	testAssembly := assemblys.Items[0]
	testAssembly.Status.Phase = v1.AssemblyFailed
	fakeWatch.Add(&testAssembly)

	select {
	case <-received:
	case <-time.After(wait.ForeverTestTimeout):
		t.Errorf("unexpected timeout from result channel")
	}
}

func TestUpdateAssemblys(t *testing.T) {
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(fake.NewSimpleClientset(), stopCh, BurstReplicas)

	received := make(chan string)

	manager.syncHandler = func(key string) error {
		namespace, name, err := cache.SplitMetaNamespaceKey(key)
		if err != nil {
			t.Errorf("Error splitting key: %v", err)
		}
		rsSpec, err := manager.rsLister.AssemblyFactorys(namespace).Get(name)
		if err != nil {
			t.Errorf("Expected to find replica set under key %v: %v", key, err)
		}
		received <- rsSpec.Name
		return nil
	}

	go wait.Until(manager.worker, 10*time.Millisecond, stopCh)

	// Put 2 AssemblyFactorys and one assembly into the informers
	labelMap1 := map[string]string{"foo": "bar"}
	testRSSpec1 := newAssemblyFactory(1, labelMap1)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(testRSSpec1)
	testRSSpec2 := *testRSSpec1
	labelMap2 := map[string]string{"bar": "foo"}
	testRSSpec2.Spec.Selector = &metav1.LabelSelector{MatchLabels: labelMap2}
	testRSSpec2.Name = "barfoo"
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(&testRSSpec2)

	isController := true
	controllerRef1 := metav1.OwnerReference{UID: testRSSpec1.UID, APIVersion: "v1", Kind: "AssemblyFactory", Name: testRSSpec1.Name, Controller: &isController}
	controllerRef2 := metav1.OwnerReference{UID: testRSSpec2.UID, APIVersion: "v1", Kind: "AssemblyFactory", Name: testRSSpec2.Name, Controller: &isController}

	// case 1: Assembly with a ControllerRef
	assembly1 := newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 1, v1.AssemblyRunning, labelMap1, testRSSpec1, "assembly").Items[0]
	assembly1.OwnerReferences = []metav1.OwnerReference{controllerRef1}
	assembly1.ResourceVersion = "1"
	assembly2 := assembly1
	assembly2.Labels = labelMap2
	assembly2.ResourceVersion = "2"
	manager.updateAssembly(&assembly1, &assembly2)
	expected := sets.NewString(testRSSpec1.Name)
	for _, name := range expected.List() {
		t.Logf("Expecting update for %+v", name)
		select {
		case got := <-received:
			if !expected.Has(got) {
				t.Errorf("Expected keys %#v got %v", expected, got)
			}
		case <-time.After(wait.ForeverTestTimeout):
			t.Errorf("Expected update notifications for replica sets")
		}
	}

	// case 2: Remove ControllerRef (orphan). Expect to sync label-matching RS.
	assembly1 = newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 1, v1.AssemblyRunning, labelMap1, testRSSpec1, "assembly").Items[0]
	assembly1.ResourceVersion = "1"
	assembly1.Labels = labelMap2
	assembly1.OwnerReferences = []metav1.OwnerReference{controllerRef2}
	assembly2 = assembly1
	assembly2.OwnerReferences = nil
	assembly2.ResourceVersion = "2"
	manager.updateAssembly(&assembly1, &assembly2)
	expected = sets.NewString(testRSSpec2.Name)
	for _, name := range expected.List() {
		t.Logf("Expecting update for %+v", name)
		select {
		case got := <-received:
			if !expected.Has(got) {
				t.Errorf("Expected keys %#v got %v", expected, got)
			}
		case <-time.After(wait.ForeverTestTimeout):
			t.Errorf("Expected update notifications for replica sets")
		}
	}

	// case 2: Remove ControllerRef (orphan). Expect to sync both former owner and
	// any label-matching RS.
	assembly1 = newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 1, v1.AssemblyRunning, labelMap1, testRSSpec1, "assembly").Items[0]
	assembly1.ResourceVersion = "1"
	assembly1.Labels = labelMap2
	assembly1.OwnerReferences = []metav1.OwnerReference{controllerRef1}
	assembly2 = assembly1
	assembly2.OwnerReferences = nil
	assembly2.ResourceVersion = "2"
	manager.updateAssembly(&assembly1, &assembly2)
	expected = sets.NewString(testRSSpec1.Name, testRSSpec2.Name)
	for _, name := range expected.List() {
		t.Logf("Expecting update for %+v", name)
		select {
		case got := <-received:
			if !expected.Has(got) {
				t.Errorf("Expected keys %#v got %v", expected, got)
			}
		case <-time.After(wait.ForeverTestTimeout):
			t.Errorf("Expected update notifications for replica sets")
		}
	}

	// case 4: Keep ControllerRef, change labels. Expect to sync owning RS.
	assembly1 = newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 1, v1.AssemblyRunning, labelMap1, testRSSpec1, "assembly").Items[0]
	assembly1.ResourceVersion = "1"
	assembly1.Labels = labelMap1
	assembly1.OwnerReferences = []metav1.OwnerReference{controllerRef2}
	assembly2 = assembly1
	assembly2.Labels = labelMap2
	assembly2.ResourceVersion = "2"
	manager.updateAssembly(&assembly1, &assembly2)
	expected = sets.NewString(testRSSpec2.Name)
	for _, name := range expected.List() {
		t.Logf("Expecting update for %+v", name)
		select {
		case got := <-received:
			if !expected.Has(got) {
				t.Errorf("Expected keys %#v got %v", expected, got)
			}
		case <-time.After(wait.ForeverTestTimeout):
			t.Errorf("Expected update notifications for replica sets")
		}
	}
}

func TestControllerUpdateRequeue(t *testing.T) {
	// This server should force a requeue of the controller because it fails to update status.Replicas.
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(1, labelMap)
	client := fake.NewSimpleClientset(rs)
	client.PrependReactor("update", "replicasets",
		func(action core.Action) (bool, runtime.Object, error) {
			if action.GetSubresource() != "status" {
				return false, nil, nil
			}
			return true, nil, errors.New("failed to update status")
		})
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	rs.Status = v1.AssemblyFactoryStatus{Replicas: 2}
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 1, v1.AssemblyRunning, labelMap, rs, "assembly")

	fakeAssemblyControl := controller.FakeAssemblyControl{}
	manager.assemblyControl = &fakeAssemblyControl

	// Enqueue once. Then process it. Disable rate-limiting for this.
	manager.queue = workqueue.NewRateLimitingQueue(workqueue.NewMaxOfRateLimiter())
	manager.enqueueAssemblyFactory(rs)
	manager.processNextWorkItem()
	// It should have been requeued.
	if got, want := manager.queue.Len(), 1; got != want {
		t.Errorf("queue.Len() = %v, want %v", got, want)
	}
}

func TestControllerUpdateStatusWithFailure(t *testing.T) {
	rs := newAssemblyFactory(1, map[string]string{"foo": "bar"})
	fakeClient := &fake.Clientset{}
	fakeClient.AddReactor("get", "replicasets", func(action core.Action) (bool, runtime.Object, error) { return true, rs, nil })
	fakeClient.AddReactor("*", "*", func(action core.Action) (bool, runtime.Object, error) {
		return true, &v1.AssemblyFactory{}, fmt.Errorf("Fake error")
	})
	fakeRSClient := fakeClient.Core().AssemblyFactorys("default")
	numReplicas := int32(10)
	newStatus := v1.AssemblyFactoryStatus{Replicas: numReplicas}
	updateAssemblyFactoryStatus(fakeRSClient, rs, newStatus)
	updates, gets := 0, 0
	for _, a := range fakeClient.Actions() {
		if a.GetResource().Resource != "replicasets" {
			t.Errorf("Unexpected action %+v", a)
			continue
		}

		switch action := a.(type) {
		case core.GetAction:
			gets++
			// Make sure the get is for the right AssemblyFactory even though the update failed.
			if action.GetName() != rs.Name {
				t.Errorf("Expected get for AssemblyFactory %v, got %+v instead", rs.Name, action.GetName())
			}
		case core.UpdateAction:
			updates++
			// Confirm that the update has the right status.Replicas even though the Get
			// returned a AssemblyFactory with replicas=1.
			if c, ok := action.GetObject().(*v1.AssemblyFactory); !ok {
				t.Errorf("Expected a AssemblyFactory as the argument to update, got %T", c)
			} else if c.Status.Replicas != numReplicas {
				t.Errorf("Expected update for AssemblyFactory to contain replicas %v, got %v instead",
					numReplicas, c.Status.Replicas)
			}
		default:
			t.Errorf("Unexpected action %+v", a)
			break
		}
	}
	if gets != 1 || updates != 2 {
		t.Errorf("Expected 1 get and 2 updates, got %d gets %d updates", gets, updates)
	}
}

// TODO: This test is too hairy for a unittest. It should be moved to an E2E suite.
func doTestControllerBurstReplicas(t *testing.T, burstReplicas, numReplicas int) {
	labelMap := map[string]string{"foo": "bar"}
	rsSpec := newAssemblyFactory(numReplicas, labelMap)
	client := fake.NewSimpleClientset(rsSpec)
	fakeAssemblyControl := controller.FakeAssemblyControl{}
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, burstReplicas)
	manager.assemblyControl = &fakeAssemblyControl

	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rsSpec)

	expectedAssemblys := int32(0)
	assemblys := newAssemblyList(nil, numReplicas, v1.AssemblyPending, labelMap, rsSpec, "assembly")

	rsKey, err := controller.KeyFunc(rsSpec)
	if err != nil {
		t.Errorf("Couldn't get key for object %#v: %v", rsSpec, err)
	}

	// Size up the controller, then size it down, and confirm the expected create/delete pattern
	for _, replicas := range []int32{int32(numReplicas), 0} {

		*(rsSpec.Spec.Replicas) = replicas
		informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rsSpec)

		for i := 0; i < numReplicas; i += burstReplicas {
			manager.syncAssemblyFactory(getKey(rsSpec, t))

			// The store accrues active assemblys. It's also used by the AssemblyFactory to determine how many
			// replicas to create.
			activeAssemblys := int32(len(informers.Core().V1().Assemblys().Informer().GetIndexer().List()))
			if replicas != 0 {
				// This is the number of assemblys currently "in flight". They were created by the
				// AssemblyFactory controller above, which then puts the AssemblyFactory to sleep till
				// all of them have been observed.
				expectedAssemblys = replicas - activeAssemblys
				if expectedAssemblys > int32(burstReplicas) {
					expectedAssemblys = int32(burstReplicas)
				}
				// This validates the AssemblyFactory manager sync actually created assemblys
				validateSyncAssemblyFactory(t, &fakeAssemblyControl, int(expectedAssemblys), 0, 0)

				// This simulates the watch events for all but 1 of the expected assemblys.
				// None of these should wake the controller because it has expectations==BurstReplicas.
				for i := int32(0); i < expectedAssemblys-1; i++ {
					informers.Core().V1().Assemblys().Informer().GetIndexer().Add(&assemblys.Items[i])
					manager.addAssembly(&assemblys.Items[i])
				}

				assemblyExp, exists, err := manager.expectations.GetExpectations(rsKey)
				if !exists || err != nil {
					t.Fatalf("Did not find expectations for rs.")
				}
				if add, _ := assemblyExp.GetExpectations(); add != 1 {
					t.Fatalf("Expectations are wrong %v", assemblyExp)
				}
			} else {
				expectedAssemblys = (replicas - activeAssemblys) * -1
				if expectedAssemblys > int32(burstReplicas) {
					expectedAssemblys = int32(burstReplicas)
				}
				validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, int(expectedAssemblys), 0)

				// To accurately simulate a watch we must delete the exact assemblys
				// the rs is waiting for.
				expectedDels := manager.expectations.GetUIDs(getKey(rsSpec, t))
				assemblysToDelete := []*v1.Assembly{}
				isController := true
				for _, key := range expectedDels.List() {
					nsName := strings.Split(key, "/")
					assemblysToDelete = append(assemblysToDelete, &v1.Assembly{
						ObjectMeta: metav1.ObjectMeta{
							Name:      nsName[1],
							Namespace: nsName[0],
							Labels:    rsSpec.Spec.Selector.MatchLabels,
							OwnerReferences: []metav1.OwnerReference{
								{UID: rsSpec.UID, APIVersion: "v1", Kind: "AssemblyFactory", Name: rsSpec.Name, Controller: &isController},
							},
						},
					})
				}
				// Don't delete all assemblys because we confirm that the last assembly
				// has exactly one expectation at the end, to verify that we
				// don't double delete.
				for i := range assemblysToDelete[1:] {
					informers.Core().V1().Assemblys().Informer().GetIndexer().Delete(assemblysToDelete[i])
					manager.deleteAssembly(assemblysToDelete[i])
				}
				assemblyExp, exists, err := manager.expectations.GetExpectations(rsKey)
				if !exists || err != nil {
					t.Fatalf("Did not find expectations for AssemblyFactory.")
				}
				if _, del := assemblyExp.GetExpectations(); del != 1 {
					t.Fatalf("Expectations are wrong %v", assemblyExp)
				}
			}

			// Check that the AssemblyFactory didn't take any action for all the above assemblys
			fakeAssemblyControl.Clear()
			manager.syncAssemblyFactory(getKey(rsSpec, t))
			validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 0, 0)

			// Create/Delete the last assembly
			// The last add assembly will decrease the expectation of the AssemblyFactory to 0,
			// which will cause it to create/delete the remaining replicas up to burstReplicas.
			if replicas != 0 {
				informers.Core().V1().Assemblys().Informer().GetIndexer().Add(&assemblys.Items[expectedAssemblys-1])
				manager.addAssembly(&assemblys.Items[expectedAssemblys-1])
			} else {
				expectedDel := manager.expectations.GetUIDs(getKey(rsSpec, t))
				if expectedDel.Len() != 1 {
					t.Fatalf("Waiting on unexpected number of deletes.")
				}
				nsName := strings.Split(expectedDel.List()[0], "/")
				isController := true
				lastAssembly := &v1.Assembly{
					ObjectMeta: metav1.ObjectMeta{
						Name:      nsName[1],
						Namespace: nsName[0],
						Labels:    rsSpec.Spec.Selector.MatchLabels,
						OwnerReferences: []metav1.OwnerReference{
							{UID: rsSpec.UID, APIVersion: "v1", Kind: "AssemblyFactory", Name: rsSpec.Name, Controller: &isController},
						},
					},
				}
				informers.Core().V1().Assemblys().Informer().GetIndexer().Delete(lastAssembly)
				manager.deleteAssembly(lastAssembly)
			}
			assemblys.Items = assemblys.Items[expectedAssemblys:]
		}

		// Confirm that we've created the right number of replicas
		activeAssemblys := int32(len(informers.Core().V1().Assemblys().Informer().GetIndexer().List()))
		if activeAssemblys != *(rsSpec.Spec.Replicas) {
			t.Fatalf("Unexpected number of active assemblys, expected %d, got %d", *(rsSpec.Spec.Replicas), activeAssemblys)
		}
		// Replenish the assembly list, since we cut it down sizing up
		assemblys = newAssemblyList(nil, int(replicas), v1.AssemblyRunning, labelMap, rsSpec, "assembly")
	}
}

func TestControllerBurstReplicas(t *testing.T) {
	doTestControllerBurstReplicas(t, 5, 30)
	doTestControllerBurstReplicas(t, 5, 12)
	doTestControllerBurstReplicas(t, 3, 2)
}

type FakeRSExpectations struct {
	*controller.ControllerExpectations
	satisfied    bool
	expSatisfied func()
}

func (fe FakeRSExpectations) SatisfiedExpectations(controllerKey string) bool {
	fe.expSatisfied()
	return fe.satisfied
}

// TestRSSyncExpectations tests that a assembly cannot sneak in between counting active assemblys
// and checking expectations.
func TestRSSyncExpectations(t *testing.T) {
	client := clientset.NewForConfigOrDie(&restclient.Config{Host: "", ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	fakeAssemblyControl := controller.FakeAssemblyControl{}
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, 2)
	manager.assemblyControl = &fakeAssemblyControl

	labelMap := map[string]string{"foo": "bar"}
	rsSpec := newAssemblyFactory(2, labelMap)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rsSpec)
	assemblys := newAssemblyList(nil, 2, v1.AssemblyPending, labelMap, rsSpec, "assembly")
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(&assemblys.Items[0])
	postExpectationsAssembly := assemblys.Items[1]

	manager.expectations = controller.NewUIDTrackingControllerExpectations(FakeRSExpectations{
		controller.NewControllerExpectations(), true, func() {
			// If we check active assemblys before checking expectataions, the
			// AssemblyFactory will create a new replica because it doesn't see
			// this assembly, but has fulfilled its expectations.
			informers.Core().V1().Assemblys().Informer().GetIndexer().Add(&postExpectationsAssembly)
		},
	})
	manager.syncAssemblyFactory(getKey(rsSpec, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 0, 0)
}

func TestDeleteControllerAndExpectations(t *testing.T) {
	rs := newAssemblyFactory(1, map[string]string{"foo": "bar"})
	client := fake.NewSimpleClientset(rs)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, 10)

	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)

	fakeAssemblyControl := controller.FakeAssemblyControl{}
	manager.assemblyControl = &fakeAssemblyControl

	// This should set expectations for the AssemblyFactory
	manager.syncAssemblyFactory(getKey(rs, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 1, 0, 0)
	fakeAssemblyControl.Clear()

	// Get the AssemblyFactory key
	rsKey, err := controller.KeyFunc(rs)
	if err != nil {
		t.Errorf("Couldn't get key for object %#v: %v", rs, err)
	}

	// This is to simulate a concurrent addAssembly, that has a handle on the expectations
	// as the controller deletes it.
	assemblyExp, exists, err := manager.expectations.GetExpectations(rsKey)
	if !exists || err != nil {
		t.Errorf("No expectations found for AssemblyFactory")
	}
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Delete(rs)
	manager.syncAssemblyFactory(getKey(rs, t))

	if _, exists, err = manager.expectations.GetExpectations(rsKey); exists {
		t.Errorf("Found expectaions, expected none since the AssemblyFactory has been deleted.")
	}

	// This should have no effect, since we've deleted the AssemblyFactory.
	assemblyExp.Add(-1, 0)
	informers.Core().V1().Assemblys().Informer().GetIndexer().Replace(make([]interface{}, 0), "0")
	manager.syncAssemblyFactory(getKey(rs, t))
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 0, 0)
}

// shuffle returns a new shuffled list of container controllers.
func shuffle(controllers []*v1.AssemblyFactory) []*v1.AssemblyFactory {
	numControllers := len(controllers)
	randIndexes := rand.Perm(numControllers)
	shuffled := make([]*v1.AssemblyFactory, numControllers)
	for i := 0; i < numControllers; i++ {
		shuffled[i] = controllers[randIndexes[i]]
	}
	return shuffled
}

func TestOverlappingRSs(t *testing.T) {
	client := clientset.NewForConfigOrDie(&restclient.Config{Host: "", ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	labelMap := map[string]string{"foo": "bar"}

	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, 10)

	// Create 10 AssemblyFactorys, shuffled them randomly and insert them into the
	// AssemblyFactory controller's store.
	// All use the same CreationTimestamp since ControllerRef should be able
	// to handle that.
	timestamp := metav1.Date(2014, time.December, 0, 0, 0, 0, 0, time.Local)
	var controllers []*v1.AssemblyFactory
	for j := 1; j < 10; j++ {
		rsSpec := newAssemblyFactory(1, labelMap)
		rsSpec.CreationTimestamp = timestamp
		rsSpec.Name = fmt.Sprintf("rs%d", j)
		controllers = append(controllers, rsSpec)
	}
	shuffledControllers := shuffle(controllers)
	for j := range shuffledControllers {
		informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(shuffledControllers[j])
	}
	// Add a assembly with a ControllerRef and make sure only the corresponding
	// AssemblyFactory is synced. Pick a RS in the middle since the old code used to
	// sort by name if all timestamps were equal.
	rs := controllers[3]
	assemblys := newAssemblyList(nil, 1, v1.AssemblyPending, labelMap, rs, "assembly")
	assembly := &assemblys.Items[0]
	isController := true
	assembly.OwnerReferences = []metav1.OwnerReference{
		{UID: rs.UID, APIVersion: "v1", Kind: "AssemblyFactory", Name: rs.Name, Controller: &isController},
	}
	rsKey := getKey(rs, t)

	manager.addAssembly(assembly)
	queueRS, _ := manager.queue.Get()
	if queueRS != rsKey {
		t.Fatalf("Expected to find key %v in queue, found %v", rsKey, queueRS)
	}
}

func TestDeletionTimestamp(t *testing.T) {
	c := clientset.NewForConfigOrDie(&restclient.Config{Host: "", ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	labelMap := map[string]string{"foo": "bar"}
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(c, stopCh, 10)

	rs := newAssemblyFactory(1, labelMap)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	rsKey, err := controller.KeyFunc(rs)
	if err != nil {
		t.Errorf("Couldn't get key for object %#v: %v", rs, err)
	}
	assembly := newAssemblyList(nil, 1, v1.AssemblyPending, labelMap, rs, "assembly").Items[0]
	assembly.DeletionTimestamp = &metav1.Time{Time: time.Now()}
	assembly.ResourceVersion = "1"
	manager.expectations.ExpectDeletions(rsKey, []string{controller.AssemblyKey(&assembly)})

	// A assembly added with a deletion timestamp should decrement deletions, not creations.
	manager.addAssembly(&assembly)

	queueRS, _ := manager.queue.Get()
	if queueRS != rsKey {
		t.Fatalf("Expected to find key %v in queue, found %v", rsKey, queueRS)
	}
	manager.queue.Done(rsKey)

	assemblyExp, exists, err := manager.expectations.GetExpectations(rsKey)
	if !exists || err != nil || !assemblyExp.Fulfilled() {
		t.Fatalf("Wrong expectations %#v", assemblyExp)
	}

	// An update from no deletion timestamp to having one should be treated
	// as a deletion.
	oldAssembly := newAssemblyList(nil, 1, v1.AssemblyPending, labelMap, rs, "assembly").Items[0]
	oldAssembly.ResourceVersion = "2"
	manager.expectations.ExpectDeletions(rsKey, []string{controller.AssemblyKey(&assembly)})
	manager.updateAssembly(&oldAssembly, &assembly)

	queueRS, _ = manager.queue.Get()
	if queueRS != rsKey {
		t.Fatalf("Expected to find key %v in queue, found %v", rsKey, queueRS)
	}
	manager.queue.Done(rsKey)

	assemblyExp, exists, err = manager.expectations.GetExpectations(rsKey)
	if !exists || err != nil || !assemblyExp.Fulfilled() {
		t.Fatalf("Wrong expectations %#v", assemblyExp)
	}

	// An update to the assembly (including an update to the deletion timestamp)
	// should not be counted as a second delete.
	isController := true
	secondAssembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Namespace: assembly.Namespace,
			Name:      "secondAssembly",
			Labels:    assembly.Labels,
			OwnerReferences: []metav1.OwnerReference{
				{UID: rs.UID, APIVersion: "v1", Kind: "AssemblyFactory", Name: rs.Name, Controller: &isController},
			},
		},
	}
	manager.expectations.ExpectDeletions(rsKey, []string{controller.AssemblyKey(secondAssembly)})
	oldAssembly.DeletionTimestamp = &metav1.Time{Time: time.Now()}
	oldAssembly.ResourceVersion = "2"
	manager.updateAssembly(&oldAssembly, &assembly)

	assemblyExp, exists, err = manager.expectations.GetExpectations(rsKey)
	if !exists || err != nil || assemblyExp.Fulfilled() {
		t.Fatalf("Wrong expectations %#v", assemblyExp)
	}

	// A assembly with a non-nil deletion timestamp should also be ignored by the
	// delete handler, because it's already been counted in the update.
	manager.deleteAssembly(&assembly)
	assemblyExp, exists, err = manager.expectations.GetExpectations(rsKey)
	if !exists || err != nil || assemblyExp.Fulfilled() {
		t.Fatalf("Wrong expectations %#v", assemblyExp)
	}

	// Deleting the second assembly should clear expectations.
	manager.deleteAssembly(secondAssembly)

	queueRS, _ = manager.queue.Get()
	if queueRS != rsKey {
		t.Fatalf("Expected to find key %v in queue, found %v", rsKey, queueRS)
	}
	manager.queue.Done(rsKey)

	assemblyExp, exists, err = manager.expectations.GetExpectations(rsKey)
	if !exists || err != nil || !assemblyExp.Fulfilled() {
		t.Fatalf("Wrong expectations %#v", assemblyExp)
	}
}

// setupManagerWithGCEnabled creates a RS manager with a fakeAssemblyControl
func setupManagerWithGCEnabled(stopCh chan struct{}, objs ...runtime.Object) (manager *AssemblyFactoryController, fakeAssemblyControl *controller.FakeAssemblyControl, informers informers.SharedInformerFactory) {
	c := fakeclientset.NewSimpleClientset(objs...)
	fakeAssemblyControl = &controller.FakeAssemblyControl{}
	manager, informers = testNewAssemblyFactoryControllerFromClient(c, stopCh, BurstReplicas)

	manager.assemblyControl = fakeAssemblyControl
	return manager, fakeAssemblyControl, informers
}

func TestDoNotPatchAssemblyWithOtherControlRef(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	var trueVar = true
	otherControllerReference := metav1.OwnerReference{UID: uuid.NewUUID(), APIVersion: "v1beta1", Kind: "AssemblyFactory", Name: "AnotherRS", Controller: &trueVar}
	// add to assemblyLister a matching Assembly controlled by another controller. Expect no patch.
	assembly := newAssembly("assembly", rs, v1.AssemblyRunning, nil, true)
	assembly.OwnerReferences = []metav1.OwnerReference{otherControllerReference}
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(assembly)
	err := manager.syncAssemblyFactory(getKey(rs, t))
	if err != nil {
		t.Fatal(err)
	}
	// because the matching assembly already has a controller, so 2 assemblys should be created.
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 2, 0, 0)
}

func TestPatchAssemblyWithOtherOwnerRef(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	// add to assemblyLister one more matching assembly that doesn't have a controller
	// ref, but has an owner ref pointing to other object. Expect a patch to
	// take control of it.
	unrelatedOwnerReference := metav1.OwnerReference{UID: uuid.NewUUID(), APIVersion: "batch/v1", Kind: "Job", Name: "Job"}
	assembly := newAssembly("assembly", rs, v1.AssemblyRunning, nil, false)
	assembly.OwnerReferences = []metav1.OwnerReference{unrelatedOwnerReference}
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(assembly)

	err := manager.syncAssemblyFactory(getKey(rs, t))
	if err != nil {
		t.Fatal(err)
	}
	// 1 patch to take control of assembly, and 1 create of new assembly.
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 1, 0, 1)
}

func TestPatchAssemblyWithCorrectOwnerRef(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	// add to assemblyLister a matching assembly that has an ownerRef pointing to the rs,
	// but ownerRef.Controller is false. Expect a patch to take control it.
	rsOwnerReference := metav1.OwnerReference{UID: rs.UID, APIVersion: "v1", Kind: "AssemblyFactory", Name: rs.Name}
	assembly := newAssembly("assembly", rs, v1.AssemblyRunning, nil, false)
	assembly.OwnerReferences = []metav1.OwnerReference{rsOwnerReference}
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(assembly)

	err := manager.syncAssemblyFactory(getKey(rs, t))
	if err != nil {
		t.Fatal(err)
	}
	// 1 patch to take control of assembly, and 1 create of new assembly.
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 1, 0, 1)
}

func TestPatchAssemblyFails(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	// add to assemblyLister two matching assemblys. Expect two patches to take control
	// them.
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(newAssembly("assembly1", rs, v1.AssemblyRunning, nil, false))
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(newAssembly("assembly2", rs, v1.AssemblyRunning, nil, false))
	// let both patches fail. The rs controller will assume it fails to take
	// control of the assemblys and requeue to try again.
	fakeAssemblyControl.Err = fmt.Errorf("Fake Error")
	rsKey := getKey(rs, t)
	err := processSync(manager, rsKey)
	if err == nil || !strings.Contains(err.Error(), "Fake Error") {
		t.Errorf("expected Fake Error, got %+v", err)
	}
	// 2 patches to take control of assembly1 and assembly2 (both fail).
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 0, 0, 2)
	// RS should requeue itself.
	queueRS, _ := manager.queue.Get()
	if queueRS != rsKey {
		t.Fatalf("Expected to find key %v in queue, found %v", rsKey, queueRS)
	}
}

func TestPatchExtraAssemblysThenDelete(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	// add to assemblyLister three matching assemblys. Expect three patches to take control
	// them, and later delete one of them.
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(newAssembly("assembly1", rs, v1.AssemblyRunning, nil, false))
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(newAssembly("assembly2", rs, v1.AssemblyRunning, nil, false))
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(newAssembly("assembly3", rs, v1.AssemblyRunning, nil, false))
	err := manager.syncAssemblyFactory(getKey(rs, t))
	if err != nil {
		t.Fatal(err)
	}
	// 3 patches to take control of the assemblys, and 1 deletion because there is an extra assembly.
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 0, 1, 3)
}

func TestUpdateLabelsRemoveControllerRef(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	// put one assembly in the assemblyLister
	assembly := newAssembly("assembly", rs, v1.AssemblyRunning, nil, false)
	assembly.ResourceVersion = "1"
	var trueVar = true
	rsOwnerReference := metav1.OwnerReference{UID: rs.UID, APIVersion: "v1beta1", Kind: "AssemblyFactory", Name: rs.Name, Controller: &trueVar}
	assembly.OwnerReferences = []metav1.OwnerReference{rsOwnerReference}
	updatedAssembly := *assembly
	// reset the labels
	updatedAssembly.Labels = make(map[string]string)
	updatedAssembly.ResourceVersion = "2"
	// add the updatedAssembly to the store. This is consistent with the behavior of
	// the Informer: Informer updates the store before call the handler
	// (updateAssembly() in this case).
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(&updatedAssembly)
	// send a update of the same assembly with modified labels
	manager.updateAssembly(assembly, &updatedAssembly)
	// verifies that rs is added to the queue
	rsKey := getKey(rs, t)
	queueRS, _ := manager.queue.Get()
	if queueRS != rsKey {
		t.Fatalf("Expected to find key %v in queue, found %v", rsKey, queueRS)
	}
	manager.queue.Done(queueRS)
	err := manager.syncAssemblyFactory(rsKey)
	if err != nil {
		t.Fatal(err)
	}
	// expect 1 patch to be sent to remove the controllerRef for the assembly.
	// expect 2 creates because the *(rs.Spec.Replicas)=2 and there exists no
	// matching assembly.
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 2, 0, 1)
	fakeAssemblyControl.Clear()
}

func TestUpdateSelectorControllerRef(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	// put 2 assemblys in the assemblyLister
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 2, v1.AssemblyRunning, labelMap, rs, "assembly")
	// update the RS so that its selector no longer matches the assemblys
	updatedRS := *rs
	updatedRS.Spec.Selector.MatchLabels = map[string]string{"foo": "baz"}
	// put the updatedRS into the store. This is consistent with the behavior of
	// the Informer: Informer updates the store before call the handler
	// (updateRS() in this case).
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(&updatedRS)
	manager.updateRS(rs, &updatedRS)
	// verifies that the rs is added to the queue
	rsKey := getKey(rs, t)
	queueRS, _ := manager.queue.Get()
	if queueRS != rsKey {
		t.Fatalf("Expected to find key %v in queue, found %v", rsKey, queueRS)
	}
	manager.queue.Done(queueRS)
	err := manager.syncAssemblyFactory(rsKey)
	if err != nil {
		t.Fatal(err)
	}
	// expect 2 patches to be sent to remove the controllerRef for the assemblys.
	// expect 2 creates because the *(rc.Spec.Replicas)=2 and there exists no
	// matching assembly.
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 2, 0, 2)
	fakeAssemblyControl.Clear()
}

// RS controller shouldn't adopt or create more assemblys if the rc is about to be
// deleted.
func TestDoNotAdoptOrCreateIfBeingDeleted(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	now := metav1.Now()
	rs.DeletionTimestamp = &now
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)
	assembly1 := newAssembly("assembly1", rs, v1.AssemblyRunning, nil, false)
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(assembly1)

	// no patch, no create
	err := manager.syncAssemblyFactory(getKey(rs, t))
	if err != nil {
		t.Fatal(err)
	}
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 0, 0, 0)
}

func TestDoNotAdoptOrCreateIfBeingDeletedRace(t *testing.T) {
	labelMap := map[string]string{"foo": "bar"}
	// Bare client says it IS deleted.
	rs := newAssemblyFactory(2, labelMap)
	now := metav1.Now()
	rs.DeletionTimestamp = &now
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, fakeAssemblyControl, informers := setupManagerWithGCEnabled(stopCh, rs)
	// Lister (cache) says it's NOT deleted.
	rs2 := *rs
	rs2.DeletionTimestamp = nil
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(&rs2)

	// Recheck occurs if a matching orphan is present.
	assembly1 := newAssembly("assembly1", rs, v1.AssemblyRunning, nil, false)
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(assembly1)

	// sync should abort.
	err := manager.syncAssemblyFactory(getKey(rs, t))
	if err == nil {
		t.Error("syncAssemblyFactory() err = nil, expected non-nil")
	}
	// no patch, no create.
	validateSyncAssemblyFactory(t, fakeAssemblyControl, 0, 0, 0)
}

func TestReadyReplicas(t *testing.T) {
	// This is a happy server just to record the PUT request we expect for status.Replicas
	fakeHandler := utiltesting.FakeHandler{
		StatusCode:    200,
		ResponseBody:  "{}",
		SkipRequestFn: skipListerFunc,
	}
	testServer := httptest.NewServer(&fakeHandler)
	defer testServer.Close()

	client := clientset.NewForConfigOrDie(&restclient.Config{Host: testServer.URL, ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	// Status.Replica should update to match number of assemblys in system, 1 new assembly should be created.
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	rs.Status = v1.AssemblyFactoryStatus{Replicas: 2, ReadyReplicas: 0, AvailableReplicas: 0, ObservedGeneration: 1}
	rs.Generation = 1
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)

	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 2, v1.AssemblyPending, labelMap, rs, "assembly")
	newAssemblyList(informers.Core().V1().Assemblys().Informer().GetIndexer(), 2, v1.AssemblyRunning, labelMap, rs, "assembly")

	// This response body is just so we don't err out decoding the http response
	response := runtime.EncodeOrDie(testapi.Extensions.Codec(), &v1.AssemblyFactory{})
	fakeHandler.SetResponseBody(response)

	fakeAssemblyControl := controller.FakeAssemblyControl{}
	manager.assemblyControl = &fakeAssemblyControl

	manager.syncAssemblyFactory(getKey(rs, t))

	// ReadyReplicas should go from 0 to 2.
	rs.Status = v1.AssemblyFactoryStatus{Replicas: 2, ReadyReplicas: 2, AvailableReplicas: 2, ObservedGeneration: 1}

	decRs := runtime.EncodeOrDie(testapi.Extensions.Codec(), rs)
	fakeHandler.ValidateRequest(t, testapi.Extensions.ResourcePath(replicaSetResourceName(), rs.Namespace, rs.Name)+"/status", "PUT", &decRs)
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 0, 0)
}

func TestAvailableReplicas(t *testing.T) {
	// This is a happy server just to record the PUT request we expect for status.Replicas
	fakeHandler := utiltesting.FakeHandler{
		StatusCode:    200,
		ResponseBody:  "{}",
		SkipRequestFn: skipListerFunc,
	}
	testServer := httptest.NewServer(&fakeHandler)
	defer testServer.Close()

	client := clientset.NewForConfigOrDie(&restclient.Config{Host: testServer.URL, ContentConfig: restclient.ContentConfig{GroupVersion: &api.Registry.GroupOrDie(v1.GroupName).GroupVersion}})
	stopCh := make(chan struct{})
	defer close(stopCh)
	manager, informers := testNewAssemblyFactoryControllerFromClient(client, stopCh, BurstReplicas)

	// Status.Replica should update to match number of assemblys in system, 1 new assembly should be created.
	labelMap := map[string]string{"foo": "bar"}
	rs := newAssemblyFactory(2, labelMap)
	rs.Status = v1.AssemblyFactoryStatus{Replicas: 2, ReadyReplicas: 0, AvailableReplicas: 0, ObservedGeneration: 1}
	rs.Generation = 1
	// minReadySeconds set to 15s
	rs.Spec.MinReadySeconds = 15
	informers.Core().V1beta1().AssemblyFactorys().Informer().GetIndexer().Add(rs)

	// First assembly becomes ready 20s ago
	moment := metav1.Time{Time: time.Now().Add(-2e10)}
	assembly := newAssembly("assembly", rs, v1.AssemblyRunning, &moment, true)
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(assembly)

	// Second assembly becomes ready now
	otherMoment := metav1.Now()
	otherAssembly := newAssembly("otherAssembly", rs, v1.AssemblyRunning, &otherMoment, true)
	informers.Core().V1().Assemblys().Informer().GetIndexer().Add(otherAssembly)

	// This response body is just so we don't err out decoding the http response
	response := runtime.EncodeOrDie(testapi.Extensions.Codec(), &v1.AssemblyFactory{})
	fakeHandler.SetResponseBody(response)

	fakeAssemblyControl := controller.FakeAssemblyControl{}
	manager.assemblyControl = &fakeAssemblyControl

	// The controller should see only one available assembly.
	manager.syncAssemblyFactory(getKey(rs, t))

	rs.Status = v1.AssemblyFactoryStatus{Replicas: 2, ReadyReplicas: 2, AvailableReplicas: 1, ObservedGeneration: 1}

	decRs := runtime.EncodeOrDie(testapi.Extensions.Codec(), rs)
	fakeHandler.ValidateRequest(t, testapi.Extensions.ResourcePath(replicaSetResourceName(), rs.Namespace, rs.Name)+"/status", "PUT", &decRs)
	validateSyncAssemblyFactory(t, &fakeAssemblyControl, 0, 0, 0)
}

var (
	imagePullBackOff v1.AssemblyFactoryConditionType = "ImagePullBackOff"

	condImagePullBackOff = func() v1.AssemblyFactoryCondition {
		return v1.AssemblyFactoryCondition{
			Type:   imagePullBackOff,
			Status: v1.ConditionTrue,
			Reason: "NonExistentImage",
		}
	}

	condReplicaFailure = func() v1.AssemblyFactoryCondition {
		return v1.AssemblyFactoryCondition{
			Type:   v1.AssemblyFactoryReplicaFailure,
			Status: v1.ConditionTrue,
			Reason: "OtherFailure",
		}
	}

	condReplicaFailure2 = func() v1.AssemblyFactoryCondition {
		return v1.AssemblyFactoryCondition{
			Type:   v1.AssemblyFactoryReplicaFailure,
			Status: v1.ConditionTrue,
			Reason: "AnotherFailure",
		}
	}

	status = func() *v1.AssemblyFactoryStatus {
		return &v1.AssemblyFactoryStatus{
			Conditions: []v1.AssemblyFactoryCondition{condReplicaFailure()},
		}
	}
)

func TestGetCondition(t *testing.T) {
	exampleStatus := status()

	tests := []struct {
		name string

		status     v1.AssemblyFactoryStatus
		condType   v1.AssemblyFactoryConditionType
		condStatus v1.ConditionStatus
		condReason string

		expected bool
	}{
		{
			name: "condition exists",

			status:   *exampleStatus,
			condType: v1.AssemblyFactoryReplicaFailure,

			expected: true,
		},
		{
			name: "condition does not exist",

			status:   *exampleStatus,
			condType: imagePullBackOff,

			expected: false,
		},
	}

	for _, test := range tests {
		cond := GetCondition(test.status, test.condType)
		exists := cond != nil
		if exists != test.expected {
			t.Errorf("%s: expected condition to exist: %t, got: %t", test.name, test.expected, exists)
		}
	}
}

func TestSetCondition(t *testing.T) {
	tests := []struct {
		name string

		status *v1.AssemblyFactoryStatus
		cond   v1.AssemblyFactoryCondition

		expectedStatus *v1.AssemblyFactoryStatus
	}{
		{
			name: "set for the first time",

			status: &v1.AssemblyFactoryStatus{},
			cond:   condReplicaFailure(),

			expectedStatus: &v1.AssemblyFactoryStatus{Conditions: []v1.AssemblyFactoryCondition{condReplicaFailure()}},
		},
		{
			name: "simple set",

			status: &v1.AssemblyFactoryStatus{Conditions: []v1.AssemblyFactoryCondition{condImagePullBackOff()}},
			cond:   condReplicaFailure(),

			expectedStatus: &v1.AssemblyFactoryStatus{Conditions: []v1.AssemblyFactoryCondition{condImagePullBackOff(), condReplicaFailure()}},
		},
		{
			name: "overwrite",

			status: &v1.AssemblyFactoryStatus{Conditions: []v1.AssemblyFactoryCondition{condReplicaFailure()}},
			cond:   condReplicaFailure2(),

			expectedStatus: &v1.AssemblyFactoryStatus{Conditions: []v1.AssemblyFactoryCondition{condReplicaFailure2()}},
		},
	}

	for _, test := range tests {
		SetCondition(test.status, test.cond)
		if !reflect.DeepEqual(test.status, test.expectedStatus) {
			t.Errorf("%s: expected status: %v, got: %v", test.name, test.expectedStatus, test.status)
		}
	}
}

func TestRemoveCondition(t *testing.T) {
	tests := []struct {
		name string

		status   *v1.AssemblyFactoryStatus
		condType v1.AssemblyFactoryConditionType

		expectedStatus *v1.AssemblyFactoryStatus
	}{
		{
			name: "remove from empty status",

			status:   &v1.AssemblyFactoryStatus{},
			condType: v1.AssemblyFactoryReplicaFailure,

			expectedStatus: &v1.AssemblyFactoryStatus{},
		},
		{
			name: "simple remove",

			status:   &v1.AssemblyFactoryStatus{Conditions: []v1.AssemblyFactoryCondition{condReplicaFailure()}},
			condType: v1.AssemblyFactoryReplicaFailure,

			expectedStatus: &v1.AssemblyFactoryStatus{},
		},
		{
			name: "doesn't remove anything",

			status:   status(),
			condType: imagePullBackOff,

			expectedStatus: status(),
		},
	}

	for _, test := range tests {
		RemoveCondition(test.status, test.condType)
		if !reflect.DeepEqual(test.status, test.expectedStatus) {
			t.Errorf("%s: expected status: %v, got: %v", test.name, test.expectedStatus, test.status)
		}
	}
}

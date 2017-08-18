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

package scheduler
//
// import (
// 	"errors"
// 	"fmt"
// 	"reflect"
// 	"testing"
// 	"time"
//
// 	"k8s.io/api/core/v1"
// 	clientv1 "k8s.io/api/core/v1"
// 	"k8s.io/apimachinery/pkg/api/resource"
// 	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
// 	"k8s.io/apimachinery/pkg/labels"
// 	"k8s.io/apimachinery/pkg/util/diff"
// 	"k8s.io/apimachinery/pkg/util/wait"
// 	clientcache "k8s.io/client-go/tools/cache"
// 	"k8s.io/client-go/tools/record"
// 	"gitlab.com/rioos/beedi/pkg/api"
// 	"gitlab.com/rioos/beedi/pkg/api/testapi"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/predicates"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/core"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
// 	schedulertesting "gitlab.com/rioos/beedi/plugin/pkg/scheduler/testing"
// )
//
// type fakeBinder struct {
// 	b func(binding *v1.Binding) error
// }
//
// func (fb fakeBinder) Bind(binding *v1.Binding) error { return fb.b(binding) }
//
// type fakeAssemblyConditionUpdater struct{}
//
// func (fc fakeAssemblyConditionUpdater) Update(assembly *v1.Assembly, assemblyCondition *v1.AssemblyCondition) error {
// 	return nil
// }
//
// func assemblyWithID(id, desiredHost string) *v1.Assembly {
// 	return &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{Name: id, SelfLink: testapi.Default.SelfLink("assemblys", id)},
// 		NodeName: desiredHost,
// 		Spec: v1.AssemblySpec{
// 		},
// 	}
// }
//
// func deletingAssembly(id string) *v1.Assembly {
// 	deletionTimestamp := metav1.Now()
// 	return &v1.Assembly{
// 		ObjectMeta: metav1.ObjectMeta{Name: id, SelfLink: testapi.Default.SelfLink("assemblys", id), DeletionTimestamp: &deletionTimestamp},
// 		NodeName: "",
// 		Spec: v1.AssemblySpec{
//
// 		},
// 	}
// }
//
// func assemblyWithPort(id, desiredHost string, port int) *v1.Assembly {
// 	assembly := assemblyWithID(id, desiredHost)
// 	// assembly.Spec.Containers = []v1.Container{
// 	// 	{Name: "ctr", Ports: []v1.ContainerPort{{HostPort: int32(port)}}},
// 	// }
// 	return assembly
// }
//
// func assemblyWithResources(id, desiredHost string, limits v1.ResourceList, requests v1.ResourceList) *v1.Assembly {
// 	assembly := assemblyWithID(id, desiredHost)
// 	// assembly.Spec.Containers = []v1.Container{
// 	// 	{Name: "ctr", Resources: v1.ResourceRequirements{Limits: limits, Requests: requests}},
// 	// }
// 	return assembly
// }
//
// type mockScheduler struct {
// 	machine string
// 	err     error
// }
//
// func (es mockScheduler) Schedule(assembly *v1.Assembly, ml algorithm.NodeLister) (string, error) {
// 	return es.machine, es.err
// }
//
// func (es mockScheduler) Predicates() map[string]algorithm.FitPredicate {
// 	return nil
// }
// func (es mockScheduler) Prioritizers() []algorithm.PriorityConfig {
// 	return nil
// }
//
// func TestScheduler(t *testing.T) {
// 	eventBroadcaster := record.NewBroadcaster()
// 	eventBroadcaster.StartLogging(t.Logf).Stop()
// 	errS := errors.New("scheduler")
// 	errB := errors.New("binder")
// 	testNode := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}
//
// 	table := []struct {
// 		injectBindError  error
// 		sendAssembly          *v1.Assembly
// 		algo             algorithm.ScheduleAlgorithm
// 		expectErrorAssembly   *v1.Assembly
// 		expectAssumedAssembly *v1.Assembly
// 		expectError      error
// 		expectBind       *v1.Binding
// 		eventReason      string
// 	}{
// 		{
// 			sendAssembly:          assemblyWithID("foo", ""),
// 			algo:             mockScheduler{testNode.Name, nil},
// 			expectBind:       &v1.Binding{ObjectMeta: metav1.ObjectMeta{Name: "foo"}, Target: v1.ObjectReference{Kind: "Node", Name: testNode.Name}},
// 			expectAssumedAssembly: assemblyWithID("foo", testNode.Name),
// 			eventReason:      "Scheduled",
// 		}, {
// 			sendAssembly:        assemblyWithID("foo", ""),
// 			algo:           mockScheduler{testNode.Name, errS},
// 			expectError:    errS,
// 			expectErrorAssembly: assemblyWithID("foo", ""),
// 			eventReason:    "FailedScheduling",
// 		}, {
// 			sendAssembly:          assemblyWithID("foo", ""),
// 			algo:             mockScheduler{testNode.Name, nil},
// 			expectBind:       &v1.Binding{ObjectMeta: metav1.ObjectMeta{Name: "foo"}, Target: v1.ObjectReference{Kind: "Node", Name: testNode.Name}},
// 			expectAssumedAssembly: assemblyWithID("foo", testNode.Name),
// 			injectBindError:  errB,
// 			expectError:      errB,
// 			expectErrorAssembly:   assemblyWithID("foo", ""),
// 			eventReason:      "FailedScheduling",
// 		}, {
// 			sendAssembly:     deletingAssembly("foo"),
// 			algo:        mockScheduler{"", nil},
// 			eventReason: "FailedScheduling",
// 		},
// 	}
//
// 	for i, item := range table {
// 		var gotError error
// 		var gotAssembly *v1.Assembly
// 		var gotAssumedAssembly *v1.Assembly
// 		var gotBinding *v1.Binding
// 		configurator := &FakeConfigurator{
// 			Config: &Config{
// 				SchedulerCache: &schedulertesting.FakeCache{
// 					AssumeFunc: func(assembly *v1.Assembly) {
// 						gotAssumedAssembly = assembly
// 					},
// 				},
// 				NodeLister: schedulertesting.FakeNodeLister(
// 					[]*v1.Node{&testNode},
// 				),
// 				Algorithm: item.algo,
// 				Binder: fakeBinder{func(b *v1.Binding) error {
// 					gotBinding = b
// 					return item.injectBindError
// 				}},
// 				AssemblyConditionUpdater: fakeAssemblyConditionUpdater{},
// 				Error: func(p *v1.Assembly, err error) {
// 					gotAssembly = p
// 					gotError = err
// 				},
// 				NextAssembly: func() *v1.Assembly {
// 					return item.sendAssembly
// 				},
// 				Recorder: eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "scheduler"}),
// 			},
// 		}
//
// 		s, _ := NewFromConfigurator(configurator, nil...)
// 		called := make(chan struct{})
// 		events := eventBroadcaster.StartEventWatcher(func(e *clientv1.Event) {
// 			if e, a := item.eventReason, e.Reason; e != a {
// 				t.Errorf("%v: expected %v, got %v", i, e, a)
// 			}
// 			close(called)
// 		})
// 		s.scheduleOne()
// 		<-called
// 		if e, a := item.expectAssumedAssembly, gotAssumedAssembly; !reflect.DeepEqual(e, a) {
// 			t.Errorf("%v: assumed assembly: wanted %v, got %v", i, e, a)
// 		}
// 		if e, a := item.expectErrorAssembly, gotAssembly; !reflect.DeepEqual(e, a) {
// 			t.Errorf("%v: error assembly: wanted %v, got %v", i, e, a)
// 		}
// 		if e, a := item.expectError, gotError; !reflect.DeepEqual(e, a) {
// 			t.Errorf("%v: error: wanted %v, got %v", i, e, a)
// 		}
// 		if e, a := item.expectBind, gotBinding; !reflect.DeepEqual(e, a) {
// 			t.Errorf("%v: error: %s", i, diff.ObjectDiff(e, a))
// 		}
// 		events.Stop()
// 	}
// }
//
// func TestSchedulerNoPhantomAssemblyAfterExpire(t *testing.T) {
// 	stop := make(chan struct{})
// 	defer close(stop)
// 	queuedAssemblyStore := clientcache.NewFIFO(clientcache.MetaNamespaceKeyFunc)
// 	scache := schedulercache.New(100*time.Millisecond, stop)
// 	assembly := assemblyWithPort("assembly.Name", "", 8080)
// 	node := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}
// 	scache.AddNode(&node)
// 	nodeLister := schedulertesting.FakeNodeLister([]*v1.Node{&node})
// 	predicateMap := map[string]algorithm.FitPredicate{"AssemblyFitsHostPorts": predicates.AssemblyFitsHostPorts}
// 	scheduler, bindingChan, _ := setupTestSchedulerWithOneAssemblyOnNode(t, queuedAssemblyStore, scache, nodeLister, predicateMap, assembly, &node)
//
// 	waitAssemblyExpireChan := make(chan struct{})
// 	timeout := make(chan struct{})
// 	go func() {
// 		for {
// 			select {
// 			case <-timeout:
// 				return
// 			default:
// 			}
// 			assemblys, err := scache.List(labels.Everything())
// 			if err != nil {
// 				t.Fatalf("cache.List failed: %v", err)
// 			}
// 			if len(assemblys) == 0 {
// 				close(waitAssemblyExpireChan)
// 				return
// 			}
// 			time.Sleep(100 * time.Millisecond)
// 		}
// 	}()
// 	// waiting for the assumed assembly to expire
// 	select {
// 	case <-waitAssemblyExpireChan:
// 	case <-time.After(wait.ForeverTestTimeout):
// 		close(timeout)
// 		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
// 	}
//
// 	// We use conflicted assembly ports to incur fit predicate failure if first assembly not removed.
// 	secondAssembly := assemblyWithPort("bar", "", 8080)
// 	queuedAssemblyStore.Add(secondAssembly)
// 	scheduler.scheduleOne()
// 	select {
// 	case b := <-bindingChan:
// 		expectBinding := &v1.Binding{
// 			ObjectMeta: metav1.ObjectMeta{Name: "bar"},
// 			Target:     v1.ObjectReference{Kind: "Node", Name: node.Name},
// 		}
// 		if !reflect.DeepEqual(expectBinding, b) {
// 			t.Errorf("binding want=%v, get=%v", expectBinding, b)
// 		}
// 	case <-time.After(wait.ForeverTestTimeout):
// 		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
// 	}
// }
//
// func TestSchedulerNoPhantomAssemblyAfterDelete(t *testing.T) {
// 	stop := make(chan struct{})
// 	defer close(stop)
// 	queuedAssemblyStore := clientcache.NewFIFO(clientcache.MetaNamespaceKeyFunc)
// 	scache := schedulercache.New(10*time.Minute, stop)
// 	firstAssembly := assemblyWithPort("assembly.Name", "", 8080)
// 	node := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}
// 	scache.AddNode(&node)
// 	nodeLister := schedulertesting.FakeNodeLister([]*v1.Node{&node})
// 	predicateMap := map[string]algorithm.FitPredicate{"AssemblyFitsHostPorts": predicates.AssemblyFitsHostPorts}
// 	scheduler, bindingChan, errChan := setupTestSchedulerWithOneAssemblyOnNode(t, queuedAssemblyStore, scache, nodeLister, predicateMap, firstAssembly, &node)
//
// 	// We use conflicted assembly ports to incur fit predicate failure.
// 	secondAssembly := assemblyWithPort("bar", "", 8080)
// 	queuedAssemblyStore.Add(secondAssembly)
// 	// queuedAssemblyStore: [bar:8080]
// 	// cache: [(assumed)foo:8080]
//
// 	scheduler.scheduleOne()
// 	select {
// 	case err := <-errChan:
// 		expectErr := &core.FitError{
// 			Assembly:              secondAssembly,
// 			FailedPredicates: core.FailedPredicateMap{node.Name: []algorithm.PredicateFailureReason{predicates.ErrAssemblyNotFitsHostPorts}},
// 		}
// 		if !reflect.DeepEqual(expectErr, err) {
// 			t.Errorf("err want=%v, get=%v", expectErr, err)
// 		}
// 	case <-time.After(wait.ForeverTestTimeout):
// 		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
// 	}
//
// 	// We mimic the workflow of cache behavior when a assembly is removed by user.
// 	// Note: if the schedulercache timeout would be super short, the first assembly would expire
// 	// and would be removed itself (without any explicit actions on schedulercache). Even in that case,
// 	// explicitly AddAssembly will as well correct the behavior.
// 	firstAssembly.NodeName = node.Name
// 	if err := scache.AddAssembly(firstAssembly); err != nil {
// 		t.Fatalf("err: %v", err)
// 	}
// 	if err := scache.RemoveAssembly(firstAssembly); err != nil {
// 		t.Fatalf("err: %v", err)
// 	}
//
// 	queuedAssemblyStore.Add(secondAssembly)
// 	scheduler.scheduleOne()
// 	select {
// 	case b := <-bindingChan:
// 		expectBinding := &v1.Binding{
// 			ObjectMeta: metav1.ObjectMeta{Name: "bar"},
// 			Target:     v1.ObjectReference{Kind: "Node", Name: node.Name},
// 		}
// 		if !reflect.DeepEqual(expectBinding, b) {
// 			t.Errorf("binding want=%v, get=%v", expectBinding, b)
// 		}
// 	case <-time.After(wait.ForeverTestTimeout):
// 		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
// 	}
// }
//
// // Scheduler should preserve predicate constraint even if binding was longer
// // than cache ttl
// func TestSchedulerErrorWithLongBinding(t *testing.T) {
// 	stop := make(chan struct{})
// 	defer close(stop)
//
// 	firstAssembly := assemblyWithPort("foo", "", 8080)
// 	conflictAssembly := assemblyWithPort("bar", "", 8080)
// 	assemblys := map[string]*v1.Assembly{firstAssembly.Name: firstAssembly, conflictAssembly.Name: conflictAssembly}
// 	for _, test := range []struct {
// 		Expected        map[string]bool
// 		CacheTTL        time.Duration
// 		BindingDuration time.Duration
// 	}{
// 		{
// 			Expected:        map[string]bool{firstAssembly.Name: true},
// 			CacheTTL:        100 * time.Millisecond,
// 			BindingDuration: 300 * time.Millisecond,
// 		},
// 		{
// 			Expected:        map[string]bool{firstAssembly.Name: true},
// 			CacheTTL:        10 * time.Second,
// 			BindingDuration: 300 * time.Millisecond,
// 		},
// 	} {
// 		queuedAssemblyStore := clientcache.NewFIFO(clientcache.MetaNamespaceKeyFunc)
// 		scache := schedulercache.New(test.CacheTTL, stop)
//
// 		node := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}
// 		scache.AddNode(&node)
//
// 		nodeLister := schedulertesting.FakeNodeLister([]*v1.Node{&node})
// 		predicateMap := map[string]algorithm.FitPredicate{"AssemblyFitsHostPorts": predicates.AssemblyFitsHostPorts}
//
// 		scheduler, bindingChan := setupTestSchedulerLongBindingWithRetry(
// 			queuedAssemblyStore, scache, nodeLister, predicateMap, stop, test.BindingDuration)
// 		scheduler.Run()
// 		queuedAssemblyStore.Add(firstAssembly)
// 		queuedAssemblyStore.Add(conflictAssembly)
//
// 		resultBindings := map[string]bool{}
// 		waitChan := time.After(5 * time.Second)
// 		for finished := false; !finished; {
// 			select {
// 			case b := <-bindingChan:
// 				resultBindings[b.Name] = true
// 				p := assemblys[b.Name]
// 				p.NodeName = b.Target.Name
// 				scache.AddAssembly(p)
// 			case <-waitChan:
// 				finished = true
// 			}
// 		}
// 		if !reflect.DeepEqual(resultBindings, test.Expected) {
// 			t.Errorf("Result binding are not equal to expected. %v != %v", resultBindings, test.Expected)
// 		}
// 	}
// }
//
// // queuedAssemblyStore: assemblys queued before processing.
// // cache: scheduler cache that might contain assumed assemblys.
// func setupTestSchedulerWithOneAssemblyOnNode(t *testing.T, queuedAssemblyStore *clientcache.FIFO, scache schedulercache.Cache,
// 	nodeLister schedulertesting.FakeNodeLister, predicateMap map[string]algorithm.FitPredicate, assembly *v1.Assembly, node *v1.Node) (*Scheduler, chan *v1.Binding, chan error) {
//
// 	scheduler, bindingChan, errChan := setupTestScheduler(queuedAssemblyStore, scache, nodeLister, predicateMap)
//
// 	queuedAssemblyStore.Add(assembly)
// 	// queuedAssemblyStore: [foo:8080]
// 	// cache: []
//
// 	scheduler.scheduleOne()
// 	// queuedAssemblyStore: []
// 	// cache: [(assumed)foo:8080]
//
// 	select {
// 	case b := <-bindingChan:
// 		expectBinding := &v1.Binding{
// 			ObjectMeta: metav1.ObjectMeta{Name: assembly.Name},
// 			Target:     v1.ObjectReference{Kind: "Node", Name: node.Name},
// 		}
// 		if !reflect.DeepEqual(expectBinding, b) {
// 			t.Errorf("binding want=%v, get=%v", expectBinding, b)
// 		}
// 	case <-time.After(wait.ForeverTestTimeout):
// 		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
// 	}
// 	return scheduler, bindingChan, errChan
// }
//
// func TestSchedulerFailedSchedulingReasons(t *testing.T) {
// 	stop := make(chan struct{})
// 	defer close(stop)
// 	queuedAssemblyStore := clientcache.NewFIFO(clientcache.MetaNamespaceKeyFunc)
// 	scache := schedulercache.New(10*time.Minute, stop)
//
// 	// Design the baseline for the assemblys, and we will make nodes that dont fit it later.
// 	var cpu = int64(4)
// 	var mem = int64(500)
// 	assemblyWithTooBigResourceRequests := assemblyWithResources("bar", "", v1.ResourceList{
// 		v1.ResourceCPU:    *(resource.NewQuantity(cpu, resource.DecimalSI)),
// 		v1.ResourceMemory: *(resource.NewQuantity(mem, resource.DecimalSI)),
// 	}, v1.ResourceList{
// 		v1.ResourceCPU:    *(resource.NewQuantity(cpu, resource.DecimalSI)),
// 		v1.ResourceMemory: *(resource.NewQuantity(mem, resource.DecimalSI)),
// 	})
//
// 	// create several nodes which cannot schedule the above assembly
// 	nodes := []*v1.Node{}
// 	for i := 0; i < 100; i++ {
// 		node := v1.Node{
// 			ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("machine%v", i)},
// 			Status: v1.NodeStatus{
// 				Capacity: v1.ResourceList{
// 					v1.ResourceCPU:    *(resource.NewQuantity(cpu/2, resource.DecimalSI)),
// 					v1.ResourceMemory: *(resource.NewQuantity(mem/5, resource.DecimalSI)),
// 					v1.ResourceAssemblys:   *(resource.NewQuantity(10, resource.DecimalSI)),
// 				},
// 				Allocatable: v1.ResourceList{
// 					v1.ResourceCPU:    *(resource.NewQuantity(cpu/2, resource.DecimalSI)),
// 					v1.ResourceMemory: *(resource.NewQuantity(mem/5, resource.DecimalSI)),
// 					v1.ResourceAssemblys:   *(resource.NewQuantity(10, resource.DecimalSI)),
// 				}},
// 		}
// 		scache.AddNode(&node)
// 		nodes = append(nodes, &node)
// 	}
// 	nodeLister := schedulertesting.FakeNodeLister(nodes)
// 	predicateMap := map[string]algorithm.FitPredicate{
// 		"AssemblyFitsResources": predicates.AssemblyFitsResources,
// 	}
//
// 	// Create expected failure reasons for all the nodes.  Hopefully they will get rolled up into a non-spammy summary.
// 	failedPredicatesMap := core.FailedPredicateMap{}
// 	for _, node := range nodes {
// 		failedPredicatesMap[node.Name] = []algorithm.PredicateFailureReason{
// 			predicates.NewInsufficientResourceError(v1.ResourceCPU, 4000, 0, 2000),
// 			predicates.NewInsufficientResourceError(v1.ResourceMemory, 500, 0, 100),
// 		}
// 	}
// 	scheduler, _, errChan := setupTestScheduler(queuedAssemblyStore, scache, nodeLister, predicateMap)
//
// 	queuedAssemblyStore.Add(assemblyWithTooBigResourceRequests)
// 	scheduler.scheduleOne()
// 	select {
// 	case err := <-errChan:
// 		expectErr := &core.FitError{
// 			Assembly:              assemblyWithTooBigResourceRequests,
// 			FailedPredicates: failedPredicatesMap,
// 		}
// 		if len(fmt.Sprint(expectErr)) > 150 {
// 			t.Errorf("message is too spammy ! %v ", len(fmt.Sprint(expectErr)))
// 		}
// 		if !reflect.DeepEqual(expectErr, err) {
// 			t.Errorf("\n err \nWANT=%+v,\nGOT=%+v", expectErr, err)
// 		}
// 	case <-time.After(wait.ForeverTestTimeout):
// 		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
// 	}
// }
//
// // queuedAssemblyStore: assemblys queued before processing.
// // scache: scheduler cache that might contain assumed assemblys.
// func setupTestScheduler(queuedAssemblyStore *clientcache.FIFO, scache schedulercache.Cache, nodeLister schedulertesting.FakeNodeLister, predicateMap map[string]algorithm.FitPredicate) (*Scheduler, chan *v1.Binding, chan error) {
// 	algo := core.NewGenericScheduler(
// 		scache,
// 		nil,
// 		predicateMap,
// 		algorithm.EmptyMetadataProducer,
// 		[]algorithm.PriorityConfig{},
// 		algorithm.EmptyMetadataProducer,
// 		[]algorithm.SchedulerExtender{})
// 	bindingChan := make(chan *v1.Binding, 1)
// 	errChan := make(chan error, 1)
// 	configurator := &FakeConfigurator{
// 		Config: &Config{
// 			SchedulerCache: scache,
// 			NodeLister:     nodeLister,
// 			Algorithm:      algo,
// 			Binder: fakeBinder{func(b *v1.Binding) error {
// 				bindingChan <- b
// 				return nil
// 			}},
// 			NextAssembly: func() *v1.Assembly {
// 				return clientcache.Pop(queuedAssemblyStore).(*v1.Assembly)
// 			},
// 			Error: func(p *v1.Assembly, err error) {
// 				errChan <- err
// 			},
// 			Recorder:            &record.FakeRecorder{},
// 			AssemblyConditionUpdater: fakeAssemblyConditionUpdater{},
// 		},
// 	}
//
// 	sched, _ := NewFromConfigurator(configurator, nil...)
//
// 	return sched, bindingChan, errChan
// }
//
// func setupTestSchedulerLongBindingWithRetry(queuedAssemblyStore *clientcache.FIFO, scache schedulercache.Cache, nodeLister schedulertesting.FakeNodeLister, predicateMap map[string]algorithm.FitPredicate, stop chan struct{}, bindingTime time.Duration) (*Scheduler, chan *v1.Binding) {
// 	algo := core.NewGenericScheduler(
// 		scache,
// 		nil,
// 		predicateMap,
// 		algorithm.EmptyMetadataProducer,
// 		[]algorithm.PriorityConfig{},
// 		algorithm.EmptyMetadataProducer,
// 		[]algorithm.SchedulerExtender{})
// 	bindingChan := make(chan *v1.Binding, 2)
// 	configurator := &FakeConfigurator{
// 		Config: &Config{
// 			SchedulerCache: scache,
// 			NodeLister:     nodeLister,
// 			Algorithm:      algo,
// 			Binder: fakeBinder{func(b *v1.Binding) error {
// 				time.Sleep(bindingTime)
// 				bindingChan <- b
// 				return nil
// 			}},
// 			WaitForCacheSync: func() bool {
// 				return true
// 			},
// 			NextAssembly: func() *v1.Assembly {
// 				return clientcache.Pop(queuedAssemblyStore).(*v1.Assembly)
// 			},
// 			Error: func(p *v1.Assembly, err error) {
// 				queuedAssemblyStore.AddIfNotPresent(p)
// 			},
// 			Recorder:            &record.FakeRecorder{},
// 			AssemblyConditionUpdater: fakeAssemblyConditionUpdater{},
// 			StopEverything:      stop,
// 		},
// 	}
//
// 	sched, _ := NewFromConfigurator(configurator, nil...)
//
// 	return sched, bindingChan
// }

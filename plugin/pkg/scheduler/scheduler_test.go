/* Copyright (c) 2018 Rio Advancement Inc. */

package scheduler

import (
	"errors"
	// "fmt"
	"testing"
	// "time"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"

	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	// clientcache "gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	// "gitlab.com/rioos/beedi/pkg/api/testapi"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/predicates"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/core"
	// "gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	schedulertesting "gitlab.com/rioos/beedi/plugin/pkg/scheduler/testing"
)

type fakeBinder struct {
	b func(binding *v1.Binding) error
}

func (fb fakeBinder) Bind(binding *v1.Binding) error { return fb.b(binding) }

type fakeAssemblyConditionUpdater struct{}

func (fc fakeAssemblyConditionUpdater) Update(assembly *v1.Assembly, assemblyCondition *v1.AssemblyCondition) error {
	return nil
}

func assemblyWithID(id string, desiredHost map[string]string) *v1.Assembly {
	return &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name: id,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind: "AssemblyFactory",
					UID:  "101",
				},
			},
		},
		Metadata: desiredHost,
		Spec: &v1.AssemblySpec{
			AssemblyFactory: &v1.AssemblyFactory{},
		},
		Status: &v1.AssemblyStatus{
			Phase: v1.AssemblyPending,
		},
	}
}

func deletingAssembly(id string) *v1.Assembly {
	deletionTimestamp := metav1.Now().String()
	return &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      id,
			DeletedAt: deletionTimestamp,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind: "AssemblyFactory",
					UID:  "101",
				},
			},
		},
		Metadata: map[string]string{"rioos_sh_scheduled_node": ""},
		Spec: &v1.AssemblySpec{
			AssemblyFactory: &v1.AssemblyFactory{},
		},
		Status: &v1.AssemblyStatus{
			Phase: v1.AssemblyPending,
		},
	}
}

func assemblyWithPort(id string, desiredHost map[string]string, port int) *v1.Assembly {
	assembly := assemblyWithID(id, desiredHost)
	// assembly.Spec.Containers = []v1.Container{
	// 	{Name: "ctr", Ports: []v1.ContainerPort{{HostPort: int32(port)}}},
	// }
	return assembly
}

func assemblyWithResources(id string, desiredHost map[string]string, limits v1.ResourceList, requests v1.ResourceList) *v1.Assembly {
	assembly := assemblyWithID(id, desiredHost)
	// assembly.Spec.Containers = []v1.Container{
	// 	{Name: "ctr", Resources: v1.ResourceRequirements{Limits: limits, Requests: requests}},
	// }
	return assembly
}

func BuildWithID(id string, desiredHost map[string]string) *buildapi.Build {
	return &buildapi.Build{
		ObjectMeta: metav1.ObjectMeta{
			Name: id,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind: "AssemblyFactory",
					UID:  "101",
				},
			},
		},
		Metadata: map[string]string{"rioos_sh_scheduled_node": ""},
		Status: buildapi.BuildStatus{
			Phase: buildapi.BuildPhaseNew,
		},
	}
}

func deletingBuild(id string) *buildapi.Build {
	deletionTimestamp := metav1.Now().String()
	return &buildapi.Build{
		ObjectMeta: metav1.ObjectMeta{
			Name:      id,
			DeletedAt: deletionTimestamp,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind: "AssemblyFactory",
					UID:  "101",
				},
			}},
		Metadata: map[string]string{"rioos_sh_scheduled_node": ""},
		Status: buildapi.BuildStatus{
			Phase: buildapi.BuildPhaseNew,
		},
	}
}

func ServiceWithID(id string, desiredHost map[string]string) *v1.Service {
	return &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name: id,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind: "AssemblyFactory",
					UID:  "101",
				},
			}},
		Metadata: map[string]string{"rioos_sh_scheduled_node": ""},
		Status: v1.ServiceStatus{
			Phase: v1.ServicePending,
		},
	}
}

func deletingService(id string) *v1.Service {
	deletionTimestamp := metav1.Now().String()
	return &v1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      id,
			DeletedAt: deletionTimestamp,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind: "AssemblyFactory",
					UID:  "101",
				},
			},
		},
		Metadata: map[string]string{"rioos_sh_scheduled_node": ""},
		Status: v1.ServiceStatus{
			Phase: v1.ServicePending,
		},
	}
}

type mockScheduler struct {
	machine string
	err     error
}

func (es mockScheduler) Schedule(factory *v1.CommonFactory, ml algorithm.NodeLister) (string, error) {
	return es.machine, es.err
}

func (es mockScheduler) Predicates() map[string]algorithm.FitPredicate {
	return nil
}
func (es mockScheduler) Prioritizers() []algorithm.PriorityConfig {
	return nil
}

func TestAssemblyScheduler(t *testing.T) {

	eventBroadcaster := record.NewBroadcaster()

	eventBroadcaster.StartLogging(t.Logf).Stop()

	errS := errors.New("Failed to scheduler")

	testNode := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}

	table := []struct {
		sendAssembly          *v1.Assembly
		algo                  algorithm.ScheduleAlgorithm
		expectErrorAssembly   *v1.Assembly
		expectAssumedAssembly *v1.Assembly
		expectError           error
		eventReason           string
	}{
		{
			sendAssembly: assemblyWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			algo:         mockScheduler{testNode.Name, nil},
			expectAssumedAssembly: assemblyWithID("foo", map[string]string{"rioos_sh_scheduled_node": testNode.Name}),
			eventReason:           "Scheduled",
		}, {
			sendAssembly:        assemblyWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			algo:                mockScheduler{testNode.Name, errS},
			expectError:         errS,
			expectErrorAssembly: assemblyWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			eventReason:         "FailedScheduling",
		}, {
			sendAssembly: deletingAssembly("foo"),
			algo:         mockScheduler{"", nil},
			eventReason:  "FailedScheduling",
		},
	}

	for i, item := range table {
		var gotError error
		var gotAssembly *v1.Assembly
		var gotAssumedAssembly *v1.Assembly
		client := &fake.Clientset{}
		recorder := eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "scheduler"})
		configurator := &FakeConfigurator{
			Config: &Config{
				SchedulerCache: &schedulertesting.FakeCache{
					AssumeFunc: func(obj interface{}) {
						gotAssumedAssembly = obj.(*v1.Assembly)
					},
				},
				NodeLister: schedulertesting.FakeNodeLister(
					[]*v1.Node{&testNode},
				),
				Algorithm: item.algo,
				Managers: map[string]SchedulerManager{
					apihelpers.KindAssembly: new(AssemblyScheduler).New(
						client,
						&fakeAssemblyConditionUpdater{},
						func() *v1.Assembly {
							return item.sendAssembly
						},
						func() bool {
							return true
						},
						func(p *v1.Assembly, err error) {
							gotAssembly = p
							gotError = err
						},
						recorder,
					),
				},
				Recorder:  recorder,
				ApiClient: client,
			},
		}

		s, _ := NewFromConfigurator(configurator, nil...)
		sched := s.config.Managers[apihelpers.KindAssembly]
		sched.Run(s)
		sched.schedule()
		// called := make(chan struct{})

		// events := eventBroadcaster.StartEventWatcher(func(e *clientv1.Event) {
		// 	if e, a := item.eventReason, e.Reason; e != a {
		// 		t.Errorf("%v: expected %v, got %v", i, e, a)
		// 	}
		// 	close(called)
		// })

		// <-called

		if gotAssumedAssembly == nil && (i != 1 && i != 2) {
			t.Errorf("%v: assumed Assembly: got %v", i, gotAssumedAssembly)
		}

		if e, a := gotAssumedAssembly, v1.AssemblyScheduled; e != nil && e.Status.Phase != a {
			t.Errorf("%v: assumed assembly: got %v", i, e)
		}

		// if e, a := gotError, item.expectError; e != a {
		// 	t.Errorf("%v: error: got %v", i, e)
		// }

		// events.Stop()

	}
}

func TestServiceScheduler(t *testing.T) {

	eventBroadcaster := record.NewBroadcaster()

	eventBroadcaster.StartLogging(t.Logf).Stop()

	errS := errors.New("Failed to scheduler")

	testNode := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}

	table := []struct {
		sendService          *v1.Service
		algo                 algorithm.ScheduleAlgorithm
		expectErrorService   *v1.Service
		expectAssumedService *v1.Service
		expectError          error
		eventReason          string
	}{
		{
			sendService:          ServiceWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			algo:                 mockScheduler{testNode.Name, nil},
			expectAssumedService: ServiceWithID("foo", map[string]string{"rioos_sh_scheduled_node": testNode.Name}),
			eventReason:          "Scheduled",
		}, {
			sendService:        ServiceWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			algo:               mockScheduler{testNode.Name, errS},
			expectError:        errS,
			expectErrorService: ServiceWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			eventReason:        "FailedScheduling",
		}, {
			sendService: deletingService("foo"),
			algo:        mockScheduler{"", nil},
			eventReason: "FailedScheduling",
		},
	}

	for i, item := range table {
		// var gotError error
		// var gotService *v1.Assembly
		var gotAssumedService *v1.Service
		client := &fake.Clientset{}
		recorder := eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "scheduler"})

		configurator := &FakeConfigurator{
			Config: &Config{
				SchedulerCache: &schedulertesting.FakeCache{
					AssumeFunc: func(obj interface{}) {
						gotAssumedService = obj.(*v1.Service)
					},
				},
				NodeLister: schedulertesting.FakeNodeLister(
					[]*v1.Node{&testNode},
				),
				Algorithm: item.algo,
				Managers: map[string]SchedulerManager{
					apihelpers.KindService: new(ServiceScheduler).New(
						client,
						func() *v1.Service {
							return item.sendService
						},
						func() bool {
							return true
						},
						// func(p *v1.Assembly, err error) {
						// 	gotService = p
						// 	gotError = err
						// },
						recorder,
					),
				},
				Recorder:  recorder,
				ApiClient: client,
			},
		}

		s, _ := NewFromConfigurator(configurator, nil...)
		sched := s.config.Managers[apihelpers.KindService]
		sched.Run(s)
		sched.schedule()
		// called := make(chan struct{})

		// events := eventBroadcaster.StartEventWatcher(func(e *clientv1.Event) {
		// 	if e, a := item.eventReason, e.Reason; e != a {
		// 		t.Errorf("%v: expected %v, got %v", i, e, a)
		// 	}
		// 	close(called)
		// })

		// <-called

		if gotAssumedService == nil && (i != 1 && i != 2) {
			t.Errorf("%v: assumed Service: got %v", i, gotAssumedService)
		}

		if e, a := gotAssumedService, v1.ServiceScheduled; e != nil && e.Status.Phase != a {
			t.Errorf("%v: assumed Service: got %v", i, e)
		}

		// if e, a := gotError, item.expectError; e != a {
		// 	t.Errorf("%v: error: got %v", i, e)
		// }

		// events.Stop()

	}
}

func TestBuildScheduler(t *testing.T) {

	eventBroadcaster := record.NewBroadcaster()

	eventBroadcaster.StartLogging(t.Logf).Stop()

	errS := errors.New("Failed to scheduler")

	testNode := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}

	table := []struct {
		sendBuild          *buildapi.Build
		algo               algorithm.ScheduleAlgorithm
		expectErrorBuild   *buildapi.Build
		expectAssumedBuild *buildapi.Build
		expectError        error
		eventReason        string
	}{
		{
			sendBuild:          BuildWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			algo:               mockScheduler{testNode.Name, nil},
			expectAssumedBuild: BuildWithID("foo", map[string]string{"rioos_sh_scheduled_node": testNode.Name}),
			eventReason:        "Scheduled",
		}, {
			sendBuild:        BuildWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			algo:             mockScheduler{testNode.Name, errS},
			expectError:      errS,
			expectErrorBuild: BuildWithID("foo", map[string]string{"rioos_sh_scheduled_node": ""}),
			eventReason:      "FailedScheduling",
		}, {
			sendBuild:   deletingBuild("foo"),
			algo:        mockScheduler{"", nil},
			eventReason: "FailedScheduling",
		},
	}

	for i, item := range table {
		// var gotError error
		// var gotBuild *v1.Assembly
		var gotAssumedBuild *buildapi.Build
		client := &fake.Clientset{}
		recorder := eventBroadcaster.NewRecorder(api.Scheme, clientv1.EventSource{Component: "scheduler"})

		configurator := &FakeConfigurator{
			Config: &Config{
				SchedulerCache: &schedulertesting.FakeCache{
					AssumeFunc: func(obj interface{}) {
						gotAssumedBuild = obj.(*buildapi.Build)
					},
				},
				NodeLister: schedulertesting.FakeNodeLister(
					[]*v1.Node{&testNode},
				),
				Algorithm: item.algo,
				Managers: map[string]SchedulerManager{
					apihelpers.KindBuild: new(BuildScheduler).New(
						client,
						func() *buildapi.Build {
							return item.sendBuild
						},
						func() bool {
							return true
						},
						// func(p *v1.Assembly, err error) {
						// 	gotBuild = p
						// 	gotError = err
						// },
						recorder,
					),
				},

				Recorder:  recorder,
				ApiClient: client,
			},
		}

		s, _ := NewFromConfigurator(configurator, nil...)
		sched := s.config.Managers[apihelpers.KindBuild]
		sched.Run(s)
		sched.schedule()
		// called := make(chan struct{})

		// events := eventBroadcaster.StartEventWatcher(func(e *clientv1.Event) {
		// 	if e, a := item.eventReason, e.Reason; e != a {
		// 		t.Errorf("%v: expected %v, got %v", i, e, a)
		// 	}
		// 	close(called)
		// })
		// <-called

		if gotAssumedBuild == nil && (i != 1 && i != 2) {
			t.Errorf("%v: assumed Build: got %v", i, gotAssumedBuild)
		}

		if e, a := gotAssumedBuild, buildapi.BuildPhaseScheduled; e != nil && e.Status.Phase != a {
			t.Errorf("%v: assumed Build: got %v", i, e)
		}

		// if e, a := gotError, item.expectError; e != a {
		// 	t.Errorf("%v: error: got %v", i, e)
		// }

		// events.Stop()

	}
}

/*func TestSchedulerNoPhantomAssemblyAfterExpire(t *testing.T) {
	stop := make(chan struct{})
	defer close(stop)
	queuedAssemblyStore := clientcache.NewFIFO(clientcache.MetaAccountKeyFunc)
	scache := schedulercache.New(100*time.Millisecond, stop)
	assembly := assemblyWithPort("assembly.Name", map[string]string{"rioos_sh_scheduled_node": ""}, 8080)
	node := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}
	scache.AddNode(&node)
	nodeLister := schedulertesting.FakeNodeLister([]*v1.Node{&node})
	predicateMap := map[string]algorithm.FitPredicate{"AssemblyFitsHostPorts": predicates.AssemblyFitsHostPorts}
	scheduler, bindingChan, _ := setupTestSchedulerWithOneAssemblyOnNode(t, queuedAssemblyStore, scache, nodeLister, predicateMap, assembly, &node)

	waitAssemblyExpireChan := make(chan struct{})
	timeout := make(chan struct{})
	go func() {
		for {
			select {
			case <-timeout:
				return
			default:
			}
			assemblys, err := scache.ListAssembly(labels.Everything())
			if err != nil {
				t.Fatalf("cache.List failed: %v", err)
			}
			if len(assemblys) == 0 {
				close(waitAssemblyExpireChan)
				return
			}
			time.Sleep(100 * time.Millisecond)
		}
	}()
	// waiting for the assumed assembly to expire
	select {
	case <-waitAssemblyExpireChan:
	case <-time.After(wait.ForeverTestTimeout):
		close(timeout)
		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
	}

	// We use conflicted assembly ports to incur fit predicate failure if first assembly not removed.
	secondAssembly := assemblyWithPort("bar", map[string]string{"rioos_sh_scheduled_node": ""}, 8080)
	queuedAssemblyStore.Add(secondAssembly)
	scheduler.schedule()
	select {
	case b := <-bindingChan:
		expectBinding := &v1.Binding{
			ObjectMeta: metav1.ObjectMeta{Name: "bar"},
			Target:     v1.ObjectReference{Kind: "Node", Name: node.Name},
		}
		if !reflect.DeepEqual(expectBinding, b) {
			t.Errorf("binding want=%v, get=%v", expectBinding, b)
		}
	case <-time.After(wait.ForeverTestTimeout):
		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
	}
}

func TestSchedulerNoPhantomAssemblyAfterDelete(t *testing.T) {
	stop := make(chan struct{})
	defer close(stop)
	queuedAssemblyStore := clientcache.NewFIFO(clientcache.MetaAccountKeyFunc)
	scache := schedulercache.New(10*time.Minute, stop)
	firstAssembly := assemblyWithPort("assembly.Name", map[string]string{"rioos_sh_scheduled_node": ""}, 8080)
	node := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}
	scache.AddNode(&node)
	nodeLister := schedulertesting.FakeNodeLister([]*v1.Node{&node})
	predicateMap := map[string]algorithm.FitPredicate{"AssemblyFitsHostPorts": predicates.AssemblyFitsHostPorts}
	scheduler, bindingChan, errChan := setupTestSchedulerWithOneAssemblyOnNode(t, queuedAssemblyStore, scache, nodeLister, predicateMap, firstAssembly, &node)

	// We use conflicted assembly ports to incur fit predicate failure.
	secondAssembly := assemblyWithPort("bar", map[string]string{"rioos_sh_scheduled_node": ""}, 8080)
	queuedAssemblyStore.Add(secondAssembly)
	// queuedAssemblyStore: [bar:8080]
	// cache: [(assumed)foo:8080]

	scheduler.schedule()
	select {
	case err := <-errChan:
		expectErr := &core.FitError{
			CommonFactory:  helperv2.AssemblyFactoryToCommonFactory(secondAssembly.Spec.AssemblyFactory),
			FailedPredicates: core.FailedPredicateMap{node.Name: []algorithm.PredicateFailureReason{predicates.ErrAssemblyNotFitsHostPorts}},
		}
		if !reflect.DeepEqual(expectErr, err) {
			t.Errorf("err want=%v, get=%v", expectErr, err)
		}
	case <-time.After(wait.ForeverTestTimeout):
		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
	}

	// We mimic the workflow of cache behavior when a assembly is removed by user.
	// Note: if the schedulercache timeout would be super short, the first assembly would expire
	// and would be removed itself (without any explicit actions on schedulercache). Even in that case,
	// explicitly AddAssembly will as well correct the behavior.
	firstAssembly.Metadata[v1.RioosAssemblyNode] = node.Name
	if err := scache.AddAssembly(firstAssembly); err != nil {
		t.Fatalf("err: %v", err)
	}
	if err := scache.RemoveAssembly(firstAssembly); err != nil {
		t.Fatalf("err: %v", err)
	}

	queuedAssemblyStore.Add(secondAssembly)
	scheduler.schedule()
	select {
	case b := <-bindingChan:
		expectBinding := &v1.Binding{
			ObjectMeta: metav1.ObjectMeta{Name: "bar"},
			Target:     v1.ObjectReference{Kind: "Node", Name: node.Name},
		}
		if !reflect.DeepEqual(expectBinding, b) {
			t.Errorf("binding want=%v, get=%v", expectBinding, b)
		}
	case <-time.After(wait.ForeverTestTimeout):
		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
	}
}

// Scheduler should preserve predicate constraint even if binding was longer
// than cache ttl
func TestSchedulerErrorWithLongBinding(t *testing.T) {
	stop := make(chan struct{})
	defer close(stop)

	firstAssembly := assemblyWithPort("foo", map[string]string{"rioos_sh_scheduled_node": ""}, 8080)
	conflictAssembly := assemblyWithPort("bar", map[string]string{"rioos_sh_scheduled_node": ""}, 8080)
	assemblys := map[string]*v1.Assembly{firstAssembly.Name: firstAssembly, conflictAssembly.Name: conflictAssembly}
	for _, test := range []struct {
		Expected        map[string]bool
		CacheTTL        time.Duration
		BindingDuration time.Duration
	}{
		{
			Expected:        map[string]bool{firstAssembly.Name: true},
			CacheTTL:        100 * time.Millisecond,
			BindingDuration: 300 * time.Millisecond,
		},
		{
			Expected:        map[string]bool{firstAssembly.Name: true},
			CacheTTL:        10 * time.Second,
			BindingDuration: 300 * time.Millisecond,
		},
	} {
		queuedAssemblyStore := clientcache.NewFIFO(clientcache.MetaAccountKeyFunc)
		scache := schedulercache.New(test.CacheTTL, stop)

		node := v1.Node{ObjectMeta: metav1.ObjectMeta{Name: "machine1"}}
		scache.AddNode(&node)

		nodeLister := schedulertesting.FakeNodeLister([]*v1.Node{&node})
		predicateMap := map[string]algorithm.FitPredicate{"AssemblyFitsHostPorts": predicates.AssemblyFitsHostPorts}

		scheduler, bindingChan := setupTestSchedulerLongBindingWithRetry(
			queuedAssemblyStore, scache, nodeLister, predicateMap, stop, test.BindingDuration)
		scheduler.Run()
		queuedAssemblyStore.Add(firstAssembly)
		queuedAssemblyStore.Add(conflictAssembly)

		resultBindings := map[string]bool{}
		waitChan := time.After(5 * time.Second)
		for finished := false; !finished; {
			select {
			case b := <-bindingChan:
				resultBindings[b.Name] = true
				p := assemblys[b.Name]
				p.Metadata[v1.RioosAssemblyNode] = b.Target.Name
				scache.AddAssembly(p)
			case <-waitChan:
				finished = true
			}
		}
		if !reflect.DeepEqual(resultBindings, test.Expected) {
			t.Errorf("Result binding are not equal to expected. %v != %v", resultBindings, test.Expected)
		}
	}
}

// queuedAssemblyStore: assemblys queued before processing.
// cache: scheduler cache that might contain assumed assemblys.
func setupTestSchedulerWithOneAssemblyOnNode(t *testing.T, queuedAssemblyStore *clientcache.FIFO, scache schedulercache.Cache,
	nodeLister schedulertesting.FakeNodeLister, predicateMap map[string]algorithm.FitPredicate, assembly *v1.Assembly, node *v1.Node) (*Scheduler, chan *v1.Binding, chan error) {

	scheduler, bindingChan, errChan := setupTestScheduler(queuedAssemblyStore, scache, nodeLister, predicateMap)

	queuedAssemblyStore.Add(assembly)
	// queuedAssemblyStore: [foo:8080]
	// cache: []

	scheduler.schedule()
	// queuedAssemblyStore: []
	// cache: [(assumed)foo:8080]

	select {
	case b := <-bindingChan:
		expectBinding := &v1.Binding{
			ObjectMeta: metav1.ObjectMeta{Name: assembly.Name},
			Target:     v1.ObjectReference{Kind: "Node", Name: node.Name},
		}
		if !reflect.DeepEqual(expectBinding, b) {
			t.Errorf("binding want=%v, get=%v", expectBinding, b)
		}
	case <-time.After(wait.ForeverTestTimeout):
		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
	}
	return scheduler, bindingChan, errChan
}

func TestSchedulerFailedSchedulingReasons(t *testing.T) {
	stop := make(chan struct{})
	defer close(stop)
	queuedAssemblyStore := clientcache.NewFIFO(clientcache.MetaAccountKeyFunc)
	scache := schedulercache.New(10*time.Minute, stop)

	// Design the baseline for the assemblys, and we will make nodes that dont fit it later.
	var cpu = int64(4)
	var mem = int64(500)
	assemblyWithTooBigResourceRequests := assemblyWithResources("bar", map[string]string{"rioos_sh_scheduled_node": ""}, v1.ResourceList{
		v1.ResourceCPU:    *(resource.NewQuantity(cpu, resource.DecimalSI)),
		v1.ResourceMemory: *(resource.NewQuantity(mem, resource.DecimalSI)),
	}, v1.ResourceList{
		v1.ResourceCPU:    *(resource.NewQuantity(cpu, resource.DecimalSI)),
		v1.ResourceMemory: *(resource.NewQuantity(mem, resource.DecimalSI)),
	})

	// create several nodes which cannot schedule the above assembly
	nodes := []*v1.Node{}
	for i := 0; i < 100; i++ {
		node := v1.Node{
			ObjectMeta: metav1.ObjectMeta{Name: fmt.Sprintf("machine%v", i)},
			Status: v1.NodeStatus{
				Capacity: v1.ResourceList{
					v1.ResourceCPU:       *(resource.NewQuantity(cpu/2, resource.DecimalSI)),
					v1.ResourceMemory:    *(resource.NewQuantity(mem/5, resource.DecimalSI)),
					v1.ResourceAssemblys: *(resource.NewQuantity(10, resource.DecimalSI)),
				},
				Allocatable: v1.ResourceList{
					v1.ResourceCPU:       *(resource.NewQuantity(cpu/2, resource.DecimalSI)),
					v1.ResourceMemory:    *(resource.NewQuantity(mem/5, resource.DecimalSI)),
					v1.ResourceAssemblys: *(resource.NewQuantity(10, resource.DecimalSI)),
				}},
		}
		scache.AddNode(&node)
		nodes = append(nodes, &node)
	}
	nodeLister := schedulertesting.FakeNodeLister(nodes)
	predicateMap := map[string]algorithm.FitPredicate{
		"AssemblyFitsResources": predicates.AssemblyFitsResources,
	}

	// Create expected failure reasons for all the nodes.  Hopefully they will get rolled up into a non-spammy summary.
	failedPredicatesMap := core.FailedPredicateMap{}
	for _, node := range nodes {
		failedPredicatesMap[node.Name] = []algorithm.PredicateFailureReason{
			predicates.NewInsufficientResourceError(v1.ResourceCPU, 4000, 0, 2000),
			predicates.NewInsufficientResourceError(v1.ResourceMemory, 500, 0, 100),
		}
	}
	scheduler, _, errChan := setupTestScheduler(queuedAssemblyStore, scache, nodeLister, predicateMap)

	queuedAssemblyStore.Add(assemblyWithTooBigResourceRequests)
	scheduler.schedule()
	select {
	case err := <-errChan:
		expectErr := &core.FitError{
			CommonFactory:  assemblyWithTooBigResourceRequests.Spec.AssemblyFactory,
			FailedPredicates: failedPredicatesMap,
		}
		if len(fmt.Sprint(expectErr)) > 150 {
			t.Errorf("message is too spammy ! %v ", len(fmt.Sprint(expectErr)))
		}
		if !reflect.DeepEqual(expectErr, err) {
			t.Errorf("\n err \nWANT=%+v,\nGOT=%+v", expectErr, err)
		}
	case <-time.After(wait.ForeverTestTimeout):
		t.Fatalf("timeout after %v", wait.ForeverTestTimeout)
	}
}

// queuedAssemblyStore: assemblys queued before processing.
// scache: scheduler cache that might contain assumed assemblys.
func setupTestScheduler(queuedAssemblyStore *clientcache.FIFO, scache schedulercache.Cache, nodeLister schedulertesting.FakeNodeLister, predicateMap map[string]algorithm.FitPredicate) (*Scheduler, chan *v1.Binding, chan error) {
	algo := core.NewGenericScheduler(
		scache,
		nil,
		predicateMap,
		algorithm.EmptyMetadataProducer,
		[]algorithm.PriorityConfig{},
		algorithm.EmptyMetadataProducer,
		[]algorithm.SchedulerExtender{})
	bindingChan := make(chan *v1.Binding, 1)
	errChan := make(chan error, 1)
	configurator := &FakeConfigurator{
		Config: &Config{
			SchedulerCache: scache,
			NodeLister:     nodeLister,
			Algorithm:      algo,
			Binder: fakeBinder{func(b *v1.Binding) error {
				bindingChan <- b
				return nil
			}},
			NextAssembly: func() *v1.Assembly {
				return clientcache.Pop(queuedAssemblyStore).(*v1.Assembly)
			},
			Error: func(p *v1.Assembly, err error) {
				errChan <- err
			},
			Recorder:                 &record.FakeRecorder{},
			AssemblyConditionUpdater: fakeAssemblyConditionUpdater{},
			ApiClient:                &fake.Clientset{},
		},
	}

	sched, _ := NewFromConfigurator(configurator, nil...)
	s.Run()
	return sched, bindingChan, errChan
}

func setupTestSchedulerLongBindingWithRetry(queuedAssemblyStore *clientcache.FIFO, scache schedulercache.Cache, nodeLister schedulertesting.FakeNodeLister, predicateMap map[string]algorithm.FitPredicate, stop chan struct{}, bindingTime time.Duration) (*Scheduler, chan *v1.Binding) {
	algo := core.NewGenericScheduler(
		scache,
		nil,
		predicateMap,
		algorithm.EmptyMetadataProducer,
		[]algorithm.PriorityConfig{},
		algorithm.EmptyMetadataProducer,
		[]algorithm.SchedulerExtender{})
	bindingChan := make(chan *v1.Binding, 2)
	configurator := &FakeConfigurator{
		Config: &Config{
			SchedulerCache: scache,
			NodeLister:     nodeLister,
			Algorithm:      algo,
			Binder: fakeBinder{func(b *v1.Binding) error {
				time.Sleep(bindingTime)
				bindingChan <- b
				return nil
			}},
			WaitForCacheSyncAssembly: func() bool {
				return true
			},
			NextAssembly: func() *v1.Assembly {
				return clientcache.Pop(queuedAssemblyStore).(*v1.Assembly)
			},
			Error: func(p *v1.Assembly, err error) {
				queuedAssemblyStore.AddIfNotPresent(p)
			},
			Recorder:                 &record.FakeRecorder{},
			AssemblyConditionUpdater: fakeAssemblyConditionUpdater{},
			StopEverything:           stop,
			ApiClient:                &fake.Clientset{},
		},
	}

	sched, _ := NewFromConfigurator(configurator, nil...)
	s.Run()
	return sched, bindingChan
}*/

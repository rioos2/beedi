/*Copyright (c) 2018 Rio Advancement Inc.*/

package assembly

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type fixture struct {
	t              *testing.T
	client         *fake.Clientset
	assemblyLister []*v1.Assembly
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{}
	f.t = t
	return f
}

func newService(name string, phase v1.AssemblyPhase) *v1.Assembly {
	return &v1.Assembly{
		Id: "001",
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "default"},
		Status: &v1.AssemblyStatus{
			Phase: phase,
		},
	}
}

func newAssembly(name string, phase v1.AssemblyPhase) *v1.Assembly {
	return &v1.Assembly{
		Id: "001",
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "default"},
		Status: &v1.AssemblyStatus{
			Phase: phase,
		},
	}
}

func defaultExternalAssembly() *v1.Assembly {
	return newService("001", v1.AssemblyStop)
}

func (f *fixture) newController() (*AssemblyController, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = &fake.Clientset{}

	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	assemblyInformer := informerFactory.Core().V1().Assemblys()

	controller := NewAssemblyController(assemblyInformer, f.client, 500)
	controller.assemblyListerSynced = map[string]cache.InformerSynced{
		"assembly": assemblyInformer.Informer().HasSynced,
	}
		controller.eventRecorder = record.NewFakeRecorder(100)
	for _, as := range f.assemblyLister {
		informerFactory.Core().V1().Assemblys().Informer().GetIndexer().Add(as)
	}
	f.client.ClearActions() // ignore any client calls made in init()

	return controller, f.client, informerFactory
}

func TestGoodSyncService(t *testing.T) {
	f := newFixture(t)
	defaultAssembly := defaultExternalAssembly()
	f.assemblyLister = append(f.assemblyLister, defaultAssembly)
	controller, _, _ := f.newController()
	err := controller.syncAssembly(defaultAssembly.ObjectMeta.Namespace + "/" + defaultAssembly.ObjectMeta.Name)
	if err != nil {
		t.Fatalf("Error while call syncAssembly, Err:%#v", err)
	}
}

func TestHandleFailer(t *testing.T) {
	f := newFixture(t)
	defaultAssembly := newAssembly("test-123", v1.AssemblyFailed)
	f.assemblyLister = append(f.assemblyLister, defaultAssembly)
	controller, _, _ := f.newController()
	f.client.AddReactor("create", "jobs", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		obj := &jobv1.Job{}
		return true, obj, nil
	})
	f.client.AddReactor("update", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		obj := &v1.Assembly{}
		return true, obj, nil
	})

	err := controller.syncAssembly(defaultAssembly.ObjectMeta.Namespace + "/" + defaultAssembly.ObjectMeta.Name)
	assert.NoError(t, err)
	actions := f.client.Actions()
	require.Len(t, actions, 1)
	require.True(t, actions[0].Matches("update", "assemblys"))
	require.Equal(t, actions[0].GetSubresource(), "status")
}

func TestHandleFailerUnknownPhase(t *testing.T) {
	f := newFixture(t)
	defaultAssembly := newAssembly("test-123", v1.AssemblyFailed)
	defaultAssembly.Status.Conditions = []v1.AssemblyCondition{
		{
			ConditionType: v1.BluePrintReady,
			Status:        v1.ConditionFalse,
		},
	}
	f.assemblyLister = append(f.assemblyLister, defaultAssembly)
	controller, _, _ := f.newController()
	controller.init()
	f.client.AddReactor("create", "jobs", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		obj := &jobv1.Job{}
		return true, obj, nil
	})
	f.client.AddReactor("update", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		obj := &v1.Assembly{}
		return true, obj, nil
	})

	err := controller.syncAssembly(defaultAssembly.ObjectMeta.Namespace + "/" + defaultAssembly.ObjectMeta.Name)
	assert.NoError(t, err)
	actions := f.client.Actions()
	for i, action := range actions {
		fmt.Printf("action [%d] %#v", i, action)
	}
	require.Len(t, actions, 1)
	require.True(t, actions[0].Matches("update", "assemblys"))
	require.Equal(t, actions[0].GetSubresource(), "status")
}

func TestAllLifeCycleOperation(t *testing.T) {
	table := &v1.AssemblyList{
		Items: []v1.Assembly{
			{
				Id: "002",
				ObjectMeta: metav1.ObjectMeta{
					Name:      "002",
					Namespace: "default"},
				Status: &v1.AssemblyStatus{
					Phase: v1.AssemblyStart,
				},
			},
			{
				Id: "003",
				ObjectMeta: metav1.ObjectMeta{
					Name:      "003",
					Namespace: "defaulttwo"},
				Status: &v1.AssemblyStatus{
					Phase: v1.AssemblyStop,
				},
			},
			{
				Id: "004",
				ObjectMeta: metav1.ObjectMeta{
					Name:      "004",
					Namespace: "defaulttwo"},
				Status: &v1.AssemblyStatus{
					Phase: v1.AssemblyReboot,
				},
			},
			{
				Id: "005",
				ObjectMeta: metav1.ObjectMeta{
					Name:      "005",
					Namespace: "defaultthree"},
				Status: &v1.AssemblyStatus{
					Phase: v1.AssemblyForceStop,
				},
			},
		},
	}
	f := newFixture(t)
	for _, as := range table.Items {
		f.assemblyLister = append(f.assemblyLister, &as)
		controller, _, _ := f.newController()
		if err := controller.syncAssembly(as.ObjectMeta.Namespace + "/" + as.ObjectMeta.Name); err != nil {
			t.Fatalf("Error while call syncAssembly, Err:%#v", err)

		}
	}
}

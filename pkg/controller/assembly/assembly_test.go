/*Copyright 2017 The Rioos Authors.*/

package assembly

import (
	// "fmt"
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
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

func defaultExternalAssembly() *v1.Assembly {

	return newService("001", v1.AssemblyStop)

}

func alwaysReady() bool { return true }

func (f *fixture) newController() (*AssemblyController, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = &fake.Clientset{}

	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	assemblyInformer := informerFactory.Core().V1().Assemblys()

	controller := NewAssemblyController(assemblyInformer, f.client, 500)
	controller.assemblyListerSynced = alwaysReady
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

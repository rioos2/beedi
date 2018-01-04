/*Copyright 2017 The Rioos Authors.*/

package planfactory

import (
	// "fmt"
	"testing"

  core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
  "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
  sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
  "github.com/stretchr/testify/assert"
  "github.com/stretchr/testify/require"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type fixture struct {
	t              *testing.T
	client         *fake.Clientset
	planLister     []*v1.PlanFactory
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{}
	f.t = t
	return f
}

func newService(name string, phase v1.PlanPhase) *v1.PlanFactory {
	return &v1.PlanFactory{
		Id: "001",
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "default"},
		Status: &v1.PlanStatus{
			Phase: phase,
		},
	}
}

func defaultExternalPlan() *v1.PlanFactory {
	return newService("001", v1.PlanSyncPending)
}

func alwaysReady() bool { return true }

func (f *fixture) newController() (*PlanController, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = prepareTestClient(f.t)
	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	planInformer := informerFactory.Core().V1().Plans()

	controller := NewPlanController(planInformer, f.client)
	controller.planListerSynced = alwaysReady
	controller.eventRecorder = record.NewFakeRecorder(100)
	for _, as := range f.planLister {
		informerFactory.Core().V1().Plans().Informer().GetIndexer().Add(as)
	}
	f.client.ClearActions() // ignore any client calls made in init()

	return controller, f.client, informerFactory
}

func TestGoodSyncPlan(t *testing.T) {
	f := newFixture(t)
	defaultPlan := defaultExternalPlan()
	f.planLister = append(f.planLister, defaultPlan)
	controller, _, _ := f.newController()
	err := controller.syncPlan(defaultPlan.ObjectMeta.Namespace + "/" + defaultPlan.ObjectMeta.Name)
  assert.NoError(t, err)
  actions := f.client.Actions()
  require.Len(t, actions, 2)
}

func testStorageList() *sv1.StorageList {
  storageName1 := "stg1001"
  storageName2 := "stg1002"
  namespace := "rioos-test"
 return  &sv1.StorageList{
    Items: []sv1.Storage{
      {
        ObjectMeta: metav1.ObjectMeta{
          Name:      storageName2,
          Namespace: namespace,
          SelfLink:  "api/v1/" + "/storages/" + storageName1,
          OwnerReferences: []metav1.OwnerReference{},
        },
        Id: storageName1,
        Type: sv1.StorageNFS,
        StorageInfo: &sv1.StorageSettings{
          Disks: []sv1.Disk{
            {
              Disk: "sdb1",
              Type: "",
              Mounted: "/tmp/storage1",
              Size: "453 GiB",
              UsedSize: "640 GiB",
            },
            {
              Disk: "sdb2",
              Type: "",
              Mounted: "/tmp/storage2",
              Size: "25 GiB",
              UsedSize: "24 GiB",
            },
          },
        },
        Status: &sv1.Status{
          Phase: sv1.StorageReady,
        },
      },
      {
        ObjectMeta: metav1.ObjectMeta{
          Name:      storageName2,
          Namespace: namespace,
          SelfLink:  "api/v1/" + "/storages/" + storageName2,
          OwnerReferences: []metav1.OwnerReference{},
        },
        Id: "stg1002",
        Type: sv1.LocalStorage,
        StorageInfo: &sv1.StorageSettings{
          Disks: []sv1.Disk{
            {
              Disk: "sda1",
              Type: "",
              Mounted: "/tmp/storage1",
              Size: "653 GiB",
              UsedSize: "640 GiB",
            },
            {
              Disk: "sda2",
              Type: "",
              Mounted: "/tmp/storage2",
              Size: "65 GiB",
              UsedSize: "64 GiB",
            },
          },
        },
        Status: &sv1.Status{
          Phase: sv1.StorageNotReady,
        },
      },
    },
  }
}


func TestAllPhaseOperation(t *testing.T) {
  // expectedaction count for the planfactory
	table := map[int]v1.PlanFactory{
		0: v1.PlanFactory{
				Id: "002",
				ObjectMeta: metav1.ObjectMeta{
					Name:      "002",
					Namespace: "default"},
				Status: &v1.PlanStatus{
					Phase: v1.PlanReady,
				},
			},
		// 1: v1.PlanFactory{
		// 		Id: "004",
		// 		ObjectMeta: metav1.ObjectMeta{
		// 			Name:      "004",
		// 			Namespace: "defaulttwo"},
		// 		Status: &v1.PlanStatus{
		// 			Phase: v1.PlanSyncInitializing,
		// 		},
		// 	},
		2: v1.PlanFactory{
				Id: "005",
				ObjectMeta: metav1.ObjectMeta{
					Name:      "005",
					Namespace: "defaultthree"},
				Status: &v1.PlanStatus{
					Phase: v1.PlanSyncPending,
				},
			},
		}
	f := newFixture(t)
	for count, as := range table {
		f.planLister = append(f.planLister, &as)
		controller, _, _ := f.newController()
		err := controller.syncPlan(as.ObjectMeta.Namespace + "/" + as.ObjectMeta.Name)
    assert.NoError(t, err)
    // assert.NoError(t, storlet.updateStorageStatus(fakeStorage))
    actions := f.client.Actions()
    require.Len(t, actions, count)

	}
}

func  prepareTestClient(t *testing.T) (*fake.Clientset) {
	namespace := "test-namespace"
	jobName := "test-job"
	// assemblyNamePrefix := "test-assembly"
  // userAccount := "info@riocorp.io"
	// TODO: also test with TargetSelector
	// selector := map[string]string{"name": assemblyNamePrefix}


	fakeClient := &fake.Clientset{}
	fakeClient.AddReactor("list", "storages", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		// tc.Lock()
		// defer tc.Unlock()

		obj := testStorageList()

		return true, obj, nil
	})

	// fakeWatch := watch.NewFake()
	// fakeClient.AddWatchReactor("*", core.DefaultWatchReactor(fakeWatch, nil))

	return fakeClient
}

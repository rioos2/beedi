/*Copyright 2017 The Rioos Authors.*/

package storlet

import (
	// "fmt"
	"testing"

	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type fixture struct {
	t          *testing.T
	client     *fake.Clientset
	jobLister  []*jobv1.Job
}

const (
	api_version_corev1 = "v1"
)

func newFixture(t *testing.T) *fixture {
	f := &fixture{}
	f.t = t
	return f
}

func newService(name, stg string, phase jobv1.JobPhase) *jobv1.Job {
	return &jobv1.Job{
		Id: "001",
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "rioos-test",
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:       "PlanFactory",
					Name:       "test-plan-1",
					UID:        "pln1001",
					APIVersion:  api_version_corev1,
				},
			},
		},
		Spec: &jobv1.Spec{
			NodeID: stg,
		},
		Status: &jobv1.JobStatus{
			Phase: phase,
		},
	}
}

func defaultExternalPlanJob() *jobv1.Job {
	return newService("001", "stg1001", jobv1.JobPending)
}

func alwaysReady() bool { return true }

func (f *fixture) newController() (*JobManager, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = prepareTestClient(f.t)
	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	jobInformer := informerFactory.Job().V1().Jobs()

	controller, err := NewJobManager(jobInformer, nil, f.client, "192.168.2.100")
	assert.NoError(f.t, err)
	controller.planListerSynced = alwaysReady
	// controller.eventRecorder = record.NewFakeRecorder(100)
	for _, as := range f.jobLister {
		informerFactory.Job().V1().Jobs().Informer().GetIndexer().Add(as)
	}
	f.client.ClearActions() // ignore any client calls made in init()

	return controller, f.client, informerFactory
}

func TestSyncPlanJobSuccess(t *testing.T) {
	f := newFixture(t)
	defaultPlanJob := defaultExternalPlanJob()
	f.jobLister = append(f.jobLister, defaultPlanJob)
	controller, _, _ := f.newController()
	err := controller.syncStorageJob(defaultPlanJob.ObjectMeta.Namespace + "/" + defaultPlanJob.ObjectMeta.Name)
	assert.NoError(t, err)
	actions := f.client.Actions()
	require.Len(t, actions, 2)
}

func testPlanGet() *corev1.PlanFactory {
	return &corev1.PlanFactory{
    ObjectMeta: metav1.ObjectMeta{
      Name: "rioos_system/ubuntu",
    },
      Id:       "pln1001",
      Category: "virtualmachine",
      Version:  "16.04",
    }
}

func testStorageGet() *sv1.Storage {
	storageName := "stg1001"
	return &sv1.Storage{
		ObjectMeta: metav1.ObjectMeta{
			Name:            storageName,
			Namespace:       "rioos-test",
			SelfLink:        "api/v1/" + "/storages/" + storageName,
			OwnerReferences: []metav1.OwnerReference{},
		},
		Id:   storageName,
		Type: sv1.LocalStorage,
		StorageInfo: &sv1.StorageSettings{
			Disks: []sv1.Disk{
				{
					Disk:     "sdb1",
					Type:     "",
					Mounted:  "/tmp/storage1",
					Size:     "453 GiB",
					UsedSize: "640 GiB",
				},
				{
					Disk:     "sdb2",
					Type:     "",
					Mounted:  "/tmp/storage2",
					Size:     "25 GiB",
					UsedSize: "24 GiB",
				},
			},
		},
		Status: &sv1.Status{
			Phase: sv1.StorageReady,
		},
	}
}

func testStoragePoolList() *sv1.StoragePoolList {
	storageConnector1 := "stg1001"
	storageConnector2 := "stg1002"
	storageName1 := "stgPool1001"
	storageName2 := "stgPool1002"
	namespace := "rioos-test"
	return &sv1.StoragePoolList{
		Items: []sv1.StoragePool{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:            storageName1,
					Namespace:       namespace,
					SelfLink:        "api/v1/" + "/storages/" + storageName1,
					OwnerReferences: []metav1.OwnerReference{},
				},
				Id:          storageName1,
				ConnectorId: storageConnector2,
				StorageInfo: &sv1.StorageSettings{
					Disks: []sv1.Disk{
						{
							Disk:     "sdb1",
							Type:     "",
							Mounted:  "/tmp/storage1",
							Size:     "453 GiB",
							UsedSize: "640 GiB",
						},
						{
							Disk:     "sdb2",
							Type:     "",
							Mounted:  "/tmp/storage2",
							Size:     "25 GiB",
							UsedSize: "24 GiB",
						},
					},
				},
				Status: &sv1.Status{
					Phase: sv1.StoragePoolReady,
					Conditions: []sv1.Condition{
						{
							ConditionType:   sv1.DiskClusterReady,
							Status: sv1.ConditionFalse,
						},
					},
				},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:            storageName2,
					Namespace:       namespace,
					SelfLink:        "api/v1/" + "/storages/" + storageName2,
					OwnerReferences: []metav1.OwnerReference{},
				},
				Id:          storageName2,
				ConnectorId: storageConnector1,
				StorageInfo: &sv1.StorageSettings{
					Disks: []sv1.Disk{
						{
							Disk:     "sda1",
							Type:     "",
							Mounted:  "/tmp/storage1",
							Size:     "653 GiB",
							UsedSize: "640 GiB",
						},
						{
							Disk:     "sda2",
							Type:     "",
							Mounted:  "/tmp/storage2",
							Size:     "65 GiB",
							UsedSize: "64 GiB",
						},
					},
				},
				Status: &sv1.Status{
					Phase: sv1.StorageNotReady,
					Conditions: []sv1.Condition{
						{
							ConditionType:   sv1.DiskClusterReady,
							Status: sv1.ConditionTrue,
						},
					},
				},
			},
		},
	}
}

func prepareTestClient(t *testing.T) *fake.Clientset {
	// assemblyNamePrefix := "test-assembly"
	// userAccount := "info@riocorp.io"
	// TODO: also test with TargetSelector
	// selector := map[string]string{"name": assemblyNamePrefix}

	fakeClient := &fake.Clientset{}
	fakeClient.AddReactor("get", "storages", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		// tc.Lock()
		// defer tc.Unlock()

		obj := testStorageGet()

		return true, obj, nil
	})

	fakeClient.AddReactor("list", "storagespool", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		// tc.Lock()
		// defer tc.Unlock()

		obj := testStoragePoolList()

		return true, obj, nil
	})

  fakeClient.AddReactor("get", "plans", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		// tc.Lock()
		// defer tc.Unlock()

		obj := testPlanGet()

		return true, obj, nil
	})
	// fakeWatch := watch.NewFake()
	// fakeClient.AddWatchReactor("*", core.DefaultWatchReactor(fakeWatch, nil))

	return fakeClient
}

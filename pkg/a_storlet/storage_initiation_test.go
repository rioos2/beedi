/* Copyright (c) 2017 The RioCorp. */

package storlet

import (
	"fmt"
	"testing"
  "encoding/json"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"k8s.io/api/storage/v1"
	// apiequality "k8s.io/apimachinery/pkg/api/equality"
	// apierrors "k8s.io/apimachinery/pkg/api/errors"
	// "k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/apimachinery/pkg/util/diff"
	// "k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/apimachinery/pkg/util/strategicpatch"
	// "k8s.io/apimachinery/pkg/util/uuid"
	// "k8s.io/apimachinery/pkg/util/wait"
	// core "k8s.io/client-go/testing"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
  "gitlab.com/rioos/beedi/pkg/util/mount"
  volumetest "gitlab.com/rioos/beedi/pkg/volume/testing"
  "gitlab.com/rioos/beedi/pkg/volume"
	// "gitlab.com/rioos/beedi/pkg/version"
	// "gitlab.com/rioos/beedi/pkg/volume/util/volumehelper"
)

const (
	testStorletHostname = "127.0.0.1"
	testStorletHostIP   = "127.0.0.1"
)

type TestStorlet struct {
	storlet          *StorletConnectorServer
  poolManager         *StorletPoolManager
  hsManager        *StorletHanshakeManager
	fakeAranClient   *fake.Clientset
	mounter          mount.Interface
	volumePlugin     *volumetest.FakeVolumePlugin
}



func TestUpdateNewStorletStatus(t *testing.T) {
	testStorlet := newTestStorlet(t, false)
	defer testStorlet.Cleanup()
	storlet := testStorlet.storlet
	storlet.apiStorageConnectors = map[v1.StorageType]*v1.Storage{
		v1.StorageNFS: &v1.Storage{Id: "123"},
	}
	aranClient := testStorlet.fakeAranClient
	existingStorage := v1.Storage{ObjectMeta: metav1.ObjectMeta{Name: testStorletHostname}}
	aranClient.ReactionChain = fake.NewSimpleClientset(&v1.StorageList{Items: []v1.Storage{existingStorage}}).ReactionChain
	expectedStorage := &v1.Storage{
		ObjectMeta: metav1.ObjectMeta{Name: testStorletHostname},
		Status: &v1.Status{
			Conditions: []v1.Condition{
				// {
				// 	Type:               v1.StorageOutOfDisk,
				// 	Status:             v1.ConditionFalse,
				// 	Reason:             "StorletHasSufficientDisk",
				// 	Message:            fmt.Sprintf("storlet has sufficient disk space available"),
				// 	// LastHeartbeatTime:  metav1.Time{},
				// 	// LastTransitionTime: metav1.Time{},
				// },
				// {
				// 	Type:               v1.StorageMemoryPressure,
				// 	Status:             v1.ConditionFalse,
				// 	Reason:             "StorletHasSufficientMemory",
				// 	Message:            fmt.Sprintf("storlet has sufficient memory available"),
				// 	// LastHeartbeatTime:  metav1.Time{},
				// 	// LastTransitionTime: metav1.Time{},
				// },
				// {
				// 	Type:               v1.StorageDiskPressure,
				// 	Status:             v1.ConditionFalse,
				// 	Reason:             "StorletHasNoDiskPressure",
				// 	Message:            fmt.Sprintf("storlet has no disk pressure"),
				// 	// LastHeartbeatTime:  metav1.Time{},
				// 	// LastTransitionTime: metav1.Time{},
				// },
				{
					ConditionType:      v1.StorageConditionReady,
					Status:             v1.ConditionTrue,
					Reason:             "StorletReady",
					Message:            fmt.Sprintf("storlet is posting ready status"),
					// LastHeartbeatTime:  metav1.Time{},
					// LastTransitionTime: metav1.Time{},
				},
			},
		},
    StorageInfo: &v1.StorageSettings{
      Disks: []v1.Disk{
        {
          Disk: "/dev/sda",
          Type: "disk",
          Mounted: "",
          Size: "470GB",
        },
        {
          Disk: "/dev/sda1",
          Type: "part",
          Mounted: "/",
          Size: "468.5GB",
        },
      },
    },
	}

	assert.Error(t, storlet.updateStorageStatus("123"))
	actions := aranClient.Actions()
  fmt.Println(expectedStorage)  // actions will have all api requests
	require.Len(t, actions, storageStatusUpdateRetry)
	require.True(t, actions[1].Matches("get", "storages"))
	require.Equal(t, actions[1].GetSubresource(), "")
  //
	// updatedStorage, err := applyStorageStatusPatch(&existingStorage, actions[1].(core.GetActionImpl).GetName())
	// assert.NoError(t, err)
	// for i, cond := range updatedStorage.Status.Conditions {
	// 	assert.False(t, cond.LastProbeTime.IsZero(), "LastHeartbeatTime for %v condition is zero", cond.Type)
	// 	assert.False(t, cond.LastTransitionTime.IsZero(), "LastTransitionTime for %v condition  is zero", cond.Type)
	// 	updatedStorage.Status.Conditions[i].LastProbeTime = metav1.Time{}
	// 	updatedStorage.Status.Conditions[i].LastTransitionTime = metav1.Time{}
	// }

	// Version skew workaround. See: https://github.com/rioos/rioos/issues/16961
	// assert.Equal(t, v1.StorageReady, updatedStorage.Status.Conditions[len(updatedStorage.Status.Conditions)-1].ConditionType, "NotReady should be last")
	// assert.True(t, apiequality.Semantic.DeepEqual(expectedStorage, updatedStorage), "%s", diff.ObjectDiff(expectedStorage, updatedStorage))
}

func applyStorageStatusPatch(originalStorage *v1.Storage, patch []byte) (*v1.Storage, error) {
	original, err := json.Marshal(originalStorage)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal original node %#v: %v", originalStorage, err)
	}
	updated, err := strategicpatch.StrategicMergePatch(original, patch, v1.Storage{})
	if err != nil {
		return nil, fmt.Errorf("failed to apply strategic merge patch %q on node %#v: %v",
			patch, originalStorage, err)
	}
	updatedStorage := &v1.Storage{}
	if err := json.Unmarshal(updated, updatedStorage); err != nil {
		return nil, fmt.Errorf("failed to unmarshal updated node %q: %v", updated, err)
	}
	return updatedStorage, nil
}



func TestUpdateStorageStatusError(t *testing.T) {
	testStorlet := newTestStorlet(t, false )
	defer testStorlet.Cleanup()
	storlet := testStorlet.storlet
	// No matching node for the storlet
	testStorlet.fakeAranClient.ReactionChain = fake.NewSimpleClientset(&v1.StorageList{Items: []v1.Storage{}}).ReactionChain
	assert.Error(t, storlet.updateStorageStatus("123"))
	assert.Len(t, testStorlet.fakeAranClient.Actions(), storageStatusUpdateRetry)
}


func newStoreletInitiator(
  fakeAranClient *fake.Clientset,
  ) *StorletConnectorServer {
  storlet := &StorletConnectorServer{}
  storlet.aranClient = fakeAranClient
	storlet.hostname = testStorletHostname
	storlet.apiStorageConnectors = map[v1.StorageType]*v1.Storage{
		v1.StorageCephRBD: &v1.Storage{
				ObjectMeta: metav1.ObjectMeta{
					Name: string(storlet.hostname),
				},
       HostIP: testStorletHostIP,
       Type: v1.StorageCephRBD,
				Status: &v1.Status{
         Phase: v1.StorageReady,
					Conditions: []v1.Condition{
						{
							ConditionType:    v1.StorageConditionReady,
							Status:  v1.ConditionTrue,
							Reason:  "Ready",
							Message: "Node ready",
						},
					},
				},
			},
	}
  storlet.setStorageStatusFuncs = storlet.defaultStorageStatusFuncs()
  // storlet.mounter = &mount.FakeMounter{}
  return storlet
}

func newTestPoolManager(
  fakeAranClient *fake.Clientset,
  ) *StorletPoolManager {
  storlet := &StorletPoolManager{}
  storlet.aranClient = fakeAranClient

  storlet.hostname = testStorletHostname
  storlet.apiStorageConnectorIds = map[v1.StorageType]string{
    v1.StorageNFS:  "123",
  }
  // storlet.mounter = &mount.FakeMounter{}
  return storlet
}

func newTestHsManager(
  fakeAranClient *fake.Clientset,
  ) *StorletHanshakeManager {
  storlet := &StorletHanshakeManager{}
  storlet.aranClient = fakeAranClient

  storlet.hostname = testStorletHostname
  storlet.apiStorageConnectorIds = map[v1.StorageType]string{
    v1.StorageNFS:  "123",
  }
  return storlet
}

func newTestStorlet(
	t *testing.T,
	controllerAttachDetachEnabled bool) *TestStorlet {
	fakeAranClient := &fake.Clientset{}
  storlet := newStoreletInitiator(fakeAranClient)
  poolManager := newTestPoolManager(fakeAranClient)
  hsManager := newTestHsManager(fakeAranClient)
	// if err := storlet.setupDataDirs(); err != nil {
	// 	t.Fatalf("can't initialize storlet data dirs: %v", err)
	// }

	// storlet.statusManager = status.NewManager(fakeAranClient, storlet.podManager, &statustest.FakePodDeletionSafetyProvider{})
	// diskSpaceManager, err := newDiskSpaceManager(mockCadvisor, DiskSpacePolicy{})
	// if err != nil {
	// 	t.Fatalf("can't initialize disk space manager: %v", err)
	// }
	// storlet.diskSpaceManager = diskSpaceManager

	// fakeNodeRef := &clientv1.ObjectReference{
	// 	Kind:      "Node",
	// 	Name:      testStorletHostname,
	// 	UID:       types.UID(testStorletHostname),
	// 	Namespace: "",
	// }


	plug := &volumetest.FakeVolumePlugin{PluginName: "fake", Host: nil}
	err := storlet.newInitializedVolumePluginMgr([]volume.VolumePlugin{plug})
	require.NoError(t, err, "Failed to initialize VolumePluginMgr")

	return &TestStorlet{storlet, poolManager, hsManager, fakeAranClient,  nil, plug}
}

func (tk *TestStorlet) Cleanup() {
	if tk.storlet != nil {
    // clean initialize actions
		//os.RemoveAll(tk.nodelet.rootDirectory)
	}
  if tk.poolManager != nil {
    // clean initialize actions
  }
  if tk.hsManager != nil {

  }
}

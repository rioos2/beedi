/* Copyright (c) 2017 The RioCorp. */

package storlet

import (
	"encoding/json"
	"fmt"
	"strconv"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"k8s.io/api/storage/v1"
	// apiequality "k8s.io/apimachinery/pkg/api/equality"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	// "k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "k8s.io/apimachinery/pkg/util/diff"
	// "k8s.io/apimachinery/pkg/util/rand"
	"k8s.io/apimachinery/pkg/util/strategicpatch"
	// "k8s.io/apimachinery/pkg/util/uuid"
	"gitlab.com/rioos/beedi/pkg/volume"
	volumetest "gitlab.com/rioos/beedi/pkg/volume/testing"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	core "k8s.io/client-go/testing"
	// "gitlab.com/rioos/beedi/pkg/version"
	"gitlab.com/rioos/beedi/pkg/volume/util/volumehelper"
)

const (
	testStorletHostname = "127.0.0.1"
	testStorletHostIP   = "127.0.0.1"
)

type TestStorlet struct {
	storlet        *StorletConnectorServer
	poolManager    *StorletPoolManager
	hsManager      *StorletHanshakeManager
	fakeAranClient *fake.Clientset
	mounter        mount.Interface
	volumePlugin   *volumetest.FakeVolumePlugin
}

func TestUpdateNewStorletStatus(t *testing.T) {
	testStorlet := newTestStorlet(t, false)
	defer testStorlet.Cleanup()
	storlet := testStorlet.storlet
	// storlet.apiStorageConnectors = map[v1.StorageType]*v1.Storage{
	// 	v1.StorageNFS: &v1.Storage{Id: "123"},
	// }
	aranClient := testStorlet.fakeAranClient
	existingStorage := v1.Storage{ObjectMeta: metav1.ObjectMeta{Name: testStorletHostname}}
	aranClient.ReactionChain = fake.NewSimpleClientset(&v1.StorageList{Items: []v1.Storage{existingStorage}}).ReactionChain
	expectedStorage := &v1.Storage{
		ObjectMeta: metav1.ObjectMeta{Name: testStorletHostname},
		Status: &v1.Status{
			Conditions: []v1.Condition{
				{
					ConditionType: v1.StorageConditionReady,
					Status:        v1.ConditionTrue,
					Reason:        "StorletReady",
					Message:       fmt.Sprintf("storlet is posting ready status"),
					// LastHeartbeatTime:  metav1.Time{},
					// LastTransitionTime: metav1.Time{},
				},
			},
		},
		StorageInfo: &v1.StorageSettings{
			Disks: []v1.Disk{
				{
					Disk:    "/dev/sda",
					Type:    "disk",
					Mounted: "",
					Size:    "470GB",
				},
				{
					Disk:    "/dev/sda1",
					Type:    "part",
					Mounted: "/",
					Size:    "468.5GB",
				},
			},
		},
	}

	assert.Error(t, storlet.updateStorageStatus("123"))
	actions := aranClient.Actions()
	fmt.Println(expectedStorage) // actions will have all api requests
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
		return nil, fmt.Errorf("failed to marshal original storage %#v: %v", originalStorage, err)
	}
	updated, err := strategicpatch.StrategicMergePatch(original, patch, v1.Storage{})
	if err != nil {
		return nil, fmt.Errorf("failed to apply strategic merge patch %q on storage %#v: %v",
			patch, originalStorage, err)
	}
	updatedStorage := &v1.Storage{}
	if err := json.Unmarshal(updated, updatedStorage); err != nil {
		return nil, fmt.Errorf("failed to unmarshal updated storage %q: %v", updated, err)
	}
	return updatedStorage, nil
}

func TestUpdateStorageStatusError(t *testing.T) {
	testStorlet := newTestStorlet(t, false)
	defer testStorlet.Cleanup()
	storlet := testStorlet.storlet
	// No matching storage for the storlet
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
			Id:     "123",
			HostIP: testStorletHostIP,
			Type:   v1.StorageNFS,
			Status: &v1.Status{
				Phase: v1.StorageReady,
				Conditions: []v1.Condition{
					{
						ConditionType: v1.StorageConditionReady,
						Status:        v1.ConditionTrue,
						Reason:        "Ready",
						Message:       "Storage ready",
					},
				},
			},
		},
		v1.StorageCephRBD: &v1.Storage{
			ObjectMeta: metav1.ObjectMeta{
				Name: string(storlet.hostname),
			},
			Id:     "1234",
			HostIP: testStorletHostIP,
			Type:   v1.StorageISCSI,
			Status: &v1.Status{
				Phase: v1.StorageReady,
				Conditions: []v1.Condition{
					{
						ConditionType: v1.StorageConditionReady,
						Status:        v1.ConditionTrue,
						Reason:        "Ready",
						Message:       "Storage ready",
					},
				},
			},
		},
		v1.StorageCephRBD: &v1.Storage{
			ObjectMeta: metav1.ObjectMeta{
				Name: string(storlet.hostname),
			},
			Id:     "12345",
			HostIP: testStorletHostIP,
			Type:   v1.StorageCephRBD,
			Status: &v1.Status{
				Phase: v1.StorageReady,
				Conditions: []v1.Condition{
					{
						ConditionType: v1.StorageConditionReady,
						Status:        v1.ConditionTrue,
						Reason:        "Ready",
						Message:       "Storage ready",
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
		v1.StorageNFS: "123",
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
		v1.StorageNFS: "123",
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

	// fakeStorageRef := &clientv1.ObjectReference{
	// 	Kind:      "Storage",
	// 	Name:      testStorletHostname,
	// 	UID:       types.UID(testStorletHostname),
	// 	Namespace: "",
	// }

	plug := &volumetest.FakeVolumePlugin{PluginName: "fake", Host: nil}
	err := storlet.newInitializedVolumePluginMgr([]volume.VolumePlugin{plug})
	require.NoError(t, err, "Failed to initialize VolumePluginMgr")

	return &TestStorlet{storlet, poolManager, hsManager, fakeAranClient, nil, plug}
}

func TestRegisterWithApiServer(t *testing.T) {
	testStorlet := newTestStorlet(t, false)
	defer testStorlet.Cleanup()
	storlet := testStorlet.storlet
	aranClient := testStorlet.fakeAranClient
	aranClient.AddReactor("create", "storages", func(action core.Action) (bool, runtime.Object, error) {
		// Return an error on create.
		return true, &v1.Storage{}, &apierrors.StatusError{
			ErrStatus: metav1.Status{Reason: metav1.StatusReasonAlreadyExists},
		}
	})
	aranClient.AddReactor("get", "storages", func(action core.Action) (bool, runtime.Object, error) {
		// Return an existing (matching) storage on get.
		return true, &v1.Storage{
			ObjectMeta: metav1.ObjectMeta{Name: testStorletHostname},
		}, nil
	})
	aranClient.AddReactor("*", "*", func(action core.Action) (bool, runtime.Object, error) {
		return true, nil, fmt.Errorf("no reaction implemented for %s", action)
	})

	done := make(chan struct{})
	go func() {
		storlet.registerWithApiServer(v1.StorageNFS)
		done <- struct{}{}
	}()
	select {
	case <-time.After(wait.ForeverTestTimeout):
		assert.Fail(t, "timed out waiting for registration")
	case <-done:
		return
	}
}

func TestTryRegisterWithApiServer(t *testing.T) {
	alreadyExists := &apierrors.StatusError{
		ErrStatus: metav1.Status{Reason: metav1.StatusReasonAlreadyExists},
	}

	conflict := &apierrors.StatusError{
		ErrStatus: metav1.Status{Reason: metav1.StatusReasonConflict},
	}

	newStorage := func(cmad bool, externalID string) *v1.Storage {
		storage := &v1.Storage{
			ObjectMeta: metav1.ObjectMeta{Name: "123"},
			Id:         "123",
		}

		if cmad {
			storage.Annotations = make(map[string]string)
			storage.Annotations[volumehelper.ControllerManagedAttachAnnotation] = "true"
		}

		return storage
	}

	cases := []struct {
		name              string
		newStorage        *v1.Storage
		existingStorage   *v1.Storage
		createError       error
		getError          error
		patchError        error
		deleteError       error
		expectedResult    bool
		expectedActions   int
		testSavedStorage  bool
		savedStorageIndex int
		savedStorageCMAD  bool
	}{
		{
			name:            "success case - new storage",
			newStorage:      &v1.Storage{},
			expectedResult:  true,
			expectedActions: 1,
		},
		{
			name:            "success case - existing storage - no change in CMAD",
			newStorage:      newStorage(true, "a"),
			createError:     alreadyExists,
			existingStorage: newStorage(true, "a"),
			expectedResult:  true,
			expectedActions: 2,
		},
		{
			name:              "success case - existing storage - CMAD disabled",
			newStorage:        newStorage(false, "a"),
			createError:       alreadyExists,
			existingStorage:   newStorage(true, "a"),
			expectedResult:    true,
			expectedActions:   3,
			testSavedStorage:  true,
			savedStorageIndex: 2,
			savedStorageCMAD:  false,
		},
		{
			name:              "success case - existing storage - CMAD enabled",
			newStorage:        newStorage(true, "a"),
			createError:       alreadyExists,
			existingStorage:   newStorage(false, "a"),
			expectedResult:    true,
			expectedActions:   3,
			testSavedStorage:  true,
			savedStorageIndex: 2,
			savedStorageCMAD:  true,
		},
		{
			name:            "success case - external ID changed",
			newStorage:      newStorage(false, "b"),
			createError:     alreadyExists,
			existingStorage: newStorage(false, "a"),
			expectedResult:  false,
			expectedActions: 3,
		},
		{
			name:            "create failed",
			newStorage:      newStorage(false, "b"),
			createError:     conflict,
			expectedResult:  false,
			expectedActions: 1,
		},
		{
			name:            "get existing storage failed",
			newStorage:      newStorage(false, "a"),
			createError:     alreadyExists,
			getError:        conflict,
			expectedResult:  false,
			expectedActions: 2,
		},
		{
			name:            "update existing storage failed",
			newStorage:      newStorage(false, "a"),
			createError:     alreadyExists,
			existingStorage: newStorage(true, "a"),
			patchError:      conflict,
			expectedResult:  false,
			expectedActions: 3,
		},
		{
			name:            "delete existing storage failed",
			newStorage:      newStorage(false, "b"),
			createError:     alreadyExists,
			existingStorage: newStorage(false, "a"),
			deleteError:     conflict,
			expectedResult:  false,
			expectedActions: 3,
		},
	}

	notImplemented := func(action core.Action) (bool, runtime.Object, error) {
		return true, nil, fmt.Errorf("no reaction implemented for %s", action)
	}

	for _, tc := range cases {
		testStorlet := newTestStorlet(t, false)
		defer testStorlet.Cleanup()
		storlet := testStorlet.storlet
		aranClient := testStorlet.fakeAranClient

		aranClient.AddReactor("create", "storages", func(action core.Action) (bool, runtime.Object, error) {
			return true, nil, tc.createError
		})
		aranClient.AddReactor("get", "storages", func(action core.Action) (bool, runtime.Object, error) {
			// Return an existing (matching) storage on get.
			return true, tc.existingStorage, tc.getError
		})
		aranClient.AddReactor("patch", "storages", func(action core.Action) (bool, runtime.Object, error) {
			if action.GetSubresource() == "status" {
				return true, nil, tc.patchError
			}
			return notImplemented(action)
		})
		aranClient.AddReactor("delete", "storages", func(action core.Action) (bool, runtime.Object, error) {
			return true, nil, tc.deleteError
		})
		aranClient.AddReactor("*", "*", func(action core.Action) (bool, runtime.Object, error) {
			return notImplemented(action)
		})

		result, registerd := storlet.tryRegisterWithApiServer(tc.newStorage)
		require.True(t, registerd)
		require.Equal(t, tc.expectedResult, result, "test [%s]", tc.name)

		actions := aranClient.Actions()
		assert.Len(t, actions, tc.expectedActions, "test [%s]", tc.name)

		if tc.testSavedStorage {
			var savedStorage *v1.Storage

			t.Logf("actions: %v: %+v", len(actions), actions)
			action := actions[tc.savedStorageIndex]
			if action.GetVerb() == "create" {
				createAction := action.(core.CreateAction)
				obj := createAction.GetObject()
				require.IsType(t, &v1.Storage{}, obj)
				savedStorage = obj.(*v1.Storage)
			} else if action.GetVerb() == "patch" {
				patchAction := action.(core.PatchActionImpl)
				var err error
				savedStorage, err = applyStorageStatusPatch(tc.existingStorage, patchAction.GetPatch())
				require.NoError(t, err)
			}

			actualCMAD, _ := strconv.ParseBool(savedStorage.Annotations[volumehelper.ControllerManagedAttachAnnotation])
			assert.Equal(t, tc.savedStorageCMAD, actualCMAD, "test [%s]", tc.name)
		}
	}
}

func (tk *TestStorlet) Cleanup() {
	if tk.storlet != nil {
		// clean initialize actions
		//os.RemoveAll(tk.storlet.rootDirectory)
	}
	if tk.poolManager != nil {
		// clean initialize actions
	}
	if tk.hsManager != nil {

	}
}

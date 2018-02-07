/*Copyright (c) 2018 Rio Advancement Inc.*/

package storlet

/*
import (
	"fmt"
	"testing"
  "encoding/json"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	apiequality "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/equality"
	// apierrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/diff"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/rand"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/strategicpatch"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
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

func TestUpdateNewStorletPoolStatus(t *testing.T) {
	testStorlet := newTestStorlet(t, false)
	defer testStorlet.Cleanup()
	storlet := testStorlet.storPool
	storlet.apiStorageConnectors = map[v1.StorageType]*v1.Storage{
		v1.StorageNFS: &v1.Storage{Id: "123"},
	}
	aranClient := testStorlet.fakeAranClient
	existingStorage := v1.Storage{ObjectMeta: metav1.ObjectMeta{Name: testStorletHostname}}
	aranClient.ReactionChain = fake.NewSimpleClientset(&v1.StorageList{Items: []v1.Storage{existingStorage}}).ReactionChain
	expectedStorage := &v1.Storage{
		ObjectMeta: metav1.ObjectMeta{Name: testStorletHostname},
		Status: v1.Status{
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
					Type:               v1.StorageReady,
					Status:             v1.ConditionTrue,
					Reason:             "StorletReady",
					Message:            fmt.Sprintf("storlet is posting ready status"),
					// LastHeartbeatTime:  metav1.Time{},
					// LastTransitionTime: metav1.Time{},
				},
			},
			StorageInfo: v1.StorageSettings{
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

		},
	}

	storlet.updateRuntimeUp()
	assert.NoError(t, storlet.updateStorageStatus("123"))
	actions := aranClient.Actions()
	require.Len(t, actions, 2)
	require.True(t, actions[1].Matches("patch", "storages"))
	require.Equal(t, actions[1].GetSubresource(), "status")

	updatedStorage, err := applyStorageStatusPatch(&existingStorage, actions[1].(core.PatchActionImpl).GetPatch())
	assert.NoError(t, err)
	for i, cond := range updatedStorage.Status.Conditions {
		assert.False(t, cond.LastHeartbeatTime.IsZero(), "LastHeartbeatTime for %v condition is zero", cond.Type)
		assert.False(t, cond.LastTransitionTime.IsZero(), "LastTransitionTime for %v condition  is zero", cond.Type)
		updatedStorage.Status.Conditions[i].LastHeartbeatTime = metav1.Time{}
		updatedStorage.Status.Conditions[i].LastTransitionTime = metav1.Time{}
	}

	// Version skew workaround. See: https://github.com/rioos/rioos/issues/16961
	assert.Equal(t, v1.StorageReady, updatedStorage.Status.Conditions[len(updatedStorage.Status.Conditions)-1].Type, "NotReady should be last")
	assert.True(t, apiequality.Semantic.DeepEqual(expectedStorage, updatedStorage), "%s", diff.ObjectDiff(expectedStorage, updatedStorage))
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
	testStoragelet.fakeAranClient.ReactionChain = fake.NewSimpleClientset(&v1.StorageList{Items: []v1.Storage{}}).ReactionChain
	assert.Error(t, storlet.updateStorageStatus())
	assert.Len(t, testStorlet.fakeAranClient.Actions(), storageStatusUpdateRetry)
}


func newTestStorletWithImageList(
	t *testing.T,
	controllerAttachDetachEnabled bool) *TestStorlet {

	fakeRecorder := &record.FakeRecorder{}
	fakeAranClient := &fake.Clientset{}
	storlet := &Storlet{}
	storlet.recorder = fakeRecorder
	storlet.aranClient = fakeAranClient
	storlet.os = &containertest.FakeOS{}

	storlet.hostname = testStorletHostname
	storlet.nodeName = types.NodeName(testStorletHostname)
	storlet.runtimeState = newRuntimeState(maxWaitForContainerRuntime)
	storlet.runtimeState.setNetworkState(nil)
	storlet.networkPlugin, _ = network.InitNetworkPlugin([]network.NetworkPlugin{}, "", nettest.NewFakeHost(nil), componentconfig.HairpinNone, "", 1440)
	if tempDir, err := ioutil.TempDir("/tmp", "storlet_test."); err != nil {
		t.Fatalf("can't make a temp rootdir: %v", err)
	} else {
		storlet.rootDirectory = tempDir
	}
	if err := os.MkdirAll(storlet.rootDirectory, 0750); err != nil {
		t.Fatalf("can't mkdir(%q): %v", storlet.rootDirectory, err)
	}
	storlet.sourcesReady = config.NewSourcesReady(func(_ sets.String) bool { return true })
	storlet.masterServiceNamespace = metav1.NamespaceDefault
	storlet.serviceLister = testServiceLister{}
	storlet.nodeInfo = testNodeInfo{
		nodes: []*v1.Node{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name: string(storlet.nodeName),
				},
				Status: v1.NodeStatus{
					Conditions: []v1.NodeCondition{
						{
							Type:    v1.NodeReady,
							Status:  v1.ConditionTrue,
							Reason:  "Ready",
							Message: "Node ready",
						},
					},
					Addresses: []v1.NodeAddress{
						{
							Type:    v1.NodeInternalIP,
							Address: testStorletHostIP,
						},
					},
				},
			},
		},
	}
	storlet.recorder = fakeRecorder
	if err := storlet.setupDataDirs(); err != nil {
		t.Fatalf("can't initialize storlet data dirs: %v", err)
	}
	storlet.daemonEndpoints = &v1.NodeDaemonEndpoints{}

	mockCadvisor := &cadvisortest.Mock{}
	storlet.cadvisor = mockCadvisor

	fakeMirrorClient := podtest.NewFakeMirrorClient()
	secretManager := secret.NewSimpleSecretManager(storlet.aranClient)
	storlet.secretManager = secretManager
	configMapManager := configmap.NewSimpleConfigMapManager(storlet.aranClient)
	storlet.configMapManager = configMapManager
	storlet.podManager = riopod.NewBasicAssemblyManager(fakeMirrorClient, storlet.secretManager, storlet.configMapManager)
	storlet.statusManager = status.NewManager(fakeAranClient, storlet.podManager, &statustest.FakePodDeletionSafetyProvider{})
	diskSpaceManager, err := newDiskSpaceManager(mockCadvisor, DiskSpacePolicy{})
	if err != nil {
		t.Fatalf("can't initialize disk space manager: %v", err)
	}
	storlet.diskSpaceManager = diskSpaceManager

	storlet.containerRuntime = fakeRuntime
	storlet.runtimeCache = containertest.NewFakeRuntimeCache(storlet.containerRuntime)
	storlet.reasonCache = NewReasonCache()
	storlet.podCache = containertest.NewFakeCache(storlet.containerRuntime)
	storlet.podWorkers = &fakePodWorkers{
		syncPodFn: storlet.syncPod,
		cache:     storlet.podCache,
		t:         t,
	}

	storlet.probeManager = probetest.FakeManager{}
	storlet.livenessManager = proberesults.NewManager()

	storlet.containerManager = cm.NewStubContainerManager()
	fakeNodeRef := &clientv1.ObjectReference{
		Kind:      "Node",
		Name:      testStorletHostname,
		UID:       string(testStorletHostname),
		Namespace: "",
	}
	fakeImageGCPolicy := images.ImageGCPolicy{
		HighThresholdPercent: 90,
		LowThresholdPercent:  80,
	}
	imageGCManager, err := images.NewImageGCManager(fakeRuntime, mockCadvisor, fakeRecorder, fakeNodeRef, fakeImageGCPolicy)
	assert.NoError(t, err)
	storlet.imageManager = &fakeImageGCManager{
		fakeImageService: fakeRuntime,
		ImageGCManager:   imageGCManager,
	}
	fakeClock := clock.NewFakeClock(time.Now())
	storlet.backOff = flowcontrol.NewBackOff(time.Second, time.Minute)
	storlet.backOff.Clock = fakeClock
	storlet.podKillingCh = make(chan *riocontainer.PodPair, 20)
	storlet.resyncInterval = 10 * time.Second
	storlet.workQueue = queue.NewBasicWorkQueue(fakeClock)
	// Relist period does not affect the tests.
	storlet.pleg = pleg.NewGenericPLEG(fakeRuntime, 100, time.Hour, nil, clock.RealClock{})
	storlet.clock = fakeClock
	storlet.setNodeStatusFuncs = storlet.defaultNodeStatusFuncs()

	// TODO: Factor out "StatsProvider" from Storlet so we don't have a cyclic dependency
	volumeStatsAggPeriod := time.Second * 10
	storlet.resourceAnalyzer = stats.NewResourceAnalyzer(storlet, volumeStatsAggPeriod, storlet.containerRuntime)
	nodeRef := &clientv1.ObjectReference{
		Kind:      "Node",
		Name:      string(storlet.nodeName),
		UID:       string(storlet.nodeName),
		Namespace: "",
	}

	plug := &volumetest.FakeVolumePlugin{PluginName: "fake", Host: nil}
	storlet.volumePluginMgr, err =
		NewInitializedVolumePluginMgr(storlet, storlet.secretManager, storlet.configMapManager, []volume.VolumePlugin{plug})
	require.NoError(t, err, "Failed to initialize VolumePluginMgr")

	storlet.mounter = &mount.FakeMounter{}


	// // enable active deadline handler
	// activeDeadlineHandler, err := newActiveDeadlineHandler(storlet.statusManager, storlet.recorder, storlet.clock)
	// require.NoError(t, err, "Can't initialize active deadline handler")
  //
	// storlet.AddStorageSyncLoopHandler(activeDeadlineHandler)
	// storlet.AddStorageSyncHandler(activeDeadlineHandler)
	return &TestStorlet{storlet,  fakeAranClient,  nil, plug}
}
*/

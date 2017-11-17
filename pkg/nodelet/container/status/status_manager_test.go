/*
Copyright 2014 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package status

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"gitlab.com/rioos/beedi/pkg/api"
	assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	rioassembly "gitlab.com/rioos/beedi/pkg/nodelet/assembly"
	assemblytest "gitlab.com/rioos/beedi/pkg/nodelet/assembly/testing"
	rioconfigmap "gitlab.com/rioos/beedi/pkg/nodelet/configmap"
	statustest "gitlab.com/rioos/beedi/pkg/nodelet/container/status/testing"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
	riosecret "gitlab.com/rioos/beedi/pkg/nodelet/secret"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// Generate new instance of test assembly with the same initial value.
func getTestAssembly() *v1.Assembly {
	return &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
	}
}

// After adding reconciliation, if status in assembly manager is different from the cached status, a reconciliation
// will be triggered, which will mess up all the old unit test.
// To simplify the implementation of unit test, we add testSyncBatch() here, it will make sure the statuses in
// assembly manager the same with cached ones before syncBatch() so as to avoid reconciling.
func (m *manager) testSyncBatch() {
	for uid, status := range m.assemblyStatuses {
		assembly, ok := m.assemblyManager.GetAssemblyByUID(uid)
		if ok {
			assembly.Status = status.status
		}
		assembly, ok = m.assemblyManager.GetMirrorAssemblyByAssembly(assembly)
		if ok {
			assembly.Status = status.status
		}
	}
	m.syncBatch()
}

func newTestManager(rioClient clientset.Interface) *manager {
	assemblyManager := rioassembly.NewBasicAssemblyManager(assemblytest.NewFakeMirrorClient(), riosecret.NewFakeManager(), rioconfigmap.NewFakeManager())
	assemblyManager.AddAssembly(getTestAssembly())
	return NewManager(rioClient, assemblyManager, &statustest.FakeAssemblyDeletionSafetyProvider{}).(*manager)
}

func generateRandomMessage() string {
	return strconv.Itoa(rand.Int())
}

func getRandomAssemblyStatus() v1.AssemblyStatus {
	return v1.AssemblyStatus{
		Message: generateRandomMessage(),
	}
}

func verifyActions(t *testing.T, manager *manager, expectedActions []core.Action) {
	manager.consumeUpdates()
	actions := manager.rioClient.(*fake.Clientset).Actions()
	defer manager.rioClient.(*fake.Clientset).ClearActions()
	if len(actions) != len(expectedActions) {
		t.Fatalf("unexpected actions, got: %+v expected: %+v", actions, expectedActions)
		return
	}
	for i := 0; i < len(actions); i++ {
		e := expectedActions[i]
		a := actions[i]
		if !a.Matches(e.GetVerb(), e.GetResource().Resource) || a.GetSubresource() != e.GetSubresource() {
			t.Errorf("unexpected actions, got: %+v expected: %+v", actions, expectedActions)
		}
	}
}

func verifyUpdates(t *testing.T, manager *manager, expectedUpdates int) {
	// Consume all updates in the channel.
	numUpdates := manager.consumeUpdates()
	if numUpdates != expectedUpdates {
		t.Errorf("unexpected number of updates %d, expected %d", numUpdates, expectedUpdates)
	}
}

func (m *manager) consumeUpdates() int {
	updates := 0
	for {
		select {
		case syncRequest := <-m.assemblyStatusChannel:
			m.syncAssembly(syncRequest.assemblyUID, syncRequest.status)
			updates++
		default:
			return updates
		}
	}
}

func TestNewStatus(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	testAssembly := getTestAssembly()
	syncer.SetAssemblyStatus(testAssembly, getRandomAssemblyStatus())
	verifyUpdates(t, syncer, 1)

	status := expectAssemblyStatus(t, syncer, testAssembly)
	if status.StartTime.IsZero() {
		t.Errorf("SetAssemblyStatus did not set a proper start time value")
	}
}

func TestNewStatusPreservesAssemblyStartTime(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Status: v1.AssemblyStatus{},
	}
	now := metav1.Now()
	startTime := metav1.NewTime(now.Time.Add(-1 * time.Minute))
	assembly.Status.StartTime = &startTime
	syncer.SetAssemblyStatus(assembly, getRandomAssemblyStatus())

	status := expectAssemblyStatus(t, syncer, assembly)
	if !status.StartTime.Time.Equal(startTime.Time) {
		t.Errorf("Unexpected start time, expected %v, actual %v", startTime, status.StartTime)
	}
}

func getReadyAssemblyStatus() v1.AssemblyStatus {
	return v1.AssemblyStatus{
		Conditions: []v1.AssemblyCondition{
			{
				Type:   v1.AssemblyReady,
				Status: v1.ConditionTrue,
			},
		},
	}
}

func TestNewStatusSetsReadyTransitionTime(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	assemblyStatus := getReadyAssemblyStatus()
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Status: v1.AssemblyStatus{},
	}
	syncer.SetAssemblyStatus(assembly, assemblyStatus)
	verifyUpdates(t, syncer, 1)
	status := expectAssemblyStatus(t, syncer, assembly)
	readyCondition := assemblyutil.GetAssemblyReadyCondition(status)
	if readyCondition.LastTransitionTime.IsZero() {
		t.Errorf("Unexpected: last transition time not set")
	}
}

func TestChangedStatus(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	testAssembly := getTestAssembly()
	syncer.SetAssemblyStatus(testAssembly, getRandomAssemblyStatus())
	syncer.SetAssemblyStatus(testAssembly, getRandomAssemblyStatus())
	verifyUpdates(t, syncer, 2)
}

func TestChangedStatusKeepsStartTime(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	testAssembly := getTestAssembly()
	now := metav1.Now()
	firstStatus := getRandomAssemblyStatus()
	firstStatus.StartTime = &now
	syncer.SetAssemblyStatus(testAssembly, firstStatus)
	syncer.SetAssemblyStatus(testAssembly, getRandomAssemblyStatus())
	verifyUpdates(t, syncer, 2)
	finalStatus := expectAssemblyStatus(t, syncer, testAssembly)
	if finalStatus.StartTime.IsZero() {
		t.Errorf("StartTime should not be zero")
	}
	expected := now.Rfc3339Copy()
	if !finalStatus.StartTime.Equal(expected) {
		t.Errorf("Expected %v, but got %v", expected, finalStatus.StartTime)
	}
}

func TestChangedStatusUpdatesLastTransitionTime(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	assemblyStatus := getReadyAssemblyStatus()
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Status: v1.AssemblyStatus{},
	}
	syncer.SetAssemblyStatus(assembly, assemblyStatus)
	verifyUpdates(t, syncer, 1)
	oldStatus := expectAssemblyStatus(t, syncer, assembly)
	anotherStatus := getReadyAssemblyStatus()
	anotherStatus.Conditions[0].Status = v1.ConditionFalse
	syncer.SetAssemblyStatus(assembly, anotherStatus)
	verifyUpdates(t, syncer, 1)
	newStatus := expectAssemblyStatus(t, syncer, assembly)

	oldReadyCondition := assemblyutil.GetAssemblyReadyCondition(oldStatus)
	newReadyCondition := assemblyutil.GetAssemblyReadyCondition(newStatus)
	if newReadyCondition.LastTransitionTime.IsZero() {
		t.Errorf("Unexpected: last transition time not set")
	}
	if newReadyCondition.LastTransitionTime.Before(oldReadyCondition.LastTransitionTime) {
		t.Errorf("Unexpected: new transition time %s, is before old transition time %s", newReadyCondition.LastTransitionTime, oldReadyCondition.LastTransitionTime)
	}
}

func TestUnchangedStatus(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	testAssembly := getTestAssembly()
	assemblyStatus := getRandomAssemblyStatus()
	syncer.SetAssemblyStatus(testAssembly, assemblyStatus)
	syncer.SetAssemblyStatus(testAssembly, assemblyStatus)
	verifyUpdates(t, syncer, 1)
}

func TestUnchangedStatusPreservesLastTransitionTime(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	assemblyStatus := getReadyAssemblyStatus()
	assembly := &v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       "12345678",
			Name:      "foo",
			Namespace: "new",
		},
		Status: v1.AssemblyStatus{},
	}
	syncer.SetAssemblyStatus(assembly, assemblyStatus)
	verifyUpdates(t, syncer, 1)
	oldStatus := expectAssemblyStatus(t, syncer, assembly)
	anotherStatus := getReadyAssemblyStatus()
	syncer.SetAssemblyStatus(assembly, anotherStatus)
	// No update.
	verifyUpdates(t, syncer, 0)
	newStatus := expectAssemblyStatus(t, syncer, assembly)

	oldReadyCondition := assemblyutil.GetAssemblyReadyCondition(oldStatus)
	newReadyCondition := assemblyutil.GetAssemblyReadyCondition(newStatus)
	if newReadyCondition.LastTransitionTime.IsZero() {
		t.Errorf("Unexpected: last transition time not set")
	}
	if !oldReadyCondition.LastTransitionTime.Equal(newReadyCondition.LastTransitionTime) {
		t.Errorf("Unexpected: new transition time %s, is not equal to old transition time %s", newReadyCondition.LastTransitionTime, oldReadyCondition.LastTransitionTime)
	}
}

func TestSyncAssemblyIgnoresNotFound(t *testing.T) {
	client := fake.Clientset{}
	syncer := newTestManager(&client)
	client.AddReactor("get", "assemblys", func(action core.Action) (bool, runtime.Object, error) {
		return true, nil, errors.NewNotFound(api.Resource("assemblys"), "test-assembly")
	})
	syncer.SetAssemblyStatus(getTestAssembly(), getRandomAssemblyStatus())
	verifyActions(t, syncer, []core.Action{getAction()})
}

func TestSyncAssembly(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	testAssembly := getTestAssembly()
	syncer.rioClient = fake.NewSimpleClientset(testAssembly)
	syncer.SetAssemblyStatus(testAssembly, getRandomAssemblyStatus())
	verifyActions(t, syncer, []core.Action{getAction(), updateAction()})
}

func TestSyncAssemblyChecksMismatchedUID(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	assembly := getTestAssembly()
	assembly.UID = "first"
	syncer.assemblyManager.AddAssembly(assembly)
	differentAssembly := getTestAssembly()
	differentAssembly.UID = "second"
	syncer.assemblyManager.AddAssembly(differentAssembly)
	syncer.rioClient = fake.NewSimpleClientset(assembly)
	syncer.SetAssemblyStatus(differentAssembly, getRandomAssemblyStatus())
	verifyActions(t, syncer, []core.Action{getAction()})
}

func TestSyncAssemblyNoDeadlock(t *testing.T) {
	client := &fake.Clientset{}
	m := newTestManager(client)
	assembly := getTestAssembly()

	// Setup fake client.
	var ret *v1.Assembly
	var err error
	client.AddReactor("*", "assemblys", func(action core.Action) (bool, runtime.Object, error) {
		switch action := action.(type) {
		case core.GetAction:
			assert.Equal(t, assembly.Name, action.GetName(), "Unexpeted GetAction: %+v", action)
		case core.UpdateAction:
			assert.Equal(t, assembly.Name, action.GetObject().(*v1.Assembly).Name, "Unexpeted UpdateAction: %+v", action)
		default:
			assert.Fail(t, "Unexpected Action: %+v", action)
		}
		return true, ret, err
	})

	assembly.Status.ContainerStatuses = []v1.ContainerStatus{{State: v1.ContainerState{Running: &v1.ContainerStateRunning{}}}}

	t.Logf("Assembly not found.")
	ret = nil
	err = errors.NewNotFound(api.Resource("assemblys"), assembly.Name)
	m.SetAssemblyStatus(assembly, getRandomAssemblyStatus())
	verifyActions(t, m, []core.Action{getAction()})

	t.Logf("Assembly was recreated.")
	ret = getTestAssembly()
	ret.UID = "other_assembly"
	err = nil
	m.SetAssemblyStatus(assembly, getRandomAssemblyStatus())
	verifyActions(t, m, []core.Action{getAction()})

	t.Logf("Assembly not deleted (success case).")
	ret = getTestAssembly()
	m.SetAssemblyStatus(assembly, getRandomAssemblyStatus())
	verifyActions(t, m, []core.Action{getAction(), updateAction()})

	t.Logf("Assembly is terminated, but still running.")
	assembly.DeletionTimestamp = new(metav1.Time)
	m.SetAssemblyStatus(assembly, getRandomAssemblyStatus())
	verifyActions(t, m, []core.Action{getAction(), updateAction()})

	t.Logf("Assembly is terminated successfully.")
	assembly.Status.ContainerStatuses[0].State.Running = nil
	assembly.Status.ContainerStatuses[0].State.Terminated = &v1.ContainerStateTerminated{}
	m.SetAssemblyStatus(assembly, getRandomAssemblyStatus())
	verifyActions(t, m, []core.Action{getAction(), updateAction()})

	t.Logf("Error case.")
	ret = nil
	err = fmt.Errorf("intentional test error")
	m.SetAssemblyStatus(assembly, getRandomAssemblyStatus())
	verifyActions(t, m, []core.Action{getAction()})
}

func TestStaleUpdates(t *testing.T) {
	assembly := getTestAssembly()
	client := fake.NewSimpleClientset(assembly)
	m := newTestManager(client)

	status := v1.AssemblyStatus{Message: "initial status"}
	m.SetAssemblyStatus(assembly, status)
	status.Message = "first version bump"
	m.SetAssemblyStatus(assembly, status)
	status.Message = "second version bump"
	m.SetAssemblyStatus(assembly, status)

	t.Logf("sync batch before syncAssemblys pushes latest status, so we should see three statuses in the channel, but only one update")
	m.syncBatch()
	verifyUpdates(t, m, 3)
	verifyActions(t, m, []core.Action{getAction(), updateAction()})
	t.Logf("Nothing left in the channel to sync")
	verifyActions(t, m, []core.Action{})

	t.Log("Unchanged status should not send an update.")
	m.SetAssemblyStatus(assembly, status)
	verifyUpdates(t, m, 0)

	t.Log("... unless it's stale.")
	m.apiStatusVersions[assembly.UID] = m.apiStatusVersions[assembly.UID] - 1

	m.SetAssemblyStatus(assembly, status)
	m.syncBatch()
	verifyActions(t, m, []core.Action{getAction(), updateAction()})

	t.Logf("Nothing stuck in the pipe.")
	verifyUpdates(t, m, 0)
}

// shuffle returns a new shuffled list of container statuses.
func shuffle(statuses []v1.ContainerStatus) []v1.ContainerStatus {
	numStatuses := len(statuses)
	randIndexes := rand.Perm(numStatuses)
	shuffled := make([]v1.ContainerStatus, numStatuses)
	for i := 0; i < numStatuses; i++ {
		shuffled[i] = statuses[randIndexes[i]]
	}
	return shuffled
}

func TestStatusEquality(t *testing.T) {
	assembly := v1.Assembly{
		Spec: v1.AssemblySpec{},
	}
	containerStatus := []v1.ContainerStatus{}
	for i := 0; i < 10; i++ {
		s := v1.ContainerStatus{
			Name: fmt.Sprintf("container%d", i),
		}
		containerStatus = append(containerStatus, s)
	}
	assemblyStatus := v1.AssemblyStatus{
		ContainerStatuses: containerStatus,
	}
	for i := 0; i < 10; i++ {
		oldAssemblyStatus := v1.AssemblyStatus{
			ContainerStatuses: shuffle(assemblyStatus.ContainerStatuses),
		}
		normalizeStatus(&assembly, &oldAssemblyStatus)
		normalizeStatus(&assembly, &assemblyStatus)
		if !isStatusEqual(&oldAssemblyStatus, &assemblyStatus) {
			t.Fatalf("Order of container statuses should not affect normalized equality.")
		}
	}
}

func TestStatusNormalizationEnforcesMaxBytes(t *testing.T) {
	assembly := v1.Assembly{
		Spec: v1.AssemblySpec{},
	}
	containerStatus := []v1.ContainerStatus{}
	for i := 0; i < 48; i++ {
		s := v1.ContainerStatus{
			Name: fmt.Sprintf("container%d", i),
			LastTerminationState: v1.ContainerState{
				Terminated: &v1.ContainerStateTerminated{
					Message: strings.Repeat("abcdefgh", int(24+i%3)),
				},
			},
		}
		containerStatus = append(containerStatus, s)
	}
	assemblyStatus := v1.AssemblyStatus{
		InitContainerStatuses: containerStatus[:24],
		ContainerStatuses:     containerStatus[24:],
	}
	result := normalizeStatus(&assembly, &assemblyStatus)
	count := 0
	for _, s := range result.InitContainerStatuses {
		l := len(s.LastTerminationState.Terminated.Message)
		if l < 192 || l > 256 {
			t.Errorf("container message had length %d", l)
		}
		count += l
	}
	if count > riocontainer.MaxAssemblyTerminationMessageLogLength {
		t.Errorf("message length not truncated")
	}
}

func TestStaticAssembly(t *testing.T) {
	staticAssembly := getTestAssembly()
	staticAssembly.Annotations = map[string]string{riotypes.ConfigSourceAnnotationKey: "file"}
	mirrorAssembly := getTestAssembly()
	mirrorAssembly.UID = "mirror-12345678"
	mirrorAssembly.Annotations = map[string]string{
		riotypes.ConfigSourceAnnotationKey: "api",
		riotypes.ConfigMirrorAnnotationKey: "mirror",
	}
	client := fake.NewSimpleClientset(mirrorAssembly)
	m := newTestManager(client)

	t.Logf("Create the static assembly")
	m.assemblyManager.AddAssembly(staticAssembly)
	assert.True(t, rioassembly.IsStaticAssembly(staticAssembly), "SetUp error: staticAssembly")

	status := getRandomAssemblyStatus()
	now := metav1.Now()
	status.StartTime = &now
	m.SetAssemblyStatus(staticAssembly, status)

	t.Logf("Should be able to get the static assembly status from status manager")
	retrievedStatus := expectAssemblyStatus(t, m, staticAssembly)
	normalizeStatus(staticAssembly, &status)
	assert.True(t, isStatusEqual(&status, &retrievedStatus), "Expected: %+v, Got: %+v", status, retrievedStatus)

	t.Logf("Should not sync assembly in syncBatch because there is no corresponding mirror assembly for the static assembly.")
	m.syncBatch()
	assert.Equal(t, len(m.rioClient.(*fake.Clientset).Actions()), 0, "Expected no updates after syncBatch, got %+v", m.rioClient.(*fake.Clientset).Actions())

	t.Logf("Create the mirror assembly")
	m.assemblyManager.AddAssembly(mirrorAssembly)
	assert.True(t, rioassembly.IsMirrorAssembly(mirrorAssembly), "SetUp error: mirrorAssembly")
	assert.Equal(t, m.assemblyManager.TranslateAssemblyUID(mirrorAssembly.UID), staticAssembly.UID)

	t.Logf("Should be able to get the mirror assembly status from status manager")
	retrievedStatus, _ = m.GetAssemblyStatus(mirrorAssembly.UID)
	assert.True(t, isStatusEqual(&status, &retrievedStatus), "Expected: %+v, Got: %+v", status, retrievedStatus)

	t.Logf("Should sync assembly because the corresponding mirror assembly is created")
	verifyActions(t, m, []core.Action{getAction(), updateAction()})

	t.Logf("syncBatch should not sync any assemblys because nothing is changed.")
	m.testSyncBatch()
	verifyActions(t, m, []core.Action{})

	t.Logf("Change mirror assembly identity.")
	m.assemblyManager.DeleteAssembly(mirrorAssembly)
	mirrorAssembly.UID = "new-mirror-assembly"
	mirrorAssembly.Status = v1.AssemblyStatus{}
	m.assemblyManager.AddAssembly(mirrorAssembly)

	t.Logf("Should not update to mirror assembly, because UID has changed.")
	m.syncBatch()
	verifyActions(t, m, []core.Action{getAction()})
}

func TestTerminateAssembly(t *testing.T) {
	syncer := newTestManager(&fake.Clientset{})
	testAssembly := getTestAssembly()
	t.Logf("update the assembly's status to Failed.  TerminateAssembly should preserve this status update.")
	firstStatus := getRandomAssemblyStatus()
	firstStatus.Phase = v1.AssemblyFailed
	syncer.SetAssemblyStatus(testAssembly, firstStatus)

	t.Logf("set the testAssembly to a assembly with Phase running, to simulate a stale assembly")
	testAssembly.Status = getRandomAssemblyStatus()
	testAssembly.Status.Phase = v1.AssemblyRunning

	syncer.TerminateAssembly(testAssembly)

	t.Logf("we expect the container statuses to have changed to terminated")
	newStatus := expectAssemblyStatus(t, syncer, testAssembly)
	for i := range newStatus.ContainerStatuses {
		assert.False(t, newStatus.ContainerStatuses[i].State.Terminated == nil, "expected containers to be terminated")
	}
	for i := range newStatus.InitContainerStatuses {
		assert.False(t, newStatus.InitContainerStatuses[i].State.Terminated == nil, "expected init containers to be terminated")
	}

	t.Logf("we expect the previous status update to be preserved.")
	assert.Equal(t, newStatus.Phase, firstStatus.Phase)
	assert.Equal(t, newStatus.Message, firstStatus.Message)
}

func TestSetContainerReadiness(t *testing.T) {
	cID1 := riocontainer.ContainerID{Type: "test", ID: "1"}
	cID2 := riocontainer.ContainerID{Type: "test", ID: "2"}
	containerStatuses := []v1.ContainerStatus{
		{
			Name:        "c1",
			ContainerID: cID1.String(),
			Ready:       false,
		}, {
			Name:        "c2",
			ContainerID: cID2.String(),
			Ready:       false,
		},
	}
	status := v1.AssemblyStatus{
		ContainerStatuses: containerStatuses,
		Conditions: []v1.AssemblyCondition{{
			Type:   v1.AssemblyReady,
			Status: v1.ConditionFalse,
		}},
	}
	assembly := getTestAssembly()
	assembly.Spec.Containers = []v1.Container{{Name: "c1"}, {Name: "c2"}}

	// Verify expected readiness of containers & assembly.
	verifyReadiness := func(step string, status *v1.AssemblyStatus, c1Ready, c2Ready, assemblyReady bool) {
		// for _, c := range status.ContainerStatuses {
		// 	switch c.ContainerID {
		// 	case cID1.String():
		// 		if c.Ready != c1Ready {
		// 			t.Errorf("[%s] Expected readiness of c1 to be %v but was %v", step, c1Ready, c.Ready)
		// 		}
		// 	case cID2.String():
		// 		if c.Ready != c2Ready {
		// 			t.Errorf("[%s] Expected readiness of c2 to be %v but was %v", step, c2Ready, c.Ready)
		// 		}
		// 	default:
		// 		t.Fatalf("[%s] Unexpected container: %+v", step, c)
		// 	}
		// }
		if status.Conditions[0].Type != v1.AssemblyReady {
			t.Fatalf("[%s] Unexpected condition: %+v", step, status.Conditions[0])
		} else if ready := (status.Conditions[0].Status == v1.ConditionTrue); ready != assemblyReady {
			t.Errorf("[%s] Expected readiness of assembly to be %v but was %v", step, assemblyReady, ready)
		}
	}

	m := newTestManager(&fake.Clientset{})
	// Add test assembly because the container spec has been changed.
	m.assemblyManager.AddAssembly(assembly)

	t.Log("Setting readiness before status should fail.")
	m.SetContainerReadiness(assembly.UID, cID1, true)
	verifyUpdates(t, m, 0)
	if status, ok := m.GetAssemblyStatus(assembly.UID); ok {
		t.Errorf("Unexpected AssemblyStatus: %+v", status)
	}

	t.Log("Setting initial status.")
	m.SetAssemblyStatus(assembly, status)
	verifyUpdates(t, m, 1)
	status = expectAssemblyStatus(t, m, assembly)
	verifyReadiness("initial", &status, false, false, false)

	t.Log("Setting unchanged readiness should do nothing.")
	m.SetContainerReadiness(assembly.UID, cID1, false)
	verifyUpdates(t, m, 0)
	status = expectAssemblyStatus(t, m, assembly)
	verifyReadiness("unchanged", &status, false, false, false)

	t.Log("Setting container readiness should generate update but not assembly readiness.")
	m.SetContainerReadiness(assembly.UID, cID1, true)
	verifyUpdates(t, m, 1)
	status = expectAssemblyStatus(t, m, assembly)
	verifyReadiness("c1 ready", &status, true, false, false)

	t.Log("Setting both containers to ready should update assembly readiness.")
	m.SetContainerReadiness(assembly.UID, cID2, true)
	verifyUpdates(t, m, 1)
	status = expectAssemblyStatus(t, m, assembly)
	verifyReadiness("all ready", &status, true, true, true)

	t.Log("Setting non-existent container readiness should fail.")
	m.SetContainerReadiness(assembly.UID, riocontainer.ContainerID{Type: "test", ID: "foo"}, true)
	verifyUpdates(t, m, 0)
	status = expectAssemblyStatus(t, m, assembly)
	verifyReadiness("ignore non-existent", &status, true, true, true)
}

func TestSyncBatchCleanupVersions(t *testing.T) {
	m := newTestManager(&fake.Clientset{})
	testAssembly := getTestAssembly()
	mirrorAssembly := getTestAssembly()
	mirrorAssembly.UID = "mirror-uid"
	mirrorAssembly.Name = "mirror_assembly"
	mirrorAssembly.Annotations = map[string]string{
		riotypes.ConfigSourceAnnotationKey: "api",
		riotypes.ConfigMirrorAnnotationKey: "mirror",
	}

	t.Logf("Orphaned assemblys should be removed.")
	m.apiStatusVersions[testAssembly.UID] = 100
	m.apiStatusVersions[mirrorAssembly.UID] = 200
	m.syncBatch()
	if _, ok := m.apiStatusVersions[testAssembly.UID]; ok {
		t.Errorf("Should have cleared status for testAssembly")
	}
	if _, ok := m.apiStatusVersions[mirrorAssembly.UID]; ok {
		t.Errorf("Should have cleared status for mirrorAssembly")
	}

	t.Logf("Non-orphaned assemblys should not be removed.")
	m.SetAssemblyStatus(testAssembly, getRandomAssemblyStatus())
	m.assemblyManager.AddAssembly(mirrorAssembly)
	staticAssembly := mirrorAssembly
	staticAssembly.UID = "static-uid"
	staticAssembly.Annotations = map[string]string{riotypes.ConfigSourceAnnotationKey: "file"}
	m.assemblyManager.AddAssembly(staticAssembly)
	m.apiStatusVersions[testAssembly.UID] = 100
	m.apiStatusVersions[mirrorAssembly.UID] = 200
	m.testSyncBatch()
	if _, ok := m.apiStatusVersions[testAssembly.UID]; !ok {
		t.Errorf("Should not have cleared status for testAssembly")
	}
	if _, ok := m.apiStatusVersions[mirrorAssembly.UID]; !ok {
		t.Errorf("Should not have cleared status for mirrorAssembly")
	}
}

func TestReconcileAssemblyStatus(t *testing.T) {
	testAssembly := getTestAssembly()
	client := fake.NewSimpleClientset(testAssembly)
	syncer := newTestManager(client)
	syncer.SetAssemblyStatus(testAssembly, getRandomAssemblyStatus())
	t.Logf("Call syncBatch directly to test reconcile")
	syncer.syncBatch() // The apiStatusVersions should be set now
	client.ClearActions()

	assemblyStatus, ok := syncer.GetAssemblyStatus(testAssembly.UID)
	if !ok {
		t.Fatalf("Should find assembly status for assembly: %#v", testAssembly)
	}
	testAssembly.Status = assemblyStatus

	t.Logf("If the assembly status is the same, a reconciliation is not needed and syncBatch should do nothing")
	syncer.assemblyManager.UpdateAssembly(testAssembly)
	if syncer.needsReconcile(testAssembly.UID, assemblyStatus) {
		t.Errorf("Assembly status is the same, a reconciliation is not needed")
	}
	syncer.syncBatch()
	verifyActions(t, syncer, []core.Action{})

	// If the assembly status is the same, only the timestamp is in Rfc3339 format (lower precision without nanosecond),
	// a reconciliation is not needed, syncBatch should do nothing.
	// The StartTime should have been set in SetAssemblyStatus().
	// TODO(random-liu): Remove this later when api becomes consistent for timestamp.
	t.Logf("Syncbatch should do nothing, as a reconciliation is not required")
	normalizedStartTime := testAssembly.Status.StartTime.Rfc3339Copy()
	testAssembly.Status.StartTime = &normalizedStartTime
	syncer.assemblyManager.UpdateAssembly(testAssembly)
	if syncer.needsReconcile(testAssembly.UID, assemblyStatus) {
		t.Errorf("Assembly status only differs for timestamp format, a reconciliation is not needed")
	}
	syncer.syncBatch()
	verifyActions(t, syncer, []core.Action{})

	t.Logf("If the assembly status is different, a reconciliation is needed, syncBatch should trigger an update")
	testAssembly.Status = getRandomAssemblyStatus()
	syncer.assemblyManager.UpdateAssembly(testAssembly)
	if !syncer.needsReconcile(testAssembly.UID, assemblyStatus) {
		t.Errorf("Assembly status is different, a reconciliation is needed")
	}
	syncer.syncBatch()
	verifyActions(t, syncer, []core.Action{getAction(), updateAction()})
}

func expectAssemblyStatus(t *testing.T, m *manager, assembly *v1.Assembly) v1.AssemblyStatus {
	status, ok := m.GetAssemblyStatus(assembly.UID)
	if !ok {
		t.Fatalf("Expected AssemblyStatus for %q not found", assembly.UID)
	}
	return status
}

func TestDeleteAssemblys(t *testing.T) {
	assembly := getTestAssembly()
	t.Logf("Set the deletion timestamp.")
	assembly.DeletionTimestamp = new(metav1.Time)
	client := fake.NewSimpleClientset(assembly)
	m := newTestManager(client)
	m.assemblyManager.AddAssembly(assembly)

	status := getRandomAssemblyStatus()
	now := metav1.Now()
	status.StartTime = &now
	m.SetAssemblyStatus(assembly, status)

	t.Logf("Expect to see a delete action.")
	verifyActions(t, m, []core.Action{getAction(), updateAction(), deleteAction()})
}

func TestDoNotDeleteMirrorAssemblys(t *testing.T) {
	staticAssembly := getTestAssembly()
	staticAssembly.Annotations = map[string]string{riotypes.ConfigSourceAnnotationKey: "file"}
	mirrorAssembly := getTestAssembly()
	mirrorAssembly.UID = "mirror-12345678"
	mirrorAssembly.Annotations = map[string]string{
		riotypes.ConfigSourceAnnotationKey: "api",
		riotypes.ConfigMirrorAnnotationKey: "mirror",
	}
	t.Logf("Set the deletion timestamp.")
	mirrorAssembly.DeletionTimestamp = new(metav1.Time)
	client := fake.NewSimpleClientset(mirrorAssembly)
	m := newTestManager(client)
	m.assemblyManager.AddAssembly(staticAssembly)
	m.assemblyManager.AddAssembly(mirrorAssembly)
	t.Logf("Verify setup.")
	assert.True(t, rioassembly.IsStaticAssembly(staticAssembly), "SetUp error: staticAssembly")
	assert.True(t, rioassembly.IsMirrorAssembly(mirrorAssembly), "SetUp error: mirrorAssembly")
	assert.Equal(t, m.assemblyManager.TranslateAssemblyUID(mirrorAssembly.UID), staticAssembly.UID)

	status := getRandomAssemblyStatus()
	now := metav1.Now()
	status.StartTime = &now
	m.SetAssemblyStatus(staticAssembly, status)

	t.Logf("Expect not to see a delete action.")
	verifyActions(t, m, []core.Action{getAction(), updateAction()})
}

func getAction() core.GetAction {
	return core.GetActionImpl{ActionImpl: core.ActionImpl{Verb: "get", Resource: schema.GroupVersionResource{Resource: "assemblys"}}}
}

func updateAction() core.UpdateAction {
	return core.UpdateActionImpl{ActionImpl: core.ActionImpl{Verb: "update", Resource: schema.GroupVersionResource{Resource: "assemblys"}, Subresource: "status"}}
}

func deleteAction() core.DeleteAction {
	return core.DeleteActionImpl{ActionImpl: core.ActionImpl{Verb: "delete", Resource: schema.GroupVersionResource{Resource: "assemblys"}}}
}

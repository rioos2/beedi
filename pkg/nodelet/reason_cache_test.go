/* Copyright (c) 2017 The RioCorp. */

package nodelet

/*
import (
	"testing"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
)

func TestReasonCache(t *testing.T) {
	// Create test sync result
	syncResult := riocontainer.PodSyncResult{}
	results := []*riocontainer.SyncResult{
		// reason cache should be set for SyncResult with StartContainer action and error
		riocontainer.NewSyncResult(riocontainer.StartContainer, "container_1"),
		// reason cache should not be set for SyncResult with StartContainer action but without error
		riocontainer.NewSyncResult(riocontainer.StartContainer, "container_2"),
		// reason cache should not be set for SyncResult with other actions
		riocontainer.NewSyncResult(riocontainer.KillContainer, "container_3"),
	}
	results[0].Fail(riocontainer.ErrRunContainer, "message_1")
	results[2].Fail(riocontainer.ErrKillContainer, "message_3")
	syncResult.AddSyncResult(results...)
	uid := types.UID("pod_1")

	reasonCache := NewReasonCache()
	reasonCache.Update(uid, syncResult)
	assertReasonInfo(t, reasonCache, uid, results[0], true)
	assertReasonInfo(t, reasonCache, uid, results[1], false)
	assertReasonInfo(t, reasonCache, uid, results[2], false)

	reasonCache.Remove(uid, results[0].Target.(string))
	assertReasonInfo(t, reasonCache, uid, results[0], false)
}

func assertReasonInfo(t *testing.T, cache *ReasonCache, uid types.UID, result *riocontainer.SyncResult, found bool) {
	name := result.Target.(string)
	actualReason, actualMessage, ok := cache.Get(uid, name)
	if ok && !found {
		t.Fatalf("unexpected cache hit: %v, %q", actualReason, actualMessage)
	}
	if !ok && found {
		t.Fatalf("corresponding reason info not found")
	}
	if !found {
		return
	}
	reason := result.Error
	message := result.Message
	if actualReason != reason || actualMessage != message {
		t.Errorf("expected %v %q, got %v %q", reason, message, actualReason, actualMessage)
	}
}
*/

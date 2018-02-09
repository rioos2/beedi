/*Copyright (c) 2018 Rio Advancement Inc.*/

package queue

import (
	"testing"
	"time"

	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/clock"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
)

func newTestBasicWorkQueue() (*basicWorkQueue, *clock.FakeClock) {
	fakeClock := clock.NewFakeClock(time.Now())
	wq := &basicWorkQueue{
		clock: fakeClock,
		queue: make(map[string]time.Time),
	}
	return wq, fakeClock
}

func compareResults(t *testing.T, expected, actual []string) {
	expectedSet := sets.NewString()
	for _, u := range expected {
		expectedSet.Insert(string(u))
	}
	actualSet := sets.NewString()
	for _, u := range actual {
		actualSet.Insert(string(u))
	}
	if !expectedSet.Equal(actualSet) {
		t.Errorf("Expected %#v, got %#v", expectedSet.List(), actualSet.List())
	}
}

func TestGetWork(t *testing.T) {
	q, clock := newTestBasicWorkQueue()
	q.Enqueue(string("foo1"), -1*time.Minute)
	q.Enqueue(string("foo2"), -1*time.Minute)
	q.Enqueue(string("foo3"), 1*time.Minute)
	q.Enqueue(string("foo4"), 1*time.Minute)
	expected := []string{string("foo1"), string("foo2")}
	compareResults(t, expected, q.GetWork())
	compareResults(t, []string{}, q.GetWork())
	// Dial the time to 1 hour ahead.
	clock.Step(time.Hour)
	expected = []string{string("foo3"), string("foo4")}
	compareResults(t, expected, q.GetWork())
	compareResults(t, []string{}, q.GetWork())
}

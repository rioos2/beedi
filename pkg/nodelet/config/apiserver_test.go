/* Copyright (c) 2018 Rio Advancement Inc. */

package config

import (
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	apiequality "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/equality"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
)

type fakeJobLW struct {
	listResp  runtime.Object
	watchResp watch.Interface
}

func (lw fakeJobLW) List(options metav1.ListOptions) (runtime.Object, error) {
	return lw.listResp, nil
}

func (lw fakeJobLW) Watch(options metav1.ListOptions) (watch.Interface, error) {
	return lw.watchResp, nil
}

var _ cache.ListerWatcher = fakeJobLW{}

func TestNewSourceApiserver_UpdatesAndMultipleJobs(t *testing.T) {
	job1v1 := &v1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: "p"},
		Spec:       &v1.Spec{Group: v1.AssemblyJob}}
	job1v2 := &v1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: "p"},
		Spec:       &v1.Spec{Group: v1.ServiceJob}}
	job2 := &v1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: "q"},
		Spec:       &v1.Spec{Group: v1.BackupJob}}

	// Setup fake api client.
	fakeWatch := watch.NewFake()
	lw := fakeJobLW{
		listResp:  &v1.JobList{Items: []v1.Job{*job1v1}},
		watchResp: fakeWatch,
	}

	ch := make(chan interface{})

	newSourceApiserverFromLW(lw, ch)

	got, ok := <-ch
	if !ok {
		t.Errorf("Unable to read from channel when expected")
	}
	update := got.(riotypes.JobUpdate)
	expected := CreateJobUpdate(v1.UnknownJobs, riotypes.ApiserverSource, job1v1)
	if !apiequality.Semantic.DeepEqual(expected, update) {
		t.Errorf("Expected %#v; Got %#v", expected, update)
	}

	// Add another job
	fakeWatch.Add(job2)
	got, ok = <-ch
	if !ok {
		t.Errorf("Unable to read from channel when expected")
	}
	update = got.(riotypes.JobUpdate)
	// Could be sorted either of these two ways:
	expectedA := CreateJobUpdate(v1.UnknownJobs, riotypes.ApiserverSource, job1v1, job2)
	expectedB := CreateJobUpdate(v1.UnknownJobs, riotypes.ApiserverSource, job2, job1v1)

	if !apiequality.Semantic.DeepEqual(expectedA, update) && !apiequality.Semantic.DeepEqual(expectedB, update) {
		t.Errorf("Expected %#v or %#v, Got %#v", expectedA, expectedB, update)
	}

	// Modify job1
	fakeWatch.Modify(job1v2)
	got, ok = <-ch
	if !ok {
		t.Errorf("Unable to read from channel when expected")
	}
	update = got.(riotypes.JobUpdate)
	expectedA = CreateJobUpdate(v1.UnknownJobs, riotypes.ApiserverSource, job1v2, job2)
	expectedB = CreateJobUpdate(v1.UnknownJobs, riotypes.ApiserverSource, job2, job1v2)

	if !apiequality.Semantic.DeepEqual(expectedA, update) && !apiequality.Semantic.DeepEqual(expectedB, update) {
		t.Errorf("Expected %#v or %#v, Got %#v", expectedA, expectedB, update)
	}

	// Delete job1
	fakeWatch.Delete(job1v2)
	got, ok = <-ch
	if !ok {
		t.Errorf("Unable to read from channel when expected")
	}
	update = got.(riotypes.JobUpdate)
	expected = CreateJobUpdate(v1.UnknownJobs, riotypes.ApiserverSource, job2)
	if !apiequality.Semantic.DeepEqual(expected, update) {
		t.Errorf("Expected %#v, Got %#v", expected, update)
	}

	// Delete job2
	fakeWatch.Delete(job2)
	got, ok = <-ch
	if !ok {
		t.Errorf("Unable to read from channel when expected")
	}
	update = got.(riotypes.JobUpdate)
	expected = CreateJobUpdate(v1.UnknownJobs, riotypes.ApiserverSource)
	if !apiequality.Semantic.DeepEqual(expected, update) {
		t.Errorf("Expected %#v, Got %#v", expected, update)
	}
}

func TestNewSourceApiserver_TwoNamespacesSameName(t *testing.T) {
	job1 := v1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: "p", Namespace: "one"},
		Spec:       &v1.Spec{Group: v1.AssemblyJob}}
	job2 := v1.Job{
		ObjectMeta: metav1.ObjectMeta{Name: "p", Namespace: "two"},
		Spec:       &v1.Spec{Group: v1.ServiceJob}}

	// Setup fake api client.
	fakeWatch := watch.NewFake()
	lw := fakeJobLW{
		listResp:  &v1.JobList{Items: []v1.Job{job1, job2}},
		watchResp: fakeWatch,
	}

	ch := make(chan interface{})

	newSourceApiserverFromLW(lw, ch)

	got, ok := <-ch
	if !ok {
		t.Errorf("Unable to read from channel when expected")
	}
	update := got.(riotypes.JobUpdate)
	// Make sure that we get both jobs.  Catches bug #2294.
	if !(len(update.Jobs) == 2) {
		t.Errorf("Expected %d, Got %d", 2, len(update.Jobs))
	}

	// Delete job1
	fakeWatch.Delete(&job1)
	got, ok = <-ch
	if !ok {
		t.Errorf("Unable to read from channel when expected")
	}
	update = got.(riotypes.JobUpdate)
	if !(len(update.Jobs) == 1) {
		t.Errorf("Expected %d, Got %d", 1, len(update.Jobs))
	}
}

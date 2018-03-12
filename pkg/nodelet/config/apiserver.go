/* Copyright (c) 2018 Rio Advancement Inc. */

// Reads the pod configuration from the Rioos apiserver.
package config

import (
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
)

// NewSourceApiserver creates a config source that watches and pulls from the apiserver.
func NewSourceApiserver(c clientset.Interface, nodeID string, updates chan<- interface{}) {
	// TODO: fieldSelector doesn't form expected query (node_id=<nodeID>)
	// fields.OneTermEqualSelector(api.JobHostField, nodeID)
	lw := jobListWatchFromClient(c.Core().RESTClient(), "jobs", metav1.NamespaceAll, nil)
	newSourceApiserverFromLW(lw, nodeID, updates)
}

// NewListWatchFromClient creates a new ListWatch from the specified jobclient, resource, and field selector.
func jobListWatchFromClient(c cache.Getter, resource string, namespace string, fieldSelector fields.Selector) *cache.ListWatch {
	listFunc := func(options metav1.ListOptions) (runtime.Object, error) {
		obj, err := c.Get().
			Resource(resource).
			SubResource("node").
			VersionedParams(&options, metav1.ParameterCodec).
			FieldsSelectorParam(fieldSelector).
			Do().
			Get()
		return obj, err
	}
	watchFunc := func(options metav1.ListOptions) (watch.Interface, error) {
		options.Watch = true
		return c.Watch().
			Namespace(namespace).
			Resource(resource).
			VersionedParams(&options, metav1.ParameterCodec).
			FieldsSelectorParam(fieldSelector).
			Watch()
	}
	return &cache.ListWatch{ListFunc: listFunc, WatchFunc: watchFunc}
}

// newSourceApiserverFromLW holds creates a config source that watches and pulls from the apiserver.
func newSourceApiserverFromLW(lw cache.ListerWatcher, nodeID string, updates chan<- interface{}) {
	send := func(objs []interface{}) {
		var jobs []*v1.Job
		for _, o := range objs {
			jobs = append(jobs, o.(*v1.Job))
		}
		updates <- nodetypes.JobUpdate{Jobs: jobs, Op: v1.UnknownJobs, Source: nodetypes.ApiserverSource}
	}
	// options :=
	cache.NewReflector(lw, &v1.Job{}, cache.NewUndeltaStore(send, cache.MetaNamespaceKeyFunc), 0).Run(metav1.ListOptions{NodeId: nodeID})
}

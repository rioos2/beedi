/* Copyright 2015 The Rioos Authors. */

// Reads the pod configuration from the Rioos apiserver.
package config

import (
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"

)

// NewSourceApiserver creates a config source that watches and pulls from the apiserver.
func NewSourceApiserver(c clientset.Interface, nodeID string, updates chan<- interface{}) {
	lw := cache.NewListWatchFromClient(c.Core().RESTClient(), "jobs", metav1.NamespaceAll, fields.OneTermEqualSelector(api.JobHostField, nodeID))
	newSourceApiserverFromLW(lw, updates)
}

// newSourceApiserverFromLW holds creates a config source that watches and pulls from the apiserver.
func newSourceApiserverFromLW(lw cache.ListerWatcher, updates chan<- interface{}) {
	send := func(objs []interface{}) {
   glog.V(4).Infof("*************new Source Apiserver FromLW*************")
		var jobs []*v1.Job
		for _, o := range objs {
			jobs = append(jobs, o.(*v1.Job))
		}
		updates <- nodetypes.JobUpdate{Jobs: jobs, Op: v1.UnknownJobs, Source: nodetypes.ApiserverSource}
	}
	cache.NewReflector(lw, &v1.Job{}, cache.NewUndeltaStore(send, cache.MetaNamespaceKeyFunc), 0).Run()
}

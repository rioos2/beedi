/*Copyright (c) 2018 Rio Advancement Inc.*/

package testing

import (
	"time"

	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

type fakeCache struct {
	runtime rioruntime.Provisioner
}

func NewFakeCache(runtime rioruntime.Provisioner) rioruntime.Cache {
	return &fakeCache{runtime: runtime}
}

func (c *fakeCache) Get(id string) (*rioruntime.PodStatus, error) {
	return c.runtime.GetPodStatus(id, "", "")
}

func (c *fakeCache) GetNewerThan(id string, minTime time.Time) (*rioruntime.PodStatus, error) {
	return c.Get(id)
}

func (c *fakeCache) Set(id string, status *rioruntime.PodStatus, err error, timestamp time.Time) {
}

func (c *fakeCache) Delete(id string) {
}

func (c *fakeCache) UpdateTime(_ time.Time) {
}

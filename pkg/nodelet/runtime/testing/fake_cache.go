/*Copyright (c) 2018 Rio Advancement Inc.*/

package testing

import (
	"time"

	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

type fakeCache struct {
	runtime rioruntime.Provisioner
}

func NewFakeCache(runtime rioruntime.Provisioner) rioruntime.Cache {
	return &fakeCache{runtime: runtime}
}

func (c *fakeCache) Get(id string) (*rioruntime.AssemblyStatus, error) {
	return &rioruntime.AssemblyStatus{}, nil
	// return c.runtime.GetAssemblyStatus(id, "", "")
}

func (c *fakeCache) GetNewerThan(id string, minTime time.Time) (*rioruntime.AssemblyStatus, error) {
	return c.Get(id)
}

func (c *fakeCache) Set(id string, status *rioruntime.AssemblyStatus, err error, timestamp time.Time) {
}

func (c *fakeCache) Delete(id string) {
}

func (c *fakeCache) UpdateTime(_ time.Time) {
}

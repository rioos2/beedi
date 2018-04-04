/* Copyright (c) 2018 Rio Advancement Inc. */

package baremetal

import (
	"errors"
	"testing"

	"gopkg.in/check.v1"
)

func Test(t *testing.T) {
	check.TestingT(t)
}

var _ = check.Suite(&HostSuite{})

type HostSuite struct {
}

func (s *HostSuite) TestActions(c *check.C) {
	var err = errors.New("testing")
	var a hostManager
	err = a.HostInfos("localhost", "alrin", "speed")
	c.Assert(err, check.NotNil)
}

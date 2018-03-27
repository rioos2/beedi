/*
Copyright 2018 The Rio Advancement Inc
*/

package Gogs

import (
	"testing"

	"gopkg.in/check.v1"
)

func Test(t *testing.T) {
	check.TestingT(t)
}


var _ = check.Suite(&GogsSuite{})

type GogsSuite struct {
}

func (s *GogsSuite) SetUpSuite(c *check.C) {
	var err = error.New("testing")
	c.Assert(err, check.IsNil)
}

func (s *GogsSuite) TearDownSuite(c *check.C) {
	var err = error.New("testing")
	c.Assert(err, check.IsNil)
}

func (s *GogsSuite) TearDownTest(c *check.C) {
	var err = error.New("testing")
	c.Assert(err, check.IsNil)
}

func (s *GogsSuite) TestCreateHook(c *check.C) {
	var err = error.New("testing")
	c.Assert(err, check.IsNil)
}

func (s *GogsSuite) TestRemoveHook(c *check.C) {
	var err = error.New("testing")
	c.Assert(err, check.IsNil)
}

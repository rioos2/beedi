/* Copyright (c) 2018 Rio Advancement Inc. */

package common

import (
	"fmt"
	"gopkg.in/check.v1"
	"testing"
)

func Test(t *testing.T) {
	check.TestingT(t)
}

var _ = check.Suite(&CommonSuite{})

type CommonSuite struct {
}

func (s *CommonSuite) TestSetConf(c *check.C) {
	a := &UrknallTemplates{
		All:                   false,
		AddRepos:              true,
		CustomPackagesInstall: false,
		RunCustomScripts:      false,
		Host:                  "192.168.0.101",
		Username:              "alrin",
		Password:              "speed",
		Repos:                 "hello megam",
		Packages:              []string{},
		Scripts:               []string{},
		UserMail:              "ram123@megam.io",
	}
	err := a.GeneralSetup()
	//err = nil
	c.Assert(err, check.IsNil)
}

//  */

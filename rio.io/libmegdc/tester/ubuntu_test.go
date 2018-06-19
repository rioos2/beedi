/* Copyright (c) 2018 Rio Advancement Inc. */

package tester

import (
	"bytes"
	"errors"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/rio.io/megdc/handler"
	"gopkg.in/check.v1"
	"io"
	"os"
	"testing"
)

func Test(t *testing.T) {
	check.TestingT(t)
}

var _ = check.Suite(&HostSuite{})

type HostSuite struct {
}

type Temp struct {
	All              bool               `json:"all"`
	LvmInstall       bool               `json:"lvminstall"`
	FormatPartitions bool               `json:"formatfartiontions"`
	DeletePartitions bool               `json:"deletepartitions"`
	NetworkInfo      bool               `json:"networkinfo"`
	ParseExistLvm    bool               `json:"parseexistlvm"`
	RemoveLvm        bool               `json:"removelvm"`
	Host             string             `json:"ipaddress"`
	Disks            apihelpers.MapFlag `json:"osds"`
	Mount            apihelpers.MapFlag `json:"mount"`
	LvPaths          apihelpers.MapFlag `json:"lvpaths"`
	VgName           string             `json:"vgname"`
	PvName           string             `json:"pvname"`
	Username         string             `json:"username"`
	Password         string             `json:"password"`
	UserMail         string             `json:"email"`
}

func (s *HostSuite) TestSetConf(c *check.C) {
}

func runner(packages []string, i *handler.WrappedParms) string {
	var outBuffer bytes.Buffer

	inputs := map[string]string{"email": "info@megam.io", "hostid": "1"}

	writer := io.MultiWriter(&outBuffer, os.Stdout)
	i.IfNoneAddPackages(packages)
	if h, err := handler.NewHandler(i); err != nil {
		return err.Error()
	} else if err := h.Run(writer, inputs); err != nil {
		return err.Error()
	}

	s := outBuffer.String()
	return s
}

func (s *HostSuite) TestRunners(c *check.C) {
	z := Temp{NetworkInfo: true, Host: "192.168.0.143:22", Username: "megam", Password: "megam"}
	f := handler.NewWrap(&z)
	ss := runner([]string{"NetworkInfo"}, f)

	err := errors.New("testing")
	c.Assert(nil, check.NotNil)
}

// */

/* Copyright (c) 2018 Rio Advancement Inc. */

package baremetal

import (
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	// "gitlab.com/rioos/beedi/rio.io/install"
	"regexp"
	"strconv"
)

var (
	leadingInt = regexp.MustCompile(`^[-+]?\d+`)
	leadingMem = regexp.MustCompile(`^[-+]?\d+`)
)

const (
	StdRAMSize  = 3700
	StdCPU      = 2
	StdRootSize = 40
)

func IsMasterSelected(i *apihelpers.Installer) bool {
	// TODO not implemented
	return false
}

func IsMaster(i *apihelpers.Installer) bool {
	// TODO not implemented
	return false
}

func ParseLeadingInt(s string) (int64, error) {
	s = leadingInt.FindString(s)
	if s == "" { // add this if you don't want error on "xx" etc
		return 0, nil
	}
	return strconv.ParseInt(s, 10, 64)
}

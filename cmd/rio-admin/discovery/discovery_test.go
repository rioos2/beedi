/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package discovery

import (
	"testing"

	rioadm "gitlab.com/rioos/beedi/cmd/rio-admin/apis"
)

func TestFor(t *testing.T) {
	tests := []struct {
		d      rioadm.NodeConfiguration
		expect bool
	}{
		{d: rioadm.NodeConfiguration{}, expect: false},
		{
			d: rioadm.NodeConfiguration{
				DiscoveryFile: "notnil",
			},
			expect: false,
		},
		{
			d: rioadm.NodeConfiguration{
				DiscoveryFile: "https://localhost",
			},
			expect: false,
		},
		{
			d: rioadm.NodeConfiguration{
				DiscoveryFile: "notnil",
			},
			expect: false,
		},
		{
			d: rioadm.NodeConfiguration{
				DiscoveryToken: "foo.bar@foobar",
			},
			expect: false,
		},
	}
	for _, rt := range tests {
		_, actual := For(&rt.d)
		if (actual == nil) != rt.expect {
			t.Errorf(
				"failed For:\n\texpected: %t\n\t  actual: %t",
				rt.expect,
				(actual == nil),
			)
		}
	}
}

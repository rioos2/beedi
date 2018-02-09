// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	// "testing"
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
)

type FakeAssemblysmetric struct {
	Fake *FakeAutoscalingv1
}

func (c *FakeAssemblysmetric) List(id string) (result v2.AssemblyMetricsInfo, err error) {
	return fakeResult(), nil
}

func fakeResult() v2.AssemblyMetricsInfo {
	return v2.AssemblyMetricsInfo{
		"assembly001": 90, "assembly002": 90, "assembly003": 50,
	}
}

// +build linux

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package cm

import (
	"reflect"
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

func Test(t *testing.T) {
	tests := []struct {
		input    string
		expected *map[v1.ResourceName]int64
	}{
		{
			input:    "memory",
			expected: nil,
		},
		{
			input:    "memory=a",
			expected: nil,
		},
		{
			input:    "memory=a%",
			expected: nil,
		},
		{
			input:    "memory=200%",
			expected: nil,
		},
		{
			input: "memory=0%",
			expected: &map[v1.ResourceName]int64{
				v1.ResourceMemory: 0,
			},
		},
		{
			input: "memory=100%",
			expected: &map[v1.ResourceName]int64{
				v1.ResourceMemory: 100,
			},
		},
		{
			// need to change this when CPU is added as a supported resource
			input:    "memory=100%,cpu=50%",
			expected: nil,
		},
	}
	for _, test := range tests {
		m := componentconfig.ConfigurationMap{}
		m.Set(test.input)
		actual, err := ParseQOSReserved(m)
		if actual != nil && test.expected == nil {
			t.Errorf("Unexpected success, input: %v, expected: %v, actual: %v, err: %v", test.input, test.expected, actual, err)
		}
		if actual == nil && test.expected != nil {
			t.Errorf("Unexpected failure, input: %v, expected: %v, actual: %v, err: %v", test.input, test.expected, actual, err)
		}
		if (actual == nil && test.expected == nil) || reflect.DeepEqual(*actual, *test.expected) {
			continue
		}
		t.Errorf("Unexpected result, input: %v, expected: %v, actual: %v, err: %v", test.input, test.expected, actual, err)
	}
}

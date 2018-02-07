// +build linux

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package cm

import "testing"

func TestLibcontainerAdapterAdaptToSystemd(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{
			input:    "/",
			expected: "-.slice",
		},
		{
			input:    "/system.slice",
			expected: "system.slice",
		},
		{
			input:    "/system.slice/Burstable",
			expected: "system-Burstable.slice",
		},
		{
			input:    "/Burstable.slice/Burstable-pod_123.slice",
			expected: "Burstable-pod_123.slice",
		},
		{
			input:    "/test.slice/test-a.slice/test-a-b.slice",
			expected: "test-a-b.slice",
		},
		{
			input:    "/test.slice/test-a.slice/test-a-b.slice/Burstable",
			expected: "test-a-b-Burstable.slice",
		},
		{
			input:    "/Burstable",
			expected: "Burstable.slice",
		},
		{
			input:    "/Burstable/pod_123",
			expected: "Burstable-pod_123.slice",
		},
		{
			input:    "/BestEffort/pod_6c1a4e95-6bb6-11e6-bc26-28d2444e470d",
			expected: "BestEffort-pod_6c1a4e95_6bb6_11e6_bc26_28d2444e470d.slice",
		},
	}
	for _, testCase := range testCases {
		f := newLibcontainerAdapter(libcontainerSystemd)
		if actual := f.adaptName(CgroupName(testCase.input), false); actual != testCase.expected {
			t.Errorf("Unexpected result, input: %v, expected: %v, actual: %v", testCase.input, testCase.expected, actual)
		}
	}
}

func TestLibcontainerAdapterAdaptToSystemdAsCgroupFs(t *testing.T) {
	testCases := []struct {
		input    string
		expected string
	}{
		{
			input:    "/",
			expected: "/",
		},
		{
			input:    "/Burstable",
			expected: "Burstable.slice/",
		},
		{
			input:    "/Burstable/pod_123",
			expected: "Burstable.slice/Burstable-pod_123.slice/",
		},
		{
			input:    "/BestEffort/pod_6c1a4e95-6bb6-11e6-bc26-28d2444e470d",
			expected: "BestEffort.slice/BestEffort-pod_6c1a4e95_6bb6_11e6_bc26_28d2444e470d.slice/",
		},
	}
	for _, testCase := range testCases {
		f := newLibcontainerAdapter(libcontainerSystemd)
		if actual := f.adaptName(CgroupName(testCase.input), true); actual != testCase.expected {
			t.Errorf("Unexpected result, input: %v, expected: %v, actual: %v", testCase.input, testCase.expected, actual)
		}
	}
}

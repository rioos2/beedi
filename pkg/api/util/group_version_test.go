// Copyright (c) 2018 Rio Advancement Inc.

package util

import "testing"

func TestGetVersion(t *testing.T) {
	testCases := []struct {
		groupVersion string
		output       string
	}{
		{
			"v1",
			"v1",
		},
		{
			"extensions/v1beta1",
			"v1beta1",
		},
	}
	for _, test := range testCases {
		actual := GetVersion(test.groupVersion)
		if test.output != actual {
			t.Errorf("expect version: %s, got: %s\n", test.output, actual)
		}
	}
}

func TestGetGroup(t *testing.T) {
	testCases := []struct {
		groupVersion string
		output       string
	}{
		{
			"v1",
			"",
		},
		{
			"extensions/v1beta1",
			"extensions",
		},
	}
	for _, test := range testCases {
		actual := GetGroup(test.groupVersion)
		if test.output != actual {
			t.Errorf("expect version: %s, got: %s\n", test.output, actual)
		}
	}
}

func TestGetGroupVersion(t *testing.T) {
	testCases := []struct {
		group   string
		version string
		output  string
	}{
		{
			"",
			"v1",
			"v1",
		},
		{
			"extensions",
			"",
			"extensions/",
		},
		{
			"extensions",
			"v1beta1",
			"extensions/v1beta1",
		},
	}
	for _, test := range testCases {
		actual := GetGroupVersion(test.group, test.version)
		if test.output != actual {
			t.Errorf("expect version: %s, got: %s\n", test.output, actual)
		}
	}
}

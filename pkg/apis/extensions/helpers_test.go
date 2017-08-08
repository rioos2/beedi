// Copyright (c) 2017 RioCorp Inc.

package extensions

import (
	"reflect"
	"testing"
)

func TestPodAnnotationsFromSysctls(t *testing.T) {
	type Test struct {
		sysctls       []string
		expectedValue string
	}
	for _, test := range []Test{
		{sysctls: []string{"a.b"}, expectedValue: "a.b"},
		{sysctls: []string{"a.b", "c.d"}, expectedValue: "a.b,c.d"},
		{sysctls: []string{"a.b", "a.b"}, expectedValue: "a.b,a.b"},
		{sysctls: []string{}, expectedValue: ""},
		{sysctls: nil, expectedValue: ""},
	} {
		a := PodAnnotationsFromSysctls(test.sysctls)
		if a != test.expectedValue {
			t.Errorf("wrong value for %v: got=%q wanted=%q", test.sysctls, a, test.expectedValue)
		}
	}
}

func TestSysctlsFromPodSecurityPolicyAnnotation(t *testing.T) {
	type Test struct {
		expectedValue []string
		annotation    string
	}
	for _, test := range []Test{
		{annotation: "a.b", expectedValue: []string{"a.b"}},
		{annotation: "a.b,c.d", expectedValue: []string{"a.b", "c.d"}},
		{annotation: "a.b,a.b", expectedValue: []string{"a.b", "a.b"}},
		{annotation: "", expectedValue: []string{}},
	} {
		sysctls, err := SysctlsFromPodSecurityPolicyAnnotation(test.annotation)
		if err != nil {
			t.Errorf("error for %q: %v", test.annotation, err)
		}
		if !reflect.DeepEqual(sysctls, test.expectedValue) {
			t.Errorf("wrong value for %q: got=%v wanted=%v", test.annotation, sysctls, test.expectedValue)
		}
	}
}

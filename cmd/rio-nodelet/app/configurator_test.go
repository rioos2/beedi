/* Copyright (c) 2018 Rio Advancement Inc.  */

package app

import (
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
)

func TestValueOfAllocatableResources(t *testing.T) {
	testCases := []struct {
		rioReserved    string
		systemReserved string
		errorExpected  bool
		name           string
	}{
		{
			rioReserved:    "cpu=200m,memory=-150G",
			systemReserved: "cpu=200m,memory=15Ki",
			errorExpected:  true,
			name:           "negative quantity value",
		},
		{
			rioReserved:    "cpu=200m,memory=150Gi",
			systemReserved: "cpu=200m,memory=15Ky",
			errorExpected:  true,
			name:           "invalid quantity unit",
		},
		{
			rioReserved:    "cpu=200m,memory=15G",
			systemReserved: "cpu=200m,memory=15Ki",
			errorExpected:  false,
			name:           "Valid resource quantity",
		},
	}

	for _, test := range testCases {
		rioReservedCM := make(componentconfig.ConfigurationMap)
		systemReservedCM := make(componentconfig.ConfigurationMap)

		rioReservedCM.Set(test.rioReserved)
		systemReservedCM.Set(test.systemReserved)

		_, err1 := parseResourceList(rioReservedCM)
		_, err2 := parseResourceList(systemReservedCM)
		if test.errorExpected {
			if err1 == nil && err2 == nil {
				t.Errorf("%s: error expected", test.name)
			}
		} else {
			if err1 != nil || err2 != nil {
				t.Errorf("%s: unexpected error: %v, %v", test.name, err1, err2)
			}
		}
	}
}

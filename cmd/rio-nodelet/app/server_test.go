/* Copyright (c) 2017 RioCorp Inc.  */

package app

import (
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
)

func TestValueOfAllocatableResources(t *testing.T) {
	testCases := []struct {
		rioOSReserved   string
		systemReserved string
		errorExpected  bool
		name           string
	}{
		{
			rioOSReserved:   "cpu=200m,memory=-150G",
			systemReserved: "cpu=200m,memory=15Ki",
			errorExpected:  true,
			name:           "negative quantity value",
		},
		{
			rioOSReserved:   "cpu=200m,memory=150Gi",
			systemReserved: "cpu=200m,memory=15Ky",
			errorExpected:  true,
			name:           "invalid quantity unit",
		},
		{
			rioOSReserved:   "cpu=200m,memory=15G",
			systemReserved: "cpu=200m,memory=15Ki",
			errorExpected:  false,
			name:           "Valid resource quantity",
		},
	}

	for _, test := range testCases {
		rioOSReservedCM := make(componentconfig.ConfigurationMap)
		systemReservedCM := make(componentconfig.ConfigurationMap)

		rioOSReservedCM.Set(test.rioOSReserved)
		systemReservedCM.Set(test.systemReserved)

		_, err1 := parseResourceList(rioOSReservedCM)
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

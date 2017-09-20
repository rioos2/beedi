// Copyright (c) 2017 RioCorp Inc.

package v1beta1_test
/*
import (
	"reflect"
	"testing"

	api "gitlab.com/rioos/beedi/pkg/apis/abac"
	"gitlab.com/rioos/beedi/pkg/apis/abac/v1beta1"
	"k8s.io/apiserver/pkg/authentication/user"
)

func TestV1Beta1Conversion(t *testing.T) {
	testcases := map[string]struct {
		old      *v1beta1.Policy
		expected *api.Policy
	}{
		// specifying a user is preserved
		"user": {
			old:      &v1beta1.Policy{Spec: v1beta1.PolicySpec{User: "bob"}},
			expected: &api.Policy{Spec: api.PolicySpec{User: "bob"}},
		},

		// specifying a group is preserved
		"group": {
			old:      &v1beta1.Policy{Spec: v1beta1.PolicySpec{Group: "mygroup"}},
			expected: &api.Policy{Spec: api.PolicySpec{Group: "mygroup"}},
		},

		// specifying * for user or group maps to all authenticated subjects
		"* user": {
			old:      &v1beta1.Policy{Spec: v1beta1.PolicySpec{User: "*"}},
			expected: &api.Policy{Spec: api.PolicySpec{Group: user.AllAuthenticated}},
		},
		"* group": {
			old:      &v1beta1.Policy{Spec: v1beta1.PolicySpec{Group: "*"}},
			expected: &api.Policy{Spec: api.PolicySpec{Group: user.AllAuthenticated}},
		},
	}
	for k, tc := range testcases {
		internal := &api.Policy{}
		if err := api.Scheme.Convert(tc.old, internal, nil); err != nil {
			t.Errorf("%s: unexpected error: %v", k, err)
		}
		if !reflect.DeepEqual(internal, tc.expected) {
			t.Errorf("%s: expected\n\t%#v, got \n\t%#v", k, tc.expected, internal)
		}
	}
}
*/

// Copyright (c) 2018 Rio Advancement Inc.

package path

import (
	"strings"
	"testing"
)

func TestValidatePathSegmentName(t *testing.T) {
	testcases := map[string]struct {
		Name        string
		Prefix      bool
		ExpectedMsg string
	}{
		"empty": {
			Name:        "",
			Prefix:      false,
			ExpectedMsg: "",
		},
		"empty,prefix": {
			Name:        "",
			Prefix:      true,
			ExpectedMsg: "",
		},

		"valid": {
			Name:        "foo.bar.baz",
			Prefix:      false,
			ExpectedMsg: "",
		},
		"valid,prefix": {
			Name:        "foo.bar.baz",
			Prefix:      true,
			ExpectedMsg: "",
		},

		// Make sure mixed case, non DNS subdomain characters are tolerated
		"valid complex": {
			Name:        "sha256:ABCDEF012345@ABCDEF012345",
			Prefix:      false,
			ExpectedMsg: "",
		},
		// Make sure non-ascii characters are tolerated
		"valid extended charset": {
			Name:        "Iñtërnâtiônàlizætiøn",
			Prefix:      false,
			ExpectedMsg: "",
		},

		"dot": {
			Name:        ".",
			Prefix:      false,
			ExpectedMsg: ".",
		},
		"dot leading": {
			Name:        ".test",
			Prefix:      false,
			ExpectedMsg: "",
		},
		"dot,prefix": {
			Name:        ".",
			Prefix:      true,
			ExpectedMsg: "",
		},

		"dot dot": {
			Name:        "..",
			Prefix:      false,
			ExpectedMsg: "..",
		},
		"dot dot leading": {
			Name:        "..test",
			Prefix:      false,
			ExpectedMsg: "",
		},
		"dot dot,prefix": {
			Name:        "..",
			Prefix:      true,
			ExpectedMsg: "",
		},

		"slash": {
			Name:        "foo/bar",
			Prefix:      false,
			ExpectedMsg: "/",
		},
		"slash,prefix": {
			Name:        "foo/bar",
			Prefix:      true,
			ExpectedMsg: "/",
		},

		"percent": {
			Name:        "foo%bar",
			Prefix:      false,
			ExpectedMsg: "%",
		},
		"percent,prefix": {
			Name:        "foo%bar",
			Prefix:      true,
			ExpectedMsg: "%",
		},
	}

	for k, tc := range testcases {
		msgs := ValidatePathSegmentName(tc.Name, tc.Prefix)
		if len(tc.ExpectedMsg) == 0 && len(msgs) > 0 {
			t.Errorf("%s: expected no message, got %v", k, msgs)
		}
		if len(tc.ExpectedMsg) > 0 && len(msgs) == 0 {
			t.Errorf("%s: expected error message, got none", k)
		}
		if len(tc.ExpectedMsg) > 0 && !strings.Contains(msgs[0], tc.ExpectedMsg) {
			t.Errorf("%s: expected message containing %q, got %v", k, tc.ExpectedMsg, msgs[0])
		}
	}
}

func TestValidateWithMultiErrors(t *testing.T) {
	testcases := map[string]struct {
		Name        string
		Prefix      bool
		ExpectedMsg []string
	}{
		"slash,percent": {
			Name:        "foo//bar%",
			Prefix:      false,
			ExpectedMsg: []string{"may not contain '/'", "may not contain '%'"},
		},
		"slash,percent,prefix": {
			Name:        "foo//bar%",
			Prefix:      true,
			ExpectedMsg: []string{"may not contain '/'", "may not contain '%'"},
		},
	}

	for k, tc := range testcases {
		msgs := ValidatePathSegmentName(tc.Name, tc.Prefix)
		if len(tc.ExpectedMsg) == 0 && len(msgs) > 0 {
			t.Errorf("%s: expected no message, got %v", k, msgs)
		}
		if len(tc.ExpectedMsg) > 0 && len(msgs) == 0 {
			t.Errorf("%s: expected error message, got none", k)
		}
		if len(tc.ExpectedMsg) > 0 {
			for i := 0; i < len(tc.ExpectedMsg); i++ {
				if msgs[i] != tc.ExpectedMsg[i] {
					t.Errorf("%s: expected message containing %q, got %v", k, tc.ExpectedMsg[i], msgs[i])
				}
			}
		}
	}
}

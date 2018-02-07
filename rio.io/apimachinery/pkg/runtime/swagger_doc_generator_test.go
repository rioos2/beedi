// Copyright (c) 2018 Rio Advancement Inc.

package runtime

import (
	"testing"
)

func TestFmtRawDoc(t *testing.T) {
	tests := []struct {
		t, expected string
	}{
		{"aaa\n  --- asd\n TODO: tooooodo\n toooodoooooo\n", "aaa"},
		{"aaa\nasd\n TODO: tooooodo\nbbbb\n --- toooodoooooo\n", "aaa asd bbbb"},
		{" TODO: tooooodo\n", ""},
		{"Par1\n\nPar2\n\n", "Par1\\n\\nPar2"},
		{"", ""},
		{" ", ""},
		{" \n", ""},
		{" \n\n ", ""},
		{"Example:\n\tl1\n\t\tl2\n", "Example:\\n\\tl1\\n\\t\\tl2"},
	}

	for _, test := range tests {
		if o := fmtRawDoc(test.t); o != test.expected {
			t.Fatalf("Expected: %q, got %q", test.expected, o)
		}
	}
}

// Copyright (c) 2018 Rio Advancement Inc.

package strings

import (
	"testing"
)

func TestEscapePluginName(t *testing.T) {
	testCases := []struct {
		input  string
		output string
	}{
		{"rioos.sh/blah", "rioos.sh~blah"},
		{"blah/blerg/borg", "blah~blerg~borg"},
		{"rioos.sh", "rioos.sh"},
	}
	for i, tc := range testCases {
		escapee := EscapePluginName(tc.input)
		if escapee != tc.output {
			t.Errorf("case[%d]: expected (%q), got (%q)", i, tc.output, escapee)
		}
		original := UnescapePluginName(escapee)
		if original != tc.input {
			t.Errorf("case[%d]: expected (%q), got (%q)", i, tc.input, original)
		}
	}
}

func TestEscapeQualifiedNameForDisk(t *testing.T) {
	testCases := []struct {
		input  string
		output string
	}{
		{"rioos.sh/blah", "rioos.sh~blah"},
		{"blah/blerg/borg", "blah~blerg~borg"},
		{"rioos.sh", "rioos.sh"},
	}
	for i, tc := range testCases {
		escapee := EscapeQualifiedNameForDisk(tc.input)
		if escapee != tc.output {
			t.Errorf("case[%d]: expected (%q), got (%q)", i, tc.output, escapee)
		}
		original := UnescapeQualifiedNameForDisk(escapee)
		if original != tc.input {
			t.Errorf("case[%d]: expected (%q), got (%q)", i, tc.input, original)
		}
	}
}

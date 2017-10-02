// Copyright (c) 2017 RioCorp Inc.

package strings

import (
	"testing"
)

func TestSplitQualifiedName(t *testing.T) {
	testCases := []struct {
		input  string
		output []string
	}{
		{"rioos.io/blah", []string{"rioos.io", "blah"}},
		{"blah", []string{"", "blah"}},
		{"rioos.io/blah/blah", []string{"rioos.io", "blah"}},
	}
	for i, tc := range testCases {
		namespace, name := SplitQualifiedName(tc.input)
		if namespace != tc.output[0] || name != tc.output[1] {
			t.Errorf("case[%d]: expected (%q, %q), got (%q, %q)", i, tc.output[0], tc.output[1], namespace, name)
		}
	}
}

func TestJoinQualifiedName(t *testing.T) {
	testCases := []struct {
		input  []string
		output string
	}{
		{[]string{"rioos.io", "blah"}, "rioos.io/blah"},
		{[]string{"blah", ""}, "blah"},
		{[]string{"rioos.io", "blah"}, "rioos.io/blah"},
	}
	for i, tc := range testCases {
		res := JoinQualifiedName(tc.input[0], tc.input[1])
		if res != tc.output {
			t.Errorf("case[%d]: expected %q, got %q", i, tc.output, res)
		}
	}
}

func TestShortenString(t *testing.T) {
	testCases := []struct {
		input   string
		out_len int
		output  string
	}{
		{"rioos.io", 5, "rioos"},
		{"blah", 34, "blah"},
		{"rioos.io", 13, "rioos.io"},
	}
	for i, tc := range testCases {
		res := ShortenString(tc.input, tc.out_len)
		if res != tc.output {
			t.Errorf("case[%d]: expected %q, got %q", i, tc.output, res)
		}
	}
}

func TestIsVowel(t *testing.T) {
	tests := []struct {
		name string
		arg  rune
		want bool
	}{
		{
			name: "yes",
			arg:  'E',
			want: true,
		},
		{
			name: "no",
			arg:  'n',
			want: false,
		},
	}
	for _, tt := range tests {
		if got := isVowel(tt.arg); got != tt.want {
			t.Errorf("%q. IsVowel() = %v, want %v", tt.name, got, tt.want)
		}
	}
}

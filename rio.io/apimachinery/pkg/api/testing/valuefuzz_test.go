// Copyright (c) 2018 Rio Advancement Inc.

package testing

import "testing"

func TestValueFuzz(t *testing.T) {
	type (
		Y struct {
			I int
			B bool
			F float32
			U uint
		}
		X struct {
			Ptr   *X
			Y     Y
			Map   map[string]int
			Slice []int
		}
	)

	x := X{
		Ptr:   &X{},
		Map:   map[string]int{"foo": 42},
		Slice: []int{1, 2, 3},
	}

	p := x.Ptr
	m := x.Map
	s := x.Slice

	ValueFuzz(x)

	if x.Ptr.Y.I == 0 {
		t.Errorf("x.Ptr.Y.I should have changed")
	}

	if x.Map["foo"] == 42 {
		t.Errorf("x.Map[foo] should have changed")
	}

	if x.Slice[0] == 1 {
		t.Errorf("x.Slice[0] should have changed")
	}

	if x.Ptr != p {
		t.Errorf("x.Ptr changed")
	}

	m["foo"] = 7
	if x.Map["foo"] != m["foo"] {
		t.Errorf("x.Map changed")
	}
	s[0] = 7
	if x.Slice[0] != s[0] {
		t.Errorf("x.Slice changed")
	}
}

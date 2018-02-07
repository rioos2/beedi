// Copyright (c) 2018 Rio Advancement Inc.

// Package types just provides input types to the set generator. It also
// contains a "go generate" block.
// (You must first `go install gitlab.com/rioos/beedi/cmd/libs/go2idl/set-gen`)
package types

//go:generate set-gen -i gitlab.com/rioos/beedi/pkg/util/sets/types

type ReferenceSetTypes struct {
	// These types all cause files to be generated.
	// These types should be reflected in the ouput of
	// the "//pkg/util/sets:set-gen" genrule.
	a int64
	b int
	c byte
	d string
}

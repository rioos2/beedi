// Copyright (c) 2018 Rio Advancement Inc.

package fields

import "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/selection"

// Requirements is AND of all requirements.
type Requirements []Requirement

// Requirement contains a field, a value, and an operator that relates the field and value.
// This is currently for reading internal selection information of field selector.
type Requirement struct {
	Operator selection.Operator
	Field    string
	Value    string
}

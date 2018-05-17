/* Copyright (c) 2018 Rio Advancement Inc. */

package generic

import (
	"gitlab.com/rioos/beedi/pkg/quota"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
)

// Ensure it implements the required interface
var _ quota.Registry = &GenericRegistry{}

// GenericRegistry implements Registry
type GenericRegistry struct {
	// internal evaluators by group kind
	InternalEvaluators map[schema.GroupKind]quota.Evaluator
}

// Evaluators returns the map of evaluators by groupKind
func (r *GenericRegistry) Evaluators() map[schema.GroupKind]quota.Evaluator {
	return r.InternalEvaluators
}

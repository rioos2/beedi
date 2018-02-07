// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// AssemblyConditionPredicate is a function that indicates whether the given assembly's conditions meet
// some set of criteria defined by the function.
type AssemblyConditionPredicate func(assembly *v1.Assembly) bool

// AssemblyListerExpansion allows custom methods to be added to
// AssemblyLister.
type AssemblyListerExpansion interface {
	ListWithPredicate(predicate AssemblyConditionPredicate) ([]*v1.Assembly, error)
}

func (l *assemblyLister) ListWithPredicate(predicate AssemblyConditionPredicate) ([]*v1.Assembly, error) {
	assemblys, err := l.List(labels.Everything())
	if err != nil {
		return nil, err
	}

	var filtered []*v1.Assembly
	for i := range assemblys {
		if predicate(assemblys[i]) {
			filtered = append(filtered, assemblys[i])
		}
	}

	return filtered, nil
}

// AssemblyNamespaceListerExpansion allows custom methods to be added to
// AssemblyNamespaceLister.
type AssemblyNamespaceListerExpansion interface{}

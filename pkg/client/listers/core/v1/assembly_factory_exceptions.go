// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// AssemblyFactoryConditionPredicate is a function that indicates whether the given assemblyfactory's conditions meet
// some set of criteria defined by the function.
type AssemblyFactoryConditionPredicate func(assemblyfactory *v1.AssemblyFactory) bool

// AssemblyFactoryListerExpansion allows custom methods to be added to
// AssemblyFactoryLister.
type AssemblyFactoryListerExpansion interface {
	ListWithPredicate(predicate AssemblyFactoryConditionPredicate) ([]*v1.AssemblyFactory, error)
}

func (l *assemblyfactoryLister) ListWithPredicate(predicate AssemblyFactoryConditionPredicate) ([]*v1.AssemblyFactory, error) {
	assemblyfactorys, err := l.List(labels.Everything())
	if err != nil {
		return nil, err
	}

	var filtered []*v1.AssemblyFactory
	for i := range assemblyfactorys {
		if predicate(assemblyfactorys[i]) {
			filtered = append(filtered, assemblyfactorys[i])
		}
	}

	return filtered, nil
}

// AssemblyFactoryNamespaceListerExpansion allows custom methods to be added to
// AssemblyFactoryNamespaceLister.
type AssemblyFactoryNamespaceListerExpansion interface{}

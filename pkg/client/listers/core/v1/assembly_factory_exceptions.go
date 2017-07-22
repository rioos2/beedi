/*
Copyright 2017 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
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

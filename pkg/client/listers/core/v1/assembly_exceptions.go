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

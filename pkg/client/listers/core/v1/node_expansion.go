// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
)

// NodeConditionPredicate is a function that indicates whether the given node's conditions meet
// some set of criteria defined by the function.
type NodeConditionPredicate func(node *v1.Node) bool

// NodeListerExpansion allows custom methods to be added to
// NodeLister.
type NodeListerExpansion interface {
	ListWithPredicate(predicate NodeConditionPredicate) ([]*v1.Node, error)
}

func (l *nodeLister) ListWithPredicate(predicate NodeConditionPredicate) ([]*v1.Node, error) {

	nodes, err := l.List(labels.Everything())
	if err != nil {
		return nil, err
	}
	glog.V(4).Infof("***************nodeLister*******ListWithPredicate***********************%#v", nodes)
	var filtered []*v1.Node
	for i := range nodes {
		if predicate(nodes[i]) {
			filtered = append(filtered, nodes[i])
		}
	}
	glog.V(4).Infof("***************nodeLister*******filtered***********************%#v", filtered)
	return filtered, nil
}

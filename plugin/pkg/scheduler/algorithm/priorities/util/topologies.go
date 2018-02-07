// Copyright (c) 2018 Rio Advancement Inc.

package util

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
)

// GetNamespacesFromAssemblyAffinityTerm returns a set of names
// according to the namespaces indicated in assemblyAffinityTerm.
// If namespaces is empty it considers the given assembly's namespace.
func GetNamespacesFromAssemblyAffinityTerm(assembly *v1.Assembly, assemblyAffinityTerm *v1.AssemblyAffinityTerm) sets.String {
	names := sets.String{}
	if len(assemblyAffinityTerm.Namespaces) == 0 {
		names.Insert(assembly.Namespace)
	} else {
		names.Insert(assemblyAffinityTerm.Namespaces...)
	}
	return names
}

// GetNamespacesFromAssemblyAffinityTerm returns a set of names
// according to the namespaces indicated in assemblyAffinityTerm.
// If namespaces is empty it considers the given assembly's namespace.
func GetNamespacesFromAssemblyFactoryAffinityTerm(assemblyfactory *v1.AssemblyFactory, assemblyAffinityTerm *v1.AssemblyAffinityTerm) sets.String {
	names := sets.String{}
	if len(assemblyAffinityTerm.Namespaces) == 0 {
		names.Insert(assemblyfactory.Namespace)
	} else {
		names.Insert(assemblyAffinityTerm.Namespaces...)
	}
	return names
}

// AssemblyMatchesTermsNamespaceAndSelector returns true if the given <assembly>
// matches the namespace and selector defined by <affinityAssembly>`s <term>.
func AssemblyMatchesTermsNamespaceAndSelector(assembly *v1.Assembly, namespaces sets.String, selector labels.Selector) bool {
	if !namespaces.Has(assembly.Namespace) {
		return false
	}

	if !selector.Matches(labels.Set(assembly.Labels)) {
		return false
	}
	return true
}

// FactoryMatchesTermsNamespaceAndSelector returns true if the given <assembly>
// matches the namespace and selector defined by <affinityAssembly>`s <term>.
func FactoryMatchesTermsNamespaceAndSelector(assemblyfactory *v1.AssemblyFactory, namespaces sets.String, selector labels.Selector) bool {
	if !namespaces.Has(assemblyfactory.Namespace) {
		return false
	}

	if !selector.Matches(labels.Set(assemblyfactory.Labels)) {
		return false
	}
	return true
}

// NodesHaveSameTopologyKey checks if nodeA and nodeB have same label value with given topologyKey as label key.
// Returns false if topologyKey is empty.
func NodesHaveSameTopologyKey(nodeA, nodeB *v1.Node, topologyKey string) bool {
	if len(topologyKey) == 0 {
		return false
	}

	if nodeA.Labels == nil || nodeB.Labels == nil {
		return false
	}

	nodeALabel, okA := nodeA.Labels[topologyKey]
	nodeBLabel, okB := nodeB.Labels[topologyKey]

	// If found label in both nodes, check the label
	if okB && okA {
		return nodeALabel == nodeBLabel
	}

	return false
}

type Topologies struct {
	DefaultKeys []string
}

// NodesHaveSameTopologyKey checks if nodeA and nodeB have same label value with given topologyKey as label key.
// If the topologyKey is empty, check if the two nodes have any of the default topologyKeys, and have same corresponding label value.
func (tps *Topologies) NodesHaveSameTopologyKey(nodeA, nodeB *v1.Node, topologyKey string) bool {
	return NodesHaveSameTopologyKey(nodeA, nodeB, topologyKey)
}

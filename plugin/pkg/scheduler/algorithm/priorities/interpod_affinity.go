// Copyright (c) 2018 Rio Advancement Inc.

package priorities

import (
	"strings"
	"sync"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nodeletapis "gitlab.com/rioos/beedi/pkg/nodelet/apis"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/predicates"
	priorityutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/priorities/util"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"
)

type InterAssemblyAffinity struct {
	info                       predicates.NodeInfo
	nodeLister                 algorithm.NodeLister
	assemblyLister             algorithm.AssemblyLister
	hardAssemblyAffinityWeight int
}

func NewInterAssemblyAffinityPriority(
	info predicates.NodeInfo,
	nodeLister algorithm.NodeLister,
	assemblyLister algorithm.AssemblyLister,
	hardAssemblyAffinityWeight int) algorithm.PriorityFunction {
	interAssemblyAffinity := &InterAssemblyAffinity{
		info:                       info,
		nodeLister:                 nodeLister,
		assemblyLister:             assemblyLister,
		hardAssemblyAffinityWeight: hardAssemblyAffinityWeight,
	}
	return interAssemblyAffinity.CalculateInterAssemblyAffinityPriority
}

type assemblyAffinityPriorityMap struct {
	sync.Mutex

	// nodes contain all nodes that should be considered
	nodes []*v1.Node
	// counts store the mapping from node name to so-far computed score of
	// the node.
	counts map[string]float64
	// failureDomains contain default failure domains keys
	failureDomains priorityutil.Topologies
	// The first error that we faced.
	firstError error
}

func newAssemblyAffinityPriorityMap(nodes []*v1.Node) *assemblyAffinityPriorityMap {
	return &assemblyAffinityPriorityMap{
		nodes:          nodes,
		counts:         make(map[string]float64, len(nodes)),
		failureDomains: priorityutil.Topologies{DefaultKeys: strings.Split(nodeletapis.DefaultFailureDomains, ",")},
	}
}

func (p *assemblyAffinityPriorityMap) setError(err error) {
	p.Lock()
	defer p.Unlock()
	if p.firstError == nil {
		p.firstError = err
	}
}

func (p *assemblyAffinityPriorityMap) processTerm(term *v1.AssemblyAffinityTerm, assemblyDefiningAffinityTerm, assemblyToCheck *v1.AssemblyFactory, fixedNode *v1.Node, weight float64) {
	namespaces := priorityutil.GetNamespacesFromAssemblyFactoryAffinityTerm(assemblyDefiningAffinityTerm, term)
	selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
	if err != nil {
		p.setError(err)
		return
	}
	match := priorityutil.FactoryMatchesTermsNamespaceAndSelector(assemblyToCheck, namespaces, selector)
	if match {
		func() {
			p.Lock()
			defer p.Unlock()
			for _, node := range p.nodes {
				if p.failureDomains.NodesHaveSameTopologyKey(node, fixedNode, term.TopologyKey) {
					p.counts[node.Name] += weight
				}
			}
		}()
	}
}

func (p *assemblyAffinityPriorityMap) processTerms(terms []v1.WeightedAssemblyAffinityTerm, assemblyDefiningAffinityTerm, assemblyToCheck *v1.AssemblyFactory, fixedNode *v1.Node, multiplier int) {
	for i := range terms {
		term := &terms[i]
		p.processTerm(&term.AssemblyAffinityTerm, assemblyDefiningAffinityTerm, assemblyToCheck, fixedNode, float64(term.Weight*int32(multiplier)))
	}
}

// compute a sum by iterating through the elements of weightedAssemblyAffinityTerm and adding
// "weight" to the sum if the corresponding AssemblyAffinityTerm is satisfied for
// that node; the node(s) with the highest sum are the most preferred.
// Symmetry need to be considered for preferredDuringSchedulingIgnoredDuringExecution from assemblyAffinity & assemblyAntiAffinity,
// symmetry need to be considered for hard requirements from assemblyAffinity
func (ipa *InterAssemblyAffinity) CalculateInterAssemblyAffinityPriority(assemblyfactory *v1.AssemblyFactory, nodeNameToInfo map[string]*schedulercache.NodeInfo, nodes []*v1.Node) (schedulerapi.HostPriorityList, error) {
	affinity := assemblyfactory.Spec.Affinity
	hasAffinityConstraints := affinity != nil && affinity.AssemblyAffinity != nil
	hasAntiAffinityConstraints := affinity != nil && affinity.AssemblyAntiAffinity != nil

	allNodeNames := make([]string, 0, len(nodeNameToInfo))
	for name := range nodeNameToInfo {
		allNodeNames = append(allNodeNames, name)
	}

	// convert the topology key based weights to the node name based weights
	var maxCount float64
	var minCount float64
	// priorityMap stores the mapping from node name to so-far computed score of
	// the node.
	pm := newAssemblyAffinityPriorityMap(nodes)

	processAssembly := func(existingAssemblyfactory *v1.AssemblyFactory) error {
		existingAssemblyNode, err := ipa.info.GetNodeInfo("") // existingAssemblyfactory.NodeName
		if err != nil {
			return err
		}
		existingAssemblyAffinity := existingAssemblyfactory.Spec.Affinity
		existingHasAffinityConstraints := existingAssemblyAffinity != nil && existingAssemblyAffinity.AssemblyAffinity != nil
		existingHasAntiAffinityConstraints := existingAssemblyAffinity != nil && existingAssemblyAffinity.AssemblyAntiAffinity != nil

		if hasAffinityConstraints {
			// For every soft assemblyfactory affinity term of <assemblyfactory>, if <existingAssemblyfactory> matches the term,
			// increment <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssemblys>`s node by the term`s weight.
			terms := affinity.AssemblyAffinity.PreferredDuringSchedulingIgnoredDuringExecution
			pm.processTerms(terms, assemblyfactory, existingAssemblyfactory, existingAssemblyNode, 1)
		}
		if hasAntiAffinityConstraints {
			// For every soft assemblyfactory anti-affinity term of <assemblyfactory>, if <existingAssemblyfactory> matches the term,
			// decrement <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssemblyfactory>`s node by the term`s weight.
			terms := affinity.AssemblyAntiAffinity.PreferredDuringSchedulingIgnoredDuringExecution
			pm.processTerms(terms, assemblyfactory, existingAssemblyfactory, existingAssemblyNode, -1)
		}

		if existingHasAffinityConstraints {
			// For every hard assemblyfactory affinity term of <existingAssemblyfactory>, if <assemblyfactory> matches the term,
			// increment <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssemblyfactory>'s node by the constant <ipa.hardAssemblyAffinityWeight>
			if ipa.hardAssemblyAffinityWeight > 0 {
				terms := existingAssemblyAffinity.AssemblyAffinity.RequiredDuringSchedulingIgnoredDuringExecution
				// TODO: Uncomment this block when implement RequiredDuringSchedulingRequiredDuringExecution.
				//if len(existingAssemblyAffinity.AssemblyAffinity.RequiredDuringSchedulingRequiredDuringExecution) != 0 {
				//	terms = append(terms, existingAssemblyAffinity.AssemblyAffinity.RequiredDuringSchedulingRequiredDuringExecution...)
				//}
				for _, term := range terms {
					pm.processTerm(&term, existingAssemblyfactory, assemblyfactory, existingAssemblyNode, float64(ipa.hardAssemblyAffinityWeight))
				}
			}
			// For every soft assemblyfactory affinity term of <existingAssemblyfactory>, if <assemblyfactory> matches the term,
			// increment <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssemblyfactory>'s node by the term's weight.
			terms := existingAssemblyAffinity.AssemblyAffinity.PreferredDuringSchedulingIgnoredDuringExecution
			pm.processTerms(terms, existingAssemblyfactory, assemblyfactory, existingAssemblyNode, 1)
		}
		if existingHasAntiAffinityConstraints {
			// For every soft assemblyfactory anti-affinity term of <existingAssemblyfactory>, if <assemblyfactory> matches the term,
			// decrement <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssemblyfactory>'s node by the term's weight.
			terms := existingAssemblyAffinity.AssemblyAntiAffinity.PreferredDuringSchedulingIgnoredDuringExecution
			pm.processTerms(terms, existingAssemblyfactory, assemblyfactory, existingAssemblyNode, -1)
		}
		return nil
	}
	processNode := func(i int) {
		nodeInfo := nodeNameToInfo[allNodeNames[i]]
		if hasAffinityConstraints || hasAntiAffinityConstraints {
			// We need to process all the nodes.
			for _, existingAssemblyfactory := range nodeInfo.AssemblyFactorys() {
				if err := processAssembly(existingAssemblyfactory); err != nil {
					pm.setError(err)
				}
			}
		} else {
			// The assemblyfactory doesn't have any constraints - we need to check only existing
			// ones that have some.
			for _, existingAssemblyfactory := range nodeInfo.AssemblyFactorysWithAffinity() {
				if err := processAssembly(existingAssemblyfactory); err != nil {
					pm.setError(err)
				}
			}
		}
	}
	workqueue.Parallelize(16, len(allNodeNames), processNode)
	if pm.firstError != nil {
		return nil, pm.firstError
	}

	for _, node := range nodes {
		if pm.counts[node.Name] > maxCount {
			maxCount = pm.counts[node.Name]
		}
		if pm.counts[node.Name] < minCount {
			minCount = pm.counts[node.Name]
		}
	}

	// calculate final priority score for each node
	result := make(schedulerapi.HostPriorityList, 0, len(nodes))
	for _, node := range nodes {
		fScore := float64(0)
		if (maxCount - minCount) > 0 {
			fScore = 10 * ((pm.counts[node.Name] - minCount) / (maxCount - minCount))
		}
		result = append(result, schedulerapi.HostPriority{Host: node.Name, Score: int(fScore)})
		if glog.V(10) {
			// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
			// not logged. There is visible performance gain from it.
			glog.V(10).Infof("%v -> %v: InterAssemblyAffinityPriority, Score: (%d)", assemblyfactory.Name, node.Name, int(fScore))
		}
	}
	return result, nil
}

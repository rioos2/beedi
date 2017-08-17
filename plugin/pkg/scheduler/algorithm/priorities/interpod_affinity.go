/*
Copyright 2016 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package priorities

import (
	"strings"
	"sync"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/client-go/util/workqueue"
	kubeletapis "gitlab.com/rioos/beedi/pkg/kubelet/apis"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/predicates"
	priorityutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/priorities/util"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
)

type InterAssemblyAffinity struct {
	info                  predicates.NodeInfo
	nodeLister            algorithm.NodeLister
	assemblyLister             algorithm.AssemblyLister
	hardAssemblyAffinityWeight int
}

func NewInterAssemblyAffinityPriority(
	info predicates.NodeInfo,
	nodeLister algorithm.NodeLister,
	assemblyLister algorithm.AssemblyLister,
	hardAssemblyAffinityWeight int) algorithm.PriorityFunction {
	interAssemblyAffinity := &InterAssemblyAffinity{
		info:                  info,
		nodeLister:            nodeLister,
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
		failureDomains: priorityutil.Topologies{DefaultKeys: strings.Split(kubeletapis.DefaultFailureDomains, ",")},
	}
}

func (p *assemblyAffinityPriorityMap) setError(err error) {
	p.Lock()
	defer p.Unlock()
	if p.firstError == nil {
		p.firstError = err
	}
}

func (p *assemblyAffinityPriorityMap) processTerm(term *v1.AssemblyAffinityTerm, assemblyDefiningAffinityTerm, assemblyToCheck *v1.Assembly, fixedNode *v1.Node, weight float64) {
	namespaces := priorityutil.GetNamespacesFromAssemblyAffinityTerm(assemblyDefiningAffinityTerm, term)
	selector, err := metav1.LabelSelectorAsSelector(term.LabelSelector)
	if err != nil {
		p.setError(err)
		return
	}
	match := priorityutil.AssemblyMatchesTermsNamespaceAndSelector(assemblyToCheck, namespaces, selector)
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

func (p *assemblyAffinityPriorityMap) processTerms(terms []v1.WeightedAssemblyAffinityTerm, assemblyDefiningAffinityTerm, assemblyToCheck *v1.Assembly, fixedNode *v1.Node, multiplier int) {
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
func (ipa *InterAssemblyAffinity) CalculateInterAssemblyAffinityPriority(assembly *v1.Assembly, nodeNameToInfo map[string]*schedulercache.NodeInfo, nodes []*v1.Node) (schedulerapi.HostPriorityList, error) {
	affinity := assembly.Spec.Affinity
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

	processAssembly := func(existingAssembly *v1.Assembly) error {
		existingAssemblyNode, err := ipa.info.GetNodeInfo(existingAssembly.NodeName)
		if err != nil {
			return err
		}
		existingAssemblyAffinity := existingAssembly.Spec.Affinity
		existingHasAffinityConstraints := existingAssemblyAffinity != nil && existingAssemblyAffinity.AssemblyAffinity != nil
		existingHasAntiAffinityConstraints := existingAssemblyAffinity != nil && existingAssemblyAffinity.AssemblyAntiAffinity != nil

		if hasAffinityConstraints {
			// For every soft assembly affinity term of <assembly>, if <existingAssembly> matches the term,
			// increment <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssemblys>`s node by the term`s weight.
			terms := affinity.AssemblyAffinity.PreferredDuringSchedulingIgnoredDuringExecution
			pm.processTerms(terms, assembly, existingAssembly, existingAssemblyNode, 1)
		}
		if hasAntiAffinityConstraints {
			// For every soft assembly anti-affinity term of <assembly>, if <existingAssembly> matches the term,
			// decrement <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssembly>`s node by the term`s weight.
			terms := affinity.AssemblyAntiAffinity.PreferredDuringSchedulingIgnoredDuringExecution
			pm.processTerms(terms, assembly, existingAssembly, existingAssemblyNode, -1)
		}

		if existingHasAffinityConstraints {
			// For every hard assembly affinity term of <existingAssembly>, if <assembly> matches the term,
			// increment <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssembly>'s node by the constant <ipa.hardAssemblyAffinityWeight>
			if ipa.hardAssemblyAffinityWeight > 0 {
				terms := existingAssemblyAffinity.AssemblyAffinity.RequiredDuringSchedulingIgnoredDuringExecution
				// TODO: Uncomment this block when implement RequiredDuringSchedulingRequiredDuringExecution.
				//if len(existingAssemblyAffinity.AssemblyAffinity.RequiredDuringSchedulingRequiredDuringExecution) != 0 {
				//	terms = append(terms, existingAssemblyAffinity.AssemblyAffinity.RequiredDuringSchedulingRequiredDuringExecution...)
				//}
				for _, term := range terms {
					pm.processTerm(&term, existingAssembly, assembly, existingAssemblyNode, float64(ipa.hardAssemblyAffinityWeight))
				}
			}
			// For every soft assembly affinity term of <existingAssembly>, if <assembly> matches the term,
			// increment <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssembly>'s node by the term's weight.
			terms := existingAssemblyAffinity.AssemblyAffinity.PreferredDuringSchedulingIgnoredDuringExecution
			pm.processTerms(terms, existingAssembly, assembly, existingAssemblyNode, 1)
		}
		if existingHasAntiAffinityConstraints {
			// For every soft assembly anti-affinity term of <existingAssembly>, if <assembly> matches the term,
			// decrement <pm.counts> for every node in the cluster with the same <term.TopologyKey>
			// value as that of <existingAssembly>'s node by the term's weight.
			terms := existingAssemblyAffinity.AssemblyAntiAffinity.PreferredDuringSchedulingIgnoredDuringExecution
			pm.processTerms(terms, existingAssembly, assembly, existingAssemblyNode, -1)
		}
		return nil
	}
	processNode := func(i int) {
		nodeInfo := nodeNameToInfo[allNodeNames[i]]
		if hasAffinityConstraints || hasAntiAffinityConstraints {
			// We need to process all the nodes.
			for _, existingAssembly := range nodeInfo.Assemblys() {
				if err := processAssembly(existingAssembly); err != nil {
					pm.setError(err)
				}
			}
		} else {
			// The assembly doesn't have any constraints - we need to check only existing
			// ones that have some.
			for _, existingAssembly := range nodeInfo.AssemblysWithAffinity() {
				if err := processAssembly(existingAssembly); err != nil {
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
			glog.V(10).Infof("%v -> %v: InterAssemblyAffinityPriority, Score: (%d)", assembly.Name, node.Name, int(fScore))
		}
	}
	return result, nil
}

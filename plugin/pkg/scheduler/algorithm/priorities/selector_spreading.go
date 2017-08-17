/*
Copyright 2014 The Kubernetes Authors.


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
	"sync"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	"k8s.io/client-go/util/workqueue"
	utilnode "gitlab.com/rioos/beedi/pkg/util/node"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
)

// The maximum priority value to give to a node
// Priority values range from 0-maxPriority
const maxPriority float32 = 10

// When zone information is present, give 2/3 of the weighting to zone spreading, 1/3 to node spreading
// TODO: Any way to justify this weighting?
const zoneWeighting = 2.0 / 3.0

type SelectorSpread struct {
	serviceLister     algorithm.ServiceLister
	controllerLister  algorithm.ControllerLister
	replicaSetLister  algorithm.ReplicaSetLister
	statefulSetLister algorithm.StatefulSetLister
}

func NewSelectorSpreadPriority(
	serviceLister algorithm.ServiceLister,
	controllerLister algorithm.ControllerLister,
	replicaSetLister algorithm.ReplicaSetLister,
	statefulSetLister algorithm.StatefulSetLister) algorithm.PriorityFunction {
	selectorSpread := &SelectorSpread{
		serviceLister:     serviceLister,
		controllerLister:  controllerLister,
		replicaSetLister:  replicaSetLister,
		statefulSetLister: statefulSetLister,
	}
	return selectorSpread.CalculateSpreadPriority
}

// Returns selectors of services, RCs and RSs matching the given assembly.
func getSelectors(assembly *v1.Assembly, sl algorithm.ServiceLister, cl algorithm.ControllerLister, rsl algorithm.ReplicaSetLister, ssl algorithm.StatefulSetLister) []labels.Selector {
	var selectors []labels.Selector
	// if services, err := sl.GetAssemblyServices(assembly); err == nil {
	// 	for _, service := range services {
	// 		selectors = append(selectors, labels.SelectorFromSet(service.Spec.Selector))
	// 	}
	// }
	// if rcs, err := cl.GetAssemblyControllers(assembly); err == nil {
	// 	for _, rc := range rcs {
	// 		selectors = append(selectors, labels.SelectorFromSet(rc.Spec.Selector))
	// 	}
	// }
	// if rss, err := rsl.GetAssemblyReplicaSets(assembly); err == nil {
	// 	for _, rs := range rss {
	// 		if selector, err := metav1.LabelSelectorAsSelector(rs.Spec.Selector); err == nil {
	// 			selectors = append(selectors, selector)
	// 		}
	// 	}
	// }
	// if sss, err := ssl.GetAssemblyStatefulSets(assembly); err == nil {
	// 	for _, ss := range sss {
	// 		if selector, err := metav1.LabelSelectorAsSelector(ss.Spec.Selector); err == nil {
	// 			selectors = append(selectors, selector)
	// 		}
	// 	}
	// }
	return selectors
}

func (s *SelectorSpread) getSelectors(assembly *v1.Assembly) []labels.Selector {
	return getSelectors(assembly, s.serviceLister, s.controllerLister, s.replicaSetLister, s.statefulSetLister)
}

// CalculateSpreadPriority spreads assemblys across hosts and zones, considering assemblys belonging to the same service or replication controller.
// When a assembly is scheduled, it looks for services, RCs or RSs that match the assembly, then finds existing assemblys that match those selectors.
// It favors nodes that have fewer existing matching assemblys.
// i.e. it pushes the scheduler towards a node where there's the smallest number of
// assemblys which match the same service, RC or RS selectors as the assembly being scheduled.
// Where zone information is included on the nodes, it favors nodes in zones with fewer existing matching assemblys.
func (s *SelectorSpread) CalculateSpreadPriority(assembly *v1.Assembly, nodeNameToInfo map[string]*schedulercache.NodeInfo, nodes []*v1.Node) (schedulerapi.HostPriorityList, error) {
	selectors := s.getSelectors(assembly)

	// Count similar assemblys by node
	countsByNodeName := make(map[string]float32, len(nodes))
	countsByZone := make(map[string]float32, 10)
	maxCountByNodeName := float32(0)
	countsByNodeNameLock := sync.Mutex{}

	if len(selectors) > 0 {
		processNodeFunc := func(i int) {
			nodeName := nodes[i].Name
			count := float32(0)
			for _, nodeAssembly := range nodeNameToInfo[nodeName].Assemblys() {
				if assembly.Namespace != nodeAssembly.Namespace {
					continue
				}
				// When we are replacing a failed assembly, we often see the previous
				// deleted version while scheduling the replacement.
				// Ignore the previous deleted version for spreading purposes
				// (it can still be considered for resource restrictions etc.)
				if nodeAssembly.DeletionTimestamp != nil {
					glog.V(4).Infof("skipping pending-deleted assembly: %s/%s", nodeAssembly.Namespace, nodeAssembly.Name)
					continue
				}
				matches := false
				for _, selector := range selectors {
					if selector.Matches(labels.Set(nodeAssembly.ObjectMeta.Labels)) {
						matches = true
						break
					}
				}
				if matches {
					count++
				}
			}
			zoneId := utilnode.GetZoneKey(nodes[i])

			countsByNodeNameLock.Lock()
			defer countsByNodeNameLock.Unlock()
			countsByNodeName[nodeName] = count
			if count > maxCountByNodeName {
				maxCountByNodeName = count
			}
			if zoneId != "" {
				countsByZone[zoneId] += count
			}
		}
		workqueue.Parallelize(16, len(nodes), processNodeFunc)
	}

	// Aggregate by-zone information
	// Compute the maximum number of assemblys hosted in any zone
	haveZones := len(countsByZone) != 0
	maxCountByZone := float32(0)
	for _, count := range countsByZone {
		if count > maxCountByZone {
			maxCountByZone = count
		}
	}

	result := make(schedulerapi.HostPriorityList, 0, len(nodes))
	//score int - scale of 0-maxPriority
	// 0 being the lowest priority and maxPriority being the highest
	for _, node := range nodes {
		// initializing to the default/max node score of maxPriority
		fScore := maxPriority
		if maxCountByNodeName > 0 {
			fScore = maxPriority * ((maxCountByNodeName - countsByNodeName[node.Name]) / maxCountByNodeName)
		}

		// If there is zone information present, incorporate it
		if haveZones {
			zoneId := utilnode.GetZoneKey(node)
			if zoneId != "" {
				zoneScore := maxPriority * ((maxCountByZone - countsByZone[zoneId]) / maxCountByZone)
				fScore = (fScore * (1.0 - zoneWeighting)) + (zoneWeighting * zoneScore)
			}
		}

		result = append(result, schedulerapi.HostPriority{Host: node.Name, Score: int(fScore)})
		if glog.V(10) {
			// We explicitly don't do glog.V(10).Infof() to avoid computing all the parameters if this is
			// not logged. There is visible performance gain from it.
			glog.V(10).Infof(
				"%v -> %v: SelectorSpreadPriority, Score: (%d)", assembly.Name, node.Name, int(fScore),
			)
		}
	}
	return result, nil
}

type ServiceAntiAffinity struct {
	assemblyLister     algorithm.AssemblyLister
	serviceLister algorithm.ServiceLister
	label         string
}

func NewServiceAntiAffinityPriority(assemblyLister algorithm.AssemblyLister, serviceLister algorithm.ServiceLister, label string) algorithm.PriorityFunction {
	antiAffinity := &ServiceAntiAffinity{
		assemblyLister:     assemblyLister,
		serviceLister: serviceLister,
		label:         label,
	}
	return antiAffinity.CalculateAntiAffinityPriority
}

// Classifies nodes into ones with labels and without labels.
func (s *ServiceAntiAffinity) getNodeClassificationByLabels(nodes []*v1.Node) (map[string]string, []string) {
	labeledNodes := map[string]string{}
	nonLabeledNodes := []string{}
	for _, node := range nodes {
		if labels.Set(node.Labels).Has(s.label) {
			label := labels.Set(node.Labels).Get(s.label)
			labeledNodes[node.Name] = label
		} else {
			nonLabeledNodes = append(nonLabeledNodes, node.Name)
		}
	}
	return labeledNodes, nonLabeledNodes
}

// CalculateAntiAffinityPriority spreads assemblys by minimizing the number of assemblys belonging to the same service
// on machines with the same value for a particular label.
// The label to be considered is provided to the struct (ServiceAntiAffinity).
func (s *ServiceAntiAffinity) CalculateAntiAffinityPriority(assembly *v1.Assembly, nodeNameToInfo map[string]*schedulercache.NodeInfo, nodes []*v1.Node) (schedulerapi.HostPriorityList, error) {
	var nsServiceAssemblys []*v1.Assembly
	// if services, err := s.serviceLister.GetAssemblyServices(assembly); err == nil && len(services) > 0 {
	// 	// just use the first service and get the other assemblys within the service
	// 	// TODO: a separate predicate can be created that tries to handle all services for the assembly
	// 	selector := labels.SelectorFromSet(services[0].Spec.Selector)
	// 	assemblys, err := s.assemblyLister.List(selector)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// 	// consider only the assemblys that belong to the same namespace
	// 	for _, nsAssembly := range assemblys {
	// 		if nsAssembly.Namespace == assembly.Namespace {
	// 			nsServiceAssemblys = append(nsServiceAssemblys, nsAssembly)
	// 		}
	// 	}
	// }

	// separate out the nodes that have the label from the ones that don't
	labeledNodes, nonLabeledNodes := s.getNodeClassificationByLabels(nodes)
	assemblyCounts := map[string]int{}
	for _, assembly := range nsServiceAssemblys {
		label, exists := labeledNodes[assembly.NodeName]
		if !exists {
			continue
		}
		assemblyCounts[label]++
	}
	numServiceAssemblys := len(nsServiceAssemblys)
	result := []schedulerapi.HostPriority{}
	//score int - scale of 0-maxPriority
	// 0 being the lowest priority and maxPriority being the highest
	for node := range labeledNodes {
		// initializing to the default/max node score of maxPriority
		fScore := float32(maxPriority)
		if numServiceAssemblys > 0 {
			fScore = maxPriority * (float32(numServiceAssemblys-assemblyCounts[labeledNodes[node]]) / float32(numServiceAssemblys))
		}
		result = append(result, schedulerapi.HostPriority{Host: node, Score: int(fScore)})
	}
	// add the open nodes with a score of 0
	for _, node := range nonLabeledNodes {
		result = append(result, schedulerapi.HostPriority{Host: node, Score: 0})
	}
	return result, nil
}

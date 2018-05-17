/* Copyright (c) 2018 Rio Advancement Inc. */

package core

import (
	"fmt"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	networkv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm/predicates"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	utiltrace "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/trace"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/workqueue"

	pp "gitlab.com/rioos/beedi/pkg/beautify"
)

type FailedPredicateMap map[string][]algorithm.PredicateFailureReason

type FitError struct {
	AssemblyFactory  *v1.AssemblyFactory
	FailedPredicates FailedPredicateMap
}

var ErrNoNodesAvailable = fmt.Errorf("no nodes available to schedule assemblys")

const NoNodeAvailableMsg = "No nodes are available that match all of the following predicates"

// Error returns detailed information of why the assembly failed to fit on each node
func (f *FitError) Error() string {
	reasons := make(map[string]int)
	for _, predicates := range f.FailedPredicates {
		for _, pred := range predicates {
			reasons[pred.GetReason()] += 1
		}
	}

	sortReasonsHistogram := func() []string {
		reasonStrings := []string{}
		for k, v := range reasons {
			reasonStrings = append(reasonStrings, fmt.Sprintf("%v (%v)", k, v))
		}
		sort.Strings(reasonStrings)
		return reasonStrings
	}
	reasonMsg := fmt.Sprintf(NoNodeAvailableMsg+": %v.", strings.Join(sortReasonsHistogram(), ", "))
	return reasonMsg
}

type genericScheduler struct {
	cache                 schedulercache.Cache
	equivalenceCache      *EquivalenceCache
	predicates            map[string]algorithm.FitPredicate
	priorityMetaProducer  algorithm.MetadataProducer
	predicateMetaProducer algorithm.MetadataProducer
	prioritizers          []algorithm.PriorityConfig
	extenders             []algorithm.SchedulerExtender
	services              algorithm.ServiceLister
	assemblys             algorithm.AssemblyLister
	assemblyFactorys      algorithm.AssemblyFactoryLister
	lastNodeIndexLock     sync.Mutex
	lastNodeIndex         uint64
	recorder              record.EventRecorder
	apiclient             clientset.Interface
	cachedNodeInfoMap     map[string]*schedulercache.NodeInfo
}

// Schedule tries to schedule the given assembly to one of node in the node list.
// If it succeeds, it will return the name of the node.
// If it fails, it will return a Fiterror error with reasons.
func (g *genericScheduler) Schedule(assemblyfactory *v1.AssemblyFactory, nodeLister algorithm.NodeLister) (string, error) {
	trace := utiltrace.New(fmt.Sprintf("Scheduling %s/%s", assemblyfactory.Namespace, assemblyfactory.Name))
	defer trace.LogIfLong(100 * time.Millisecond)

	nodes, err := nodeLister.List()
	if err != nil {
		return "", err
	}

	glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("Nodes %v", nodes), "green", "", "bold"))

	if len(nodes) == 0 {
		return "", ErrNoNodesAvailable
	}

	// Used for all fit and priority funcs.
	err = g.cache.UpdateNodeIdToInfoMap(g.cachedNodeInfoMap)
	if err != nil {
		return "", err
	}

	trace.Step("Computing predicates")
	dcList, err := g.getDatacenters()
	if err != nil {
		return "", err
	}

	dcNodes, err := findNodesThatFitWithDatacenter(assemblyfactory, dcList.Items, nodes)
	if err != nil {
		return "", err
	}

	if len(dcNodes) <= 0 {
		msg := fmt.Sprintf("Couldn't find a datacenter (%s) with nodes for assembly (%s).", assemblyfactory.Region(), assemblyfactory.Name)
		g.recorder.Eventf(assemblyfactory, nil, v1.EventTypeWarning, "CouldNotFindNode", msg)
		return "", fmt.Errorf(msg)
	}

	filteredNodes, failedPredicateMap, err := findNodesThatFit(assemblyfactory, g.cachedNodeInfoMap, dcNodes, g.predicates, g.extenders, g.predicateMetaProducer, g.equivalenceCache)
	if err != nil {
		return "", err
	}
	glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("filteredNodes %v", filteredNodes), "green", "", "bold"))
	if len(filteredNodes) == 0 {
		return "", &FitError{
			AssemblyFactory:  assemblyfactory,
			FailedPredicates: failedPredicateMap,
		}
	}

	networks, err := g.getNetworks()
	if err != nil {
		return "", err
	}

	filteredNetworks, err := findNetworkThatFitWithDcNodes(assemblyfactory, dcList.Items, networks.Items, filteredNodes)
	if err != nil {
		return "", err
	}

	if len(filteredNetworks) == 0 {
		return "", &FitError{
			AssemblyFactory:  assemblyfactory,
			FailedPredicates: failedPredicateMap,
		}
	}

	trace.Step("Prioritizing")
	metaPrioritiesInterface := g.priorityMetaProducer(assemblyfactory, g.cachedNodeInfoMap)
	priorityList, err := PrioritizeNodes(assemblyfactory, g.cachedNodeInfoMap, metaPrioritiesInterface, g.prioritizers, filteredNodes, g.extenders)
	if err != nil {
		return "", err
	}
	glog.V(4).Infof(pp.Colorfy(fmt.Sprintf(" step Selecting host  priorityList %#v ", priorityList), "green", "", "bold"))
	trace.Step("Selecting host")
	return g.selectHost(priorityList)
}

// Prioritizers returns a slice containing all the scheduler's priority
// functions and their config. It is exposed for testing only.
func (g *genericScheduler) Prioritizers() []algorithm.PriorityConfig {
	return g.prioritizers
}

// Predicates returns a map containing all the scheduler's predicate
// functions. It is exposed for testing only.
func (g *genericScheduler) Predicates() map[string]algorithm.FitPredicate {
	return g.predicates
}

// selectHost takes a prioritized list of nodes and then picks one
// in a round-robin manner from the nodes that had the highest score.
func (g *genericScheduler) selectHost(priorityList schedulerapi.HostPriorityList) (string, error) {
	if len(priorityList) == 0 {
		return "", fmt.Errorf("empty priorityList")
	}

	sort.Sort(sort.Reverse(priorityList))
	maxScore := priorityList[0].Score
	firstAfterMaxScore := sort.Search(len(priorityList), func(i int) bool { return priorityList[i].Score < maxScore })

	g.lastNodeIndexLock.Lock()
	ix := int(g.lastNodeIndex % uint64(firstAfterMaxScore))
	g.lastNodeIndex++
	g.lastNodeIndexLock.Unlock()

	return priorityList[ix].Host, nil
}

func (g *genericScheduler) getDatacenters() (*dcv1.DatacenterList, error) {
	dcList, err := g.apiclient.DatacenterV1().Datacenters().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	return dcList, err
}

func (g *genericScheduler) getNetworks() (*networkv1.NetworkList, error) {
	nwList, err := g.apiclient.NetworkingV1().Network().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	return nwList, err
}

// Filters the nodes to find the ones that fit based on the given datacenter
func findNetworkThatFitWithDcNodes(
	assemblyfactory *v1.AssemblyFactory,
	datacenters []dcv1.Datacenter,
	networks []networkv1.Network,
	nodes []*v1.Node) ([]networkv1.Network, error) {
	filterd := make([]networkv1.Network, 0)
	filterdNet := make([]networkv1.Network, 0)
	dc := &dcv1.Datacenter{}
	var requestNet, availNet []string
	region := assemblyfactory.Region()
	for _, item := range datacenters {
		if item.Name == region || item.Id == region {
			dc = &item
			break
		}
	}

	for _, net := range networks {
		if slice.HasElem(dc.Networks, net.Id) && !net.IsConditionTrue(networkv1.NetworkIPsFull) {
			availNet = append(availNet, net.NetworkType)
			filterdNet = append(filterdNet, net)
		}
	}

	glog.V(4).Infof("Filtered network types %v for datacenter (%s)", availNet, dc.Name)

	if len(filterdNet) <= 0 {
		return nil, fmt.Errorf("All network IPs filled in the region (%s)", dc.Name)
	}

	for _, net := range filterdNet {
		if strings.EqualFold(assemblyfactory.Resources[net.NetworkType], "true") {
			requestNet = append(requestNet, net.NetworkType)
			filterd = append(filterd, net)
		}
	}

	if len(filterd) <= 0 {
		return nil, fmt.Errorf("Requested [%v] network(s) not available in the region (%s), available networks are [%v]", requestNet, dc.Name, availNet)
	}

	return filterd, nil

}

// Filters the nodes to find the ones that fit based on the given datacenter
func findNodesThatFitWithDatacenter(
	assemblyfactory *v1.AssemblyFactory,
	datacenters []dcv1.Datacenter,
	nodes []*v1.Node) ([]*v1.Node, error) {
	filterd := make([]*v1.Node, 0)
	filledNodes := []string{}
	dc := &dcv1.Datacenter{}
	region := assemblyfactory.Region()
	glog.V(4).Infof("Filtering datacenter (%s) for the assembly (%s)", region, assemblyfactory.Name)
	for _, item := range datacenters {
		if item.Name == region || item.Id == region {
			dc = &item
			break
		}
	}

	glog.V(4).Infof("Filtering nodes for the datacenter (%s) for assembly (%s)", region, assemblyfactory.Name)
	for _, node := range nodes {
		if slice.HasElem(dc.Nodes, node.Id) {
			filterd = append(filterd, node)
			filledNodes = append(filledNodes, node.Name)
		}
	}

	glog.V(4).Infof("Filtered nodes (%v) for assembly(%s) for datacenter (%s)", filledNodes, assemblyfactory.Name, dc.Name)
	return filterd, nil

}

// Filters the nodes to find the ones that fit based on the given predicate functions
// Each node is passed through the predicate functions to determine if it is a fit
func findNodesThatFit(
	assemblyfactory *v1.AssemblyFactory,
	nodeNameToInfo map[string]*schedulercache.NodeInfo,
	nodes []*v1.Node,
	predicateFuncs map[string]algorithm.FitPredicate,
	extenders []algorithm.SchedulerExtender,
	metadataProducer algorithm.MetadataProducer,
	ecache *EquivalenceCache,
) ([]*v1.Node, FailedPredicateMap, error) {
	var filtered []*v1.Node
	failedPredicateMap := FailedPredicateMap{}

	if len(predicateFuncs) == 0 {
		filtered = nodes
	} else {
		// Create filtered list with enough space to avoid growing it
		// and allow assigning.
		filtered = make([]*v1.Node, len(nodes))
		errs := errors.MessageCountMap{}
		var predicateResultLock sync.Mutex
		var filteredLen int32

		// We can use the same metadata producer for all nodes.
		meta := metadataProducer(assemblyfactory, nodeNameToInfo)
		checkNode := func(i int) {
			nodeName := nodes[i].Id
			fits, failedPredicates, err := assemblyFitsOnNode(assemblyfactory, meta, nodeNameToInfo[nodeName], predicateFuncs, ecache)
			if err != nil {
				predicateResultLock.Lock()
				errs[err.Error()]++
				predicateResultLock.Unlock()
				return
			}
			if fits {
				filtered[atomic.AddInt32(&filteredLen, 1)-1] = nodes[i]
			} else {
				predicateResultLock.Lock()
				failedPredicateMap[nodeName] = failedPredicates
				predicateResultLock.Unlock()
			}
		}
		workqueue.Parallelize(16, len(nodes), checkNode)
		filtered = filtered[:filteredLen]
		if len(errs) > 0 {
			return []*v1.Node{}, FailedPredicateMap{}, errors.CreateAggregateFromMessageCountMap(errs)
		}
	}

	if len(filtered) > 0 && len(extenders) != 0 {
		for _, extender := range extenders {
			filteredList, failedMap, err := extender.Filter(assemblyfactory, filtered, nodeNameToInfo)
			if err != nil {
				return []*v1.Node{}, FailedPredicateMap{}, err
			}

			for failedNodeName, failedMsg := range failedMap {
				if _, found := failedPredicateMap[failedNodeName]; !found {
					failedPredicateMap[failedNodeName] = []algorithm.PredicateFailureReason{}
				}
				failedPredicateMap[failedNodeName] = append(failedPredicateMap[failedNodeName], predicates.NewFailureReason(failedMsg))
			}
			filtered = filteredList
			if len(filtered) == 0 {
				break
			}
		}
	}
	return filtered, failedPredicateMap, nil
}

func regionFitsOnNode(regions []string, nodes []v1.Node) []v1.Node {
	var filtered []v1.Node
	for _, node := range nodes {
		if slice.ContainsString(regions, node.Id) {
			filtered = append(filtered, node)
		}
	}
	return filtered
}

// Checks whether node with a given name and NodeInfo satisfies all predicateFuncs.
func assemblyFitsOnNode(assemblyfactory *v1.AssemblyFactory, meta interface{}, info *schedulercache.NodeInfo, predicateFuncs map[string]algorithm.FitPredicate,
	ecache *EquivalenceCache) (bool, []algorithm.PredicateFailureReason, error) {
	var (
		equivalenceHash  uint64
		failedPredicates []algorithm.PredicateFailureReason
		eCacheAvailable  bool
		invalid          bool
		fit              bool
		reasons          []algorithm.PredicateFailureReason
		err              error
	)
	if ecache != nil {
		// getHashEquivalenceAssembly will return immediately if no equivalence assembly found
		equivalenceHash = ecache.getHashEquivalenceAssembly(assemblyfactory)
		eCacheAvailable = (equivalenceHash != 0)
	}
	for predicateKey, predicate := range predicateFuncs {
		// If equivalenceCache is available
		if eCacheAvailable {
			// PredicateWithECache will returns it's cached predicate results
			fit, reasons, invalid = ecache.PredicateWithECache(assemblyfactory, info.Node().GetName(), predicateKey, equivalenceHash)
		}

		if !eCacheAvailable || invalid {
			// we need to execute predicate functions since equivalence cache does not work
			fit, reasons, err = predicate(assemblyfactory, meta, info)
			if err != nil {
				return false, []algorithm.PredicateFailureReason{}, err
			}

			if eCacheAvailable {
				// update equivalence cache with newly computed fit & reasons
				// TODO(resouer) should we do this in another thread? any race?
				ecache.UpdateCachedPredicateItem(assemblyfactory, info.Node().GetName(), predicateKey, fit, reasons, equivalenceHash)
			}
		}

		if !fit {
			// eCache is available and valid, and predicates result is unfit, record the fail reasons
			failedPredicates = append(failedPredicates, reasons...)
		}
	}
	return len(failedPredicates) == 0, failedPredicates, nil
}

// Prioritizes the nodes by running the individual priority functions in parallel.
// Each priority function is expected to set a score of 0-10
// 0 is the lowest priority score (least preferred node) and 10 is the highest
// Each priority function can also have its own weight
// The node scores returned by the priority function are multiplied by the weights to get weighted scores
// All scores are finally combined (added) to get the total weighted scores of all nodes
func PrioritizeNodes(
	assemblyfactory *v1.AssemblyFactory,
	nodeNameToInfo map[string]*schedulercache.NodeInfo,
	meta interface{},
	priorityConfigs []algorithm.PriorityConfig,
	nodes []*v1.Node,
	extenders []algorithm.SchedulerExtender,
) (schedulerapi.HostPriorityList, error) {
	// If no priority configs are provided, then the EqualPriority function is applied
	// This is required to generate the priority list in the required format
	if len(priorityConfigs) == 0 && len(extenders) == 0 {
		result := make(schedulerapi.HostPriorityList, 0, len(nodes))
		for i := range nodes {
			hostPriority, err := EqualPriorityMap(assemblyfactory, meta, nodeNameToInfo[nodes[i].Id])
			if err != nil {
				return nil, err
			}
			result = append(result, hostPriority)
		}
		return result, nil
	}

	var (
		mu   = sync.Mutex{}
		wg   = sync.WaitGroup{}
		errs []error
	)
	appendError := func(err error) {
		mu.Lock()
		defer mu.Unlock()
		errs = append(errs, err)
	}

	results := make([]schedulerapi.HostPriorityList, 0, len(priorityConfigs))
	for range priorityConfigs {
		results = append(results, nil)
	}
	for i, priorityConfig := range priorityConfigs {
		if priorityConfig.Function != nil {
			// DEPRECATED
			wg.Add(1)
			go func(index int, config algorithm.PriorityConfig) {
				defer wg.Done()
				var err error
				results[index], err = config.Function(assemblyfactory, nodeNameToInfo, nodes)
				if err != nil {
					appendError(err)
				}
			}(i, priorityConfig)
		} else {
			results[i] = make(schedulerapi.HostPriorityList, len(nodes))
		}
	}
	processNode := func(index int) {
		nodeInfo := nodeNameToInfo[nodes[index].Id]
		var err error
		for i := range priorityConfigs {
			if priorityConfigs[i].Function != nil {
				continue
			}
			results[i][index], err = priorityConfigs[i].Map(assemblyfactory, meta, nodeInfo)
			if err != nil {
				appendError(err)
				return
			}
		}
	}
	workqueue.Parallelize(16, len(nodes), processNode)
	for i, priorityConfig := range priorityConfigs {
		if priorityConfig.Reduce == nil {
			continue
		}
		wg.Add(1)
		go func(index int, config algorithm.PriorityConfig) {
			defer wg.Done()
			if err := config.Reduce(assemblyfactory, meta, nodeNameToInfo, results[index]); err != nil {
				appendError(err)
			}
		}(i, priorityConfig)
	}
	// Wait for all computations to be finished.
	wg.Wait()
	if len(errs) != 0 {
		return schedulerapi.HostPriorityList{}, errors.NewAggregate(errs)
	}

	// Summarize all scores.
	result := make(schedulerapi.HostPriorityList, 0, len(nodes))

	for i := range nodes {
		result = append(result, schedulerapi.HostPriority{Host: nodes[i].Id, Score: 0})
		for j := range priorityConfigs {
			result[i].Score += results[j][i].Score * priorityConfigs[j].Weight
		}
	}

	if len(extenders) != 0 && nodes != nil {
		combinedScores := make(map[string]int, len(nodeNameToInfo))
		for _, extender := range extenders {
			wg.Add(1)
			go func(ext algorithm.SchedulerExtender) {
				defer wg.Done()
				prioritizedList, weight, err := ext.Prioritize(assemblyfactory, nodes)
				if err != nil {
					// Prioritization errors from extender can be ignored, let k8s/other extenders determine the priorities
					return
				}
				mu.Lock()
				for i := range *prioritizedList {
					host, score := (*prioritizedList)[i].Host, (*prioritizedList)[i].Score
					combinedScores[host] += score * weight
				}
				mu.Unlock()
			}(extender)
		}
		// wait for all go routines to finish
		wg.Wait()
		for i := range result {
			result[i].Score += combinedScores[result[i].Host]
		}
	}

	if glog.V(10) {
		for i := range result {
			glog.V(10).Infof("Host %s => Score %d", result[i].Host, result[i].Score)
		}
	}
	return result, nil
}

// EqualPriority is a prioritizer function that gives an equal weight of one to all nodes
func EqualPriorityMap(_ *v1.AssemblyFactory, _ interface{}, nodeInfo *schedulercache.NodeInfo) (schedulerapi.HostPriority, error) {
	node := nodeInfo.Node()
	if node == nil {
		return schedulerapi.HostPriority{}, fmt.Errorf("node not found")
	}
	return schedulerapi.HostPriority{
		Host:  node.Id,
		Score: 1,
	}, nil
}

func NewGenericScheduler(
	cache schedulercache.Cache,
	eCache *EquivalenceCache,
	predicates map[string]algorithm.FitPredicate,
	predicateMetaProducer algorithm.MetadataProducer,
	prioritizers []algorithm.PriorityConfig,
	priorityMetaProducer algorithm.MetadataProducer,
	apiclient clientset.Interface,
	extenders []algorithm.SchedulerExtender,
	recorder record.EventRecorder) algorithm.ScheduleAlgorithm {
	return &genericScheduler{
		cache:                 cache,
		equivalenceCache:      eCache,
		predicates:            predicates,
		predicateMetaProducer: predicateMetaProducer,
		prioritizers:          prioritizers,
		priorityMetaProducer:  priorityMetaProducer,
		extenders:             extenders,
		apiclient:             apiclient,
		cachedNodeInfoMap:     make(map[string]*schedulercache.NodeInfo),
		recorder:              recorder,
	}
}

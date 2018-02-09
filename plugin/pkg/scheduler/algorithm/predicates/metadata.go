// Copyright (c) 2018 Rio Advancement Inc.

package predicates

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	schedutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
)

type PredicateMetadataFactory struct {
	assemblyFactoryLister algorithm.AssemblyFactoryLister
	assemblyLister        algorithm.AssemblyLister
}

func NewPredicateMetadataFactory(assemblyLister algorithm.AssemblyLister, assemblyFactoryLister algorithm.AssemblyFactoryLister) algorithm.MetadataProducer {
	factory := &PredicateMetadataFactory{
		assemblyFactoryLister,
		assemblyLister,
	}
	return factory.GetMetadata
}

// GetMetadata returns the predicateMetadata used which will be used by various predicates.
func (pfactory *PredicateMetadataFactory) GetMetadata(assemblyfactory *v1.AssemblyFactory, nodeNameToInfoMap map[string]*schedulercache.NodeInfo) interface{} {
	// If we cannot compute metadata, just return nil
	if assemblyfactory == nil {
		return nil
	}
	matchingTerms, err := getMatchingAntiAffinityTerms(assemblyfactory, nodeNameToInfoMap)
	if err != nil {
		return nil
	}
	predicateMetadata := &predicateMetadata{
		assemblyFactory:           assemblyfactory,
		assemblyBestEffort:        isAssemblyBestEffort(assemblyfactory),
		assemblyRequest:           GetResourceRequest(assemblyfactory),
		assemblyPorts:             schedutil.GetUsedPorts(assemblyfactory),
		matchingAntiAffinityTerms: matchingTerms,
	}
	for predicateName, precomputeFunc := range predicatePrecomputations {
		glog.V(10).Info("Precompute: %v", predicateName)
		precomputeFunc(predicateMetadata)
	}
	return predicateMetadata
}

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
	assemblyFactoryLister   algorithm.AssemblyFactoryLister
	blockchainFactoryLister algorithm.BlockChainFactoryLister
	assemblyLister          algorithm.AssemblyLister
}

func NewPredicateMetadataFactory(
	assemblyLister algorithm.AssemblyLister,
	assemblyFactoryLister algorithm.AssemblyFactoryLister,
	blockchainLister algorithm.BlockChainFactoryLister) algorithm.MetadataProducer {
	factory := &PredicateMetadataFactory{
		assemblyFactoryLister,
		blockchainLister,
		assemblyLister,
	}
	return factory.GetMetadata
}

// GetMetadata returns the predicateMetadata used which will be used by various predicates.
func (pfactory *PredicateMetadataFactory) GetMetadata(factory *v1.CommonFactory, nodeNameToInfoMap map[string]*schedulercache.NodeInfo) interface{} {
	// If we cannot compute metadata, just return nil
	if factory == nil {
		return nil
	}
	matchingTerms, err := getMatchingAntiAffinityTerms(factory, nodeNameToInfoMap)
	if err != nil {
		return nil
	}
	predicateMetadata := &predicateMetadata{
		assemblyFactory:           factory,
		assemblyBestEffort:        isAssemblyBestEffort(factory),
		assemblyRequest:           GetResourceRequest(factory),
		assemblyPorts:             schedutil.GetUsedPorts(factory),
		matchingAntiAffinityTerms: matchingTerms,
	}
	for predicateName, precomputeFunc := range predicatePrecomputations {
		glog.V(10).Info("Precompute: %v", predicateName)
		precomputeFunc(predicateMetadata)
	}
	return predicateMetadata
}

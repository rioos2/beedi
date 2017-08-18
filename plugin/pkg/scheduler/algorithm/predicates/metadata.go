
// Copyright (c) 2017 RioCorp Inc.

package predicates

import (
	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	schedutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
)

type PredicateMetadataFactory struct {
	assemblyLister algorithm.AssemblyLister
}

func NewPredicateMetadataFactory(assemblyLister algorithm.AssemblyLister) algorithm.MetadataProducer {
	factory := &PredicateMetadataFactory{
		assemblyLister,
	}
	return factory.GetMetadata
}

// GetMetadata returns the predicateMetadata used which will be used by various predicates.
func (pfactory *PredicateMetadataFactory) GetMetadata(assembly *v1.Assembly, nodeNameToInfoMap map[string]*schedulercache.NodeInfo) interface{} {
	// If we cannot compute metadata, just return nil
	if assembly == nil {
		return nil
	}
	matchingTerms, err := getMatchingAntiAffinityTerms(assembly, nodeNameToInfoMap)
	if err != nil {
		return nil
	}
	predicateMetadata := &predicateMetadata{
		assembly:                       assembly,
		assemblyBestEffort:             isAssemblyBestEffort(assembly),
		assemblyRequest:                GetResourceRequest(assembly),
		assemblyPorts:                  schedutil.GetUsedPorts(assembly),
		matchingAntiAffinityTerms: matchingTerms,
	}
	for predicateName, precomputeFunc := range predicatePrecomputations {
		glog.V(10).Info("Precompute: %v", predicateName)
		precomputeFunc(predicateMetadata)
	}
	return predicateMetadata
}

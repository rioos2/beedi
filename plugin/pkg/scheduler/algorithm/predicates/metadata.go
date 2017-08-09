/*
Copyright 2016 The Kubernetes Authors.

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

package predicates

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
	schedutil "gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
	"k8s.io/api/core/v1"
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

/* Copyright (c) 2018 Rio Advancement Inc. */

package scheduler

import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
)

// FakeConfigurator is an implementation for test.
type FakeConfigurator struct {
	Config *Config
}

// GetPriorityFunctionConfigs is not implemented yet.
func (fc *FakeConfigurator) GetPriorityFunctionConfigs(priorityKeys sets.String) ([]algorithm.PriorityConfig, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetPriorityMetadataProducer is not implemented yet.
func (fc *FakeConfigurator) GetPriorityMetadataProducer() (algorithm.MetadataProducer, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetPredicateMetadataProducer is not implemented yet.
func (fc *FakeConfigurator) GetPredicateMetadataProducer() (algorithm.MetadataProducer, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetPredicates is not implemented yet.
func (fc *FakeConfigurator) GetPredicates(predicateKeys sets.String) (map[string]algorithm.FitPredicate, error) {
	return nil, fmt.Errorf("not implemented")
}

// GetHardAssemblyAffinitySymmetricWeight is not implemented yet.
func (fc *FakeConfigurator) GetHardAssemblyAffinitySymmetricWeight() int {
	panic("not implemented")
}

// GetSchedulerName is not implemented yet.
func (fc *FakeConfigurator) GetSchedulerName() string {
	panic("not implemented")
}

// MakeDefaultErrorFunc is not implemented yet.
func (fc *FakeConfigurator) MakeDefaultErrorFunc(backoff *util.AssemblyBackoff, assemblyQueue *cache.FIFO) func(assembly *v1.Assembly, err error) {
	return nil
}

// ResponsibleForAssembly is not implemented yet.
func (fc *FakeConfigurator) ResponsibleForAssembly(assembly *v1.Assembly) bool {
	panic("not implemented")
}

// GetNodeLister is not implemented yet.
func (fc *FakeConfigurator) GetNodeLister() corelisters.NodeLister {
	return nil
}

// GetClient is not implemented yet.
func (fc *FakeConfigurator) GetClient() clientset.Interface {
	return fc.Config.ApiClient
}

// GetScheduledAssemblyLister is not implemented yet.
func (fc *FakeConfigurator) GetScheduledAssemblyLister() corelisters.AssemblyLister {
	return nil
}

// Run is not implemented yet.
func (fc *FakeConfigurator) Run() {
	panic("not implemented")
}

// Create returns FakeConfigurator.Config
func (fc *FakeConfigurator) Create() (*Config, error) {
	return fc.Config, nil
}

// CreateFromProvider returns FakeConfigurator.Config
func (fc *FakeConfigurator) CreateFromProvider(providerName string) (*Config, error) {
	return fc.Config, nil
}

// CreateFromConfig returns FakeConfigurator.Config
func (fc *FakeConfigurator) CreateFromConfig(policy schedulerapi.Policy) (*Config, error) {
	return fc.Config, nil
}

// CreateFromKeys returns FakeConfigurator.Config
func (fc *FakeConfigurator) CreateFromKeys(predicateKeys, priorityKeys sets.String, extenders []algorithm.SchedulerExtender) (*Config, error) {
	return fc.Config, nil
}

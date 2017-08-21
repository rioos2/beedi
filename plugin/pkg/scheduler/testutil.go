/*
Copyright 2017 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package scheduler

import (
	"fmt"

	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/util/sets"
	"k8s.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
	schedulerapi "gitlab.com/rioos/beedi/plugin/pkg/scheduler/api"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/util"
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
	return nil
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

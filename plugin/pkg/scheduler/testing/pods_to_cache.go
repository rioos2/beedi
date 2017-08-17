/*
Copyright 2015 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package testing

import (
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
)

// AssemblysToCache is used for testing
type AssemblysToCache []*v1.Assembly

func (p AssemblysToCache) AssumeAssembly(assembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) ForgetAssembly(assembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) AddAssembly(assembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) UpdateAssembly(oldAssembly, newAssembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) RemoveAssembly(assembly *v1.Assembly) error { return nil }

func (p AssemblysToCache) AddNode(node *v1.Node) error { return nil }

func (p AssemblysToCache) UpdateNode(oldNode, newNode *v1.Node) error { return nil }

func (p AssemblysToCache) RemoveNode(node *v1.Node) error { return nil }

func (p AssemblysToCache) UpdateNodeNameToInfoMap(infoMap map[string]*schedulercache.NodeInfo) error {
	return nil
}

func (p AssemblysToCache) List(s labels.Selector) (selected []*v1.Assembly, err error) {
	for _, assembly := range p {
		if s.Matches(labels.Set(assembly.Labels)) {
			selected = append(selected, assembly)
		}
	}
	return selected, nil
}

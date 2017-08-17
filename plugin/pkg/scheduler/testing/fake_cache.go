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

// FakeCache is used for testing
type FakeCache struct {
	AssumeFunc func(*v1.Assembly)
}

func (f *FakeCache) AssumeAssembly(assembly *v1.Assembly) error {
	f.AssumeFunc(assembly)
	return nil
}

func (f *FakeCache) FinishBinding(assembly *v1.Assembly) error { return nil }

func (f *FakeCache) ForgetAssembly(assembly *v1.Assembly) error { return nil }

func (f *FakeCache) AddAssembly(assembly *v1.Assembly) error { return nil }

func (f *FakeCache) UpdateAssembly(oldAssembly, newAssembly *v1.Assembly) error { return nil }

func (f *FakeCache) RemoveAssembly(assembly *v1.Assembly) error { return nil }

func (f *FakeCache) AddNode(node *v1.Node) error { return nil }

func (f *FakeCache) UpdateNode(oldNode, newNode *v1.Node) error { return nil }

func (f *FakeCache) RemoveNode(node *v1.Node) error { return nil }

func (f *FakeCache) UpdateNodeNameToInfoMap(infoMap map[string]*schedulercache.NodeInfo) error {
	return nil
}

func (f *FakeCache) List(s labels.Selector) ([]*v1.Assembly, error) { return nil, nil }

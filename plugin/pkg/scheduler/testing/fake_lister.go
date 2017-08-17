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

package testing

import (
	"fmt"

	apps "k8s.io/api/apps/v1beta1"
	"k8s.io/api/core/v1"
	extensions "k8s.io/api/extensions/v1beta1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/labels"
	. "gitlab.com/rioos/beedi/plugin/pkg/scheduler/algorithm"
)

var _ NodeLister = &FakeNodeLister{}

// FakeNodeLister implements NodeLister on a []string for test purposes.
type FakeNodeLister []*v1.Node

// List returns nodes as a []string.
func (f FakeNodeLister) List() ([]*v1.Node, error) {
	return f, nil
}

var _ AssemblyLister = &FakeAssemblyLister{}

// FakeAssemblyLister implements AssemblyLister on an []v1.Assemblys for test purposes.
type FakeAssemblyLister []*v1.Assembly

// List returns []*v1.Assembly matching a query.
func (f FakeAssemblyLister) List(s labels.Selector) (selected []*v1.Assembly, err error) {
	for _, assembly := range f {
		if s.Matches(labels.Set(assembly.Labels)) {
			selected = append(selected, assembly)
		}
	}
	return selected, nil
}

var _ ServiceLister = &FakeServiceLister{}

// FakeServiceLister implements ServiceLister on []v1.Service for test purposes.
type FakeServiceLister []*v1.Service

// List returns v1.ServiceList, the list of all services.
func (f FakeServiceLister) List(labels.Selector) ([]*v1.Service, error) {
	return f, nil
}

// // GetAssemblyServices gets the services that have the selector that match the labels on the given assembly.
// func (f FakeServiceLister) GetAssemblyServices(assembly *v1.Assembly) (services []*v1.Service, err error) {
// 	var selector labels.Selector
//
// 	for i := range f {
// 		service := f[i]
// 		// consider only services that are in the same namespace as the assembly
// 		if service.Namespace != assembly.Namespace {
// 			continue
// 		}
// 		selector = labels.Set(service.Spec.Selector).AsSelectorPreValidated()
// 		if selector.Matches(labels.Set(assembly.Labels)) {
// 			services = append(services, service)
// 		}
// 	}
// 	return
// }

var _ ControllerLister = &FakeControllerLister{}

// FakeControllerLister implements ControllerLister on []v1.ReplicationController for test purposes.
type FakeControllerLister []*v1.ReplicationController

// List returns []v1.ReplicationController, the list of all ReplicationControllers.
func (f FakeControllerLister) List(labels.Selector) ([]*v1.ReplicationController, error) {
	return f, nil
}

// // GetAssemblyControllers gets the ReplicationControllers that have the selector that match the labels on the given assembly
// func (f FakeControllerLister) GetAssemblyControllers(assembly *v1.Assembly) (controllers []*v1.ReplicationController, err error) {
// 	var selector labels.Selector
//
// 	for i := range f {
// 		controller := f[i]
// 		if controller.Namespace != assembly.Namespace {
// 			continue
// 		}
// 		selector = labels.Set(controller.Spec.Selector).AsSelectorPreValidated()
// 		if selector.Matches(labels.Set(assembly.Labels)) {
// 			controllers = append(controllers, controller)
// 		}
// 	}
// 	if len(controllers) == 0 {
// 		err = fmt.Errorf("Could not find Replication Controller for assembly %s in namespace %s with labels: %v", assembly.Name, assembly.Namespace, assembly.Labels)
// 	}
//
// 	return
// }

var _ ReplicaSetLister = &FakeReplicaSetLister{}

// FakeReplicaSetLister implements ControllerLister on []extensions.ReplicaSet for test purposes.
type FakeReplicaSetLister []*extensions.ReplicaSet

// GetAssemblyReplicaSets gets the ReplicaSets that have the selector that match the labels on the given assembly
func (f FakeReplicaSetLister) GetAssemblyReplicaSets(assembly *v1.Assembly) (rss []*extensions.ReplicaSet, err error) {
	var selector labels.Selector

	for _, rs := range f {
		if rs.Namespace != assembly.Namespace {
			continue
		}
		selector, err = metav1.LabelSelectorAsSelector(rs.Spec.Selector)
		if err != nil {
			return
		}

		if selector.Matches(labels.Set(assembly.Labels)) {
			rss = append(rss, rs)
		}
	}
	if len(rss) == 0 {
		err = fmt.Errorf("Could not find ReplicaSet for assembly %s in namespace %s with labels: %v", assembly.Name, assembly.Namespace, assembly.Labels)
	}

	return
}

var _ StatefulSetLister = &FakeStatefulSetLister{}

// FakeStatefulSetLister implements ControllerLister on []apps.StatefulSet for testing purposes.
type FakeStatefulSetLister []*apps.StatefulSet

// GetAssemblyStatefulSets gets the StatefulSets that have the selector that match the labels on the given assembly.
func (f FakeStatefulSetLister) GetAssemblyStatefulSets(assembly *v1.Assembly) (sss []*apps.StatefulSet, err error) {
	var selector labels.Selector

	for _, ss := range f {
		if ss.Namespace != assembly.Namespace {
			continue
		}
		selector, err = metav1.LabelSelectorAsSelector(ss.Spec.Selector)
		if err != nil {
			return
		}
		if selector.Matches(labels.Set(assembly.Labels)) {
			sss = append(sss, ss)
		}
	}
	if len(sss) == 0 {
		err = fmt.Errorf("Could not find StatefulSet for assembly %s in namespace %s with labels: %v", assembly.Name, assembly.Namespace, assembly.Labels)
	}
	return
}

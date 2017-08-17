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

package algorithm
//
// import (
// 	"testing"
//
// 	"k8s.io/api/core/v1"
// 	"k8s.io/apimachinery/pkg/labels"
// 	"gitlab.com/rioos/beedi/plugin/pkg/scheduler/schedulercache"
// )
//
// // EmptyMetadataProducer should returns a no-op MetadataProducer type.
// func TestEmptyMetadataProducer(t *testing.T) {
// 	fakeAssembly := new(v1.Assembly)
// 	fakeLabelSelector := labels.SelectorFromSet(labels.Set{"foo": "bar"})
//
// 	nodeNameToInfo := map[string]*schedulercache.NodeInfo{
// 		"2": schedulercache.NewNodeInfo(fakeAssembly),
// 		"1": schedulercache.NewNodeInfo(),
// 	}
// 	// Test EmptyMetadataProducer
// 	metadata := EmptyMetadataProducer(fakeAssembly, nodeNameToInfo)
// 	if metadata != nil {
// 		t.Errorf("failed to produce empty metadata: got %v, expected nil", metadata)
// 	}
// 	// Test EmptyControllerLister should return nill
// 	controllerLister := EmptyControllerLister{}
// 	nilController, nilError := controllerLister.List(fakeLabelSelector)
// 	if nilController != nil || nilError != nil {
// 		t.Errorf("failed to produce empty controller lister: got %v, expected nil", nilController)
// 	}
// 	// Test GetAssemblyControllers on empty controller lister should return nill
// 	nilController, nilError = controllerLister.GetAssemblyControllers(fakeAssembly)
// 	if nilController != nil || nilError != nil {
// 		t.Errorf("failed to produce empty controller lister: got %v, expected nil", nilController)
// 	}
// 	// Test GetAssemblyReplicaSets on empty replica sets should return nill
// 	replicaSetLister := EmptyReplicaSetLister{}
// 	nilRss, nilErrRss := replicaSetLister.GetAssemblyReplicaSets(fakeAssembly)
// 	if nilRss != nil || nilErrRss != nil {
// 		t.Errorf("failed to produce empty replicaSetLister: got %v, expected nil", nilRss)
// 	}
//
// 	// Test GetAssemblyStatefulSets on empty replica sets should return nill
// 	statefulSetLister := EmptyStatefulSetLister{}
// 	nilSSL, nilErrSSL := statefulSetLister.GetAssemblyStatefulSets(fakeAssembly)
// 	if nilSSL != nil || nilErrSSL != nil {
// 		t.Errorf("failed to produce empty statefulSetLister: got %v, expected nil", nilSSL)
// 	}
// }

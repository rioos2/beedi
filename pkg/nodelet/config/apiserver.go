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

// Reads the pod configuration from the Kubernetes apiserver.
package config

import (
	"k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/fields"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"fmt"
)

// NewSourceApiserver creates a config source that watches and pulls from the apiserver.
func NewSourceApiserver(c clientset.Interface, nodeName types.NodeName, updates chan<- interface{}) {
	fmt.Println("***************getPods of this node***************",nodeName)
	lw := cache.NewListWatchFromClient(c.Core().RESTClient(), "assemblys", metav1.NamespaceAll, fields.OneTermEqualSelector(api.PodHostField, string(nodeName)))
	newSourceApiserverFromLW(lw, updates)
}

// newSourceApiserverFromLW holds creates a config source that watches and pulls from the apiserver.
func newSourceApiserverFromLW(lw cache.ListerWatcher, updates chan<- interface{}) {
	send := func(objs []interface{}) {
		fmt.Println("*************send*****New Assembly*********no. of object****",len(objs))
		var assemblys []*v1.Assembly
		for _, o := range objs {
			// fmt.Printf("\n  *************each object***************%#v",o.(*v1.Assembly))
			assemblys = append(assemblys, o.(*v1.Assembly))
		}
		fmt.Printf("\n  *************appended object***************%#v",assemblys)
		updates <- nodetypes.PodUpdate{Assemblys: assemblys, Op: nodetypes.SET, Source: nodetypes.ApiserverSource}
	}
	// send := func(objs []interface{}) {
	// 	var pods []*v1.Pod
	// 	for _, o := range objs {
	// 		pods = append(pods, o.(*v1.Pod))
	// 	}
	// 	updates <- nodetypes.PodUpdate{Pods: pods, Op: nodetypes.SET, Source: nodetypes.ApiserverSource}
	// }

	cache.NewReflector(lw, &v1.Assembly{}, cache.NewUndeltaStore(send, cache.MetaNamespaceKeyFunc), 0).Run()
}

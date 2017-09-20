/*
Copyright 2017 The Kubernetes Authors.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package fake

import (
	v2 "k8s.io/client-go/rioos/typed/autoscaling/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "k8s.io/client-go/testing"
)

type FakeAutoscalingv1 struct {
	*testing.Fake
}

func (c *FakeAutoscalingv1) HorizontalPodAutoscalers(namespace string) v2.HorizontalPodAutoscalerInterface {
	return &FakeHorizontalPodAutoscalers{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeAutoscalingv1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}

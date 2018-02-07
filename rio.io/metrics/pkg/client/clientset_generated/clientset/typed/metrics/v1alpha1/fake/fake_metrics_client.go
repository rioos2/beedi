/*
Copyright (c) 2018 Rio Advancement Inc.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package fake

import (
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	v1alpha1 "gitlab.com/rioos/beedi/rio.io/metrics/pkg/client/clientset_generated/clientset/typed/metrics/v1alpha1"
)

type FakeMetricsV1alpha1 struct {
	*testing.Fake
}

func (c *FakeMetricsV1alpha1) NodeMetricses() v1alpha1.NodeMetricsInterface {
	return &FakeNodeMetricses{c}
}

func (c *FakeMetricsV1alpha1) PodMetricses(namespace string) v1alpha1.PodMetricsInterface {
	return &FakePodMetricses{c, namespace}
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *FakeMetricsV1alpha1) RESTClient() rest.Interface {
	var ret *rest.RESTClient
	return ret
}

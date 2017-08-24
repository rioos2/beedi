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

package nodelet
/*
import (
	"testing"
)

func TestNetworkHostGetsPodNotFound(t *testing.T) {
	testNodelet := newTestNodelet(t, true)
	defer testNodelet.Cleanup()
	nh := networkHost{testNodelet.nodelet}

	actualPod, _ := nh.GetPodByName("", "")
	if actualPod != nil {
		t.Fatalf("Was expected nil, received %v instead", actualPod)
	}
}

func TestNetworkHostGetsKubeClient(t *testing.T) {
	testNodelet := newTestNodelet(t, true)
	defer testNodelet.Cleanup()
	nh := networkHost{testNodelet.nodelet}

	if nh.GetKubeClient() != testNodelet.fakeKubeClient {
		t.Fatalf("NetworkHost client does not match testNodelet's client")
	}
}

func TestNetworkHostGetsRuntime(t *testing.T) {
	testNodelet := newTestNodelet(t, true)
	defer testNodelet.Cleanup()
	nh := networkHost{testNodelet.nodelet}

	if nh.GetRuntime() != testNodelet.fakeRuntime {
		t.Fatalf("NetworkHost runtime does not match testNodelet's runtime")
	}
}

func TestNetworkHostSupportsLegacyFeatures(t *testing.T) {
	testNodelet := newTestNodelet(t, true)
	defer testNodelet.Cleanup()
	nh := networkHost{testNodelet.nodelet}

	if nh.SupportsLegacyFeatures() == false {
		t.Fatalf("SupportsLegacyFeatures should not be false")
	}
}

func TestNoOpHostGetsName(t *testing.T) {
	nh := NoOpLegacyHost{}
	pod, err := nh.GetPodByName("", "")
	if pod != nil && err != true {
		t.Fatalf("noOpLegacyHost getpodbyname expected to be nil and true")
	}
}

func TestNoOpHostGetsKubeClient(t *testing.T) {
	nh := NoOpLegacyHost{}
	if nh.GetKubeClient() != nil {
		t.Fatalf("noOpLegacyHost client expected to be nil")
	}
}

func TestNoOpHostGetsRuntime(t *testing.T) {
	nh := NoOpLegacyHost{}
	if nh.GetRuntime() != nil {
		t.Fatalf("noOpLegacyHost runtime expected to be nil")
	}
}

func TestNoOpHostSupportsLegacyFeatures(t *testing.T) {
	nh := NoOpLegacyHost{}
	if nh.SupportsLegacyFeatures() != false {
		t.Fatalf("noOpLegacyHost legacy features expected to be false")
	}
}
*/

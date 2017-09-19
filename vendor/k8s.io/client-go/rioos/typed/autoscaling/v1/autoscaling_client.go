/*
Copyright 2017 The Kubernetes Authors.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	v2 "k8s.io/api/autoscaling/v1"
	serializer "k8s.io/apimachinery/pkg/runtime/serializer"
	"k8s.io/client-go/rioos/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
)

type Autoscalingv1Interface interface {
	RESTClient() rest.Interface
	HorizontalPodAutoscalersGetter
}

// Autoscalingv2Client is used to interact with features provided by the autoscaling group.
type Autoscalingv1Client struct {
	restClient rest.Interface
}

func (c *Autoscalingv1Client) HorizontalPodAutoscalers(namespace string) HorizontalPodAutoscalerInterface {
	return newHorizontalPodAutoscalers(c, namespace)
}

// NewForConfig creates a new Autoscalingv2Client for the given config.
func NewForConfig(c *rest.Config) (*Autoscalingv1Client, error) {
	config := *c
	if err := setConfigDefaults(&config); err != nil {
		return nil, err
	}
	client, err := rest.RESTClientFor(&config)
	if err != nil {
		return nil, err
	}
	return &Autoscalingv1Client{client}, nil
}

// NewForConfigOrDie creates a new Autoscalingv2Client for the given config and
// panics if there is an error in the config.
func NewForConfigOrDie(c *rest.Config) *Autoscalingv1Client {
	client, err := NewForConfig(c)
	if err != nil {
		panic(err)
	}
	return client
}

// New creates a new Autoscalingv2Client for the given RESTClient.
func New(c rest.Interface) *Autoscalingv1Client {
	return &Autoscalingv1Client{c}
}

func setConfigDefaults(config *rest.Config) error {
	gv := v2.SchemeGroupVersion
	config.GroupVersion = &gv
	config.APIPath = "/apis"
	config.NegotiatedSerializer = serializer.DirectCodecFactory{CodecFactory: scheme.Codecs}

	if config.UserAgent == "" {
		config.UserAgent = rest.DefaultKubernetesUserAgent()
	}

	return nil
}

// RESTClient returns a RESTClient that is used to communicate
// with API server by this client implementation.
func (c *Autoscalingv1Client) RESTClient() rest.Interface {
	if c == nil {
		return nil
	}
	return c.restClient
}

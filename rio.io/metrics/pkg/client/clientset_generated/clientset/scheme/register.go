/*
Copyright (c) 2018 Rio Advancement Inc.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package scheme

import (
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	runtime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	serializer "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/serializer"
	metricsv1alpha1 "gitlab.com/rioos/beedi/rio.io/metrics/pkg/apis/metrics/v1alpha1"
)

var Scheme = runtime.NewScheme()
var Codecs = serializer.NewCodecFactory(Scheme)
var ParameterCodec = runtime.NewParameterCodec(Scheme)

func init() {
	v1.AddToGroupVersion(Scheme, schema.GroupVersion{Version: "v1"})
	AddToScheme(Scheme)
}

// AddToScheme adds all types of this clientset into the given scheme. This allows composition
// of clientsets, like in:
//
//   import (
//     "gitlab.com/rioos/beedi/pkg/client/clientset"
//     clientsetscheme "gitlab.com/rioos/beedi/rio.io/client-go/riorentes/scheme"
//     aggregatorclientsetscheme "gitlab.com/rioos/beedi/rio.io/rio-aggregator/pkg/client/clientset_generated/clientset/scheme"
//   )
//
//   kclientset, _ := rioos.NewForConfig(c)
//   aggregatorclientsetscheme.AddToScheme(clientsetscheme.Scheme)
//
// After this, RawExtensions in Rioos types will serialize rio-aggregator types
// correctly.
func AddToScheme(scheme *runtime.Scheme) {
	metricsv1alpha1.AddToScheme(scheme)

}

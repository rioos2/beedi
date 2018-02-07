/*
Copyright (c) 2018 Rio Advancement Inc.



You may obtain a copy of the License at




distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// TODO: Delete this file if we generate a clientset.
package audit

import (
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/serializer"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/apis/audit/v1alpha1"
)

var Scheme = runtime.NewScheme()
var Codecs = serializer.NewCodecFactory(Scheme)

func init() {
	v1.AddToGroupVersion(Scheme, schema.GroupVersion{Version: "v1"})
	v1alpha1.AddToScheme(Scheme)
}

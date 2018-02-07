/*
Copyright (c) 2018 Rio Advancement Inc.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package initializer

import (
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/admission"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authorization/authorizer"
)

// WantsExternalRioClientSet defines a function which sets external ClientSet for admission plugins that need it
type WantsExternalRioClientSet interface {
	SetExternalRioClientSet(clientset.Interface)
	admission.Validator
}

// WantsExternalRioInformerFactory defines a function which sets InformerFactory for admission plugins that need it
type WantsExternalRioInformerFactory interface {
	SetExternalRioInformerFactory(informers.SharedInformerFactory)
	admission.Validator
}

// WantsAuthorizer defines a function which sets Authorizer for admission plugins that need it.
type WantsAuthorizer interface {
	SetAuthorizer(authorizer.Authorizer)
	admission.Validator
}

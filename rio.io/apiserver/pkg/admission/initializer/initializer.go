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

type pluginInitializer struct {
	externalClient    clientset.Interface
	externalInformers informers.SharedInformerFactory
	authorizer        authorizer.Authorizer
}

// New creates an instance of admission plugins initializer.
func New(extClientset clientset.Interface, extInformers informers.SharedInformerFactory, authz authorizer.Authorizer) (pluginInitializer, error) {
	return pluginInitializer{
		externalClient:    extClientset,
		externalInformers: extInformers,
		authorizer:        authz,
	}, nil
}

// Initialize checks the initialization interfaces implemented by a plugin
// and provide the appropriate initialization data
func (i pluginInitializer) Initialize(plugin admission.Interface) {
	if wants, ok := plugin.(WantsExternalRioClientSet); ok {
		wants.SetExternalRioClientSet(i.externalClient)
	}

	if wants, ok := plugin.(WantsExternalRioInformerFactory); ok {
		wants.SetExternalRioInformerFactory(i.externalInformers)
	}

	if wants, ok := plugin.(WantsAuthorizer); ok {
		wants.SetAuthorizer(i.authorizer)
	}
}

var _ admission.PluginInitializer = pluginInitializer{}

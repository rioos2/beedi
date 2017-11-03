/*
Copyright 2017 The Rioos Authors.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package fischer

import (
	"fmt"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic"
	genericregistry "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic/registry"
	"gitlab.com/rioos/beedi/rio.io/sample-apiserver/pkg/apis/wardle"
	"gitlab.com/rioos/beedi/rio.io/sample-apiserver/pkg/registry"
)

// RESTInPeace returns a RESTStorage object that will work against API services.
func RESTInPeace(scheme *runtime.Scheme, optsGetter generic.RESTOptionsGetter) *registry.REST {
	strategy := NewStrategy(scheme)

	store := &genericregistry.Store{
		Copier:            scheme,
		NewFunc:           func() runtime.Object { return &wardle.Fischer{} },
		NewListFunc:       func() runtime.Object { return &wardle.FischerList{} },
		PredicateFunc:     MatchFischer,
		QualifiedResource: wardle.Resource("fischers"),

		CreateStrategy: strategy,
		UpdateStrategy: strategy,
		DeleteStrategy: strategy,
	}
	options := &generic.StoreOptions{RESTOptions: optsGetter, AttrFunc: GetAttrs}
	if err := store.CompleteWithOptions(options); err != nil {
		err = fmt.Errorf("Unable to create REST storage for fischer resource due to %v. Committing suicide.", err)
		panic(err)
	}
	return &registry.REST{store}
}

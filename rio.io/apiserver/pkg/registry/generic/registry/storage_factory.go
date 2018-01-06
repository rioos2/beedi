/*
Copyright 2015 The Rioos Authors.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package registry

import (
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/storage"
	// etcdstorage "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/storage/etcd"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/storage/storagebackend"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/storage/storagebackend/factory"
)

// Creates a cacher based given storageConfig.
func StorageWithCacher(defaultCapacity int) generic.StorageDecorator {
	return func(
		copier runtime.ObjectCopier,
		storageConfig *storagebackend.Config,
		requestedSize *int,
		objectType runtime.Object,
		resourcePrefix string,
		keyFunc func(obj runtime.Object) (string, error),
		newListFunc func() runtime.Object,
		getAttrsFunc storage.AttrFunc,
		triggerFunc storage.TriggerPublisherFunc) (storage.Interface, factory.DestroyFunc) {

		capacity := defaultCapacity
		if requestedSize != nil && *requestedSize == 0 {
			panic("StorageWithCacher must not be called with zero cache size")
		}
		if requestedSize != nil {
			capacity = *requestedSize
		}

		s, d := generic.NewRawStorage(storageConfig)
		// TODO: we would change this later to make storage always have cacher and hide low level KV layer inside.
		// Currently it has two layers of same storage interface -- cacher and low level kv.
		cacherConfig := storage.CacherConfig{
			CacheCapacity:        capacity,
			Storage:              s,
			// Versioner:            etcdstorage.APIObjectVersioner{},
			Copier:               copier,
			Type:                 objectType,
			ResourcePrefix:       resourcePrefix,
			KeyFunc:              keyFunc,
			NewListFunc:          newListFunc,
			GetAttrsFunc:         getAttrsFunc,
			TriggerPublisherFunc: triggerFunc,
			Codec:                storageConfig.Codec,
		}
		cacher := storage.NewCacherFromConfig(cacherConfig)
		destroyFunc := func() {
			cacher.Stop()
			d()
		}

		return cacher, destroyFunc
	}
}

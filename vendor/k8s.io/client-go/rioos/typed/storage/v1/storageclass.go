/*
Copyright 2017 The Rioos Authors.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package v1

import (
	v1 "k8s.io/api/storage/v1"
	meta_v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	types "k8s.io/apimachinery/pkg/types"
	watch "k8s.io/apimachinery/pkg/watch"
	scheme "k8s.io/client-go/rioos/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
)

// StoragesGetter has a method to return a StorageInterface.
// A group's client should implement this interface.
type StoragesGetter interface {
	Storages() StorageInterface
}

// StorageInterface has methods to work with Storage resources.
type StorageInterface interface {
	Create(*v1.Storage) (*v1.Storage, error)
	Update(*v1.Storage) (*v1.Storage, error)
	Delete(name string, options *meta_v1.DeleteOptions) error
	DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error
	Get(name string, options meta_v1.GetOptions) (*v1.Storage, error)
	List(opts meta_v1.ListOptions) (*v1.StorageList, error)
	Watch(opts meta_v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Storage, err error)
	StorageExpansion
}

// storages implements StorageInterface
type storages struct {
	client rest.Interface
}

// newStorages returns a Storages
func newStorages(c *StorageV1Client) *storages {
	return &storages{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a storage and creates it.  Returns the server's representation of the storage, and an error, if there is any.
func (c *storages) Create(storage *v1.Storage) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Post().
		Resource("storages").
		Body(storage).
		Do().
		Into(result)
	return
}

// Update takes the representation of a storage and updates it. Returns the server's representation of the storage, and an error, if there is any.
func (c *storages) Update(storage *v1.Storage) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Put().
		Resource("storages").
		Name(storage.Name).
		Body(storage).
		Do().
		Into(result)
	return
}

// Delete takes name of the storage and deletes it. Returns an error if one occurs.
func (c *storages) Delete(name string, options *meta_v1.DeleteOptions) error {
	return c.client.Delete().
		Resource("storages").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *storages) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	return c.client.Delete().
		Resource("storages").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the storage, and returns the corresponding storage object, and an error if there is any.
func (c *storages) Get(name string, options meta_v1.GetOptions) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Get().
		Resource("storages").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of Storages that match those selectors.
func (c *storages) List(opts meta_v1.ListOptions) (result *v1.StorageList, err error) {
	result = &v1.StorageList{}
	err = c.client.Get().
		Resource("storages").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

// Watch returns a watch.Interface that watches the requested storages.
func (c *storages) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Get().
		Resource("storages").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched storage.
func (c *storages) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Storage, err error) {
	result = &v1.Storage{}
	err = c.client.Patch(pt).
		Resource("storages").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}

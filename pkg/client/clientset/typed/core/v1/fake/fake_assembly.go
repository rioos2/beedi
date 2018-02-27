// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	nv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	meta_v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	labels "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// FakeAssemblys implements AssemblyInterface
type FakeAssemblys struct {
	Fake *FakeCoreV1
}

var assemblysResource = schema.GroupVersionResource{Group: "", Version: "v1", Resource: "assemblys"}

var assemblysKind = schema.GroupVersionKind{Group: "", Version: "v1", Kind: "Assembly"}

func (c *FakeAssemblys) Create(assembly *v1.Assembly) (result *v1.Assembly, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootCreateAction(assemblysResource, assembly), &v1.Assembly{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Assembly), err
}

func (c *FakeAssemblys) Update(assembly *v1.Assembly) (result *v1.Assembly, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateAction(assemblysResource, assembly), &v1.Assembly{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Assembly), err
}

func (c *FakeAssemblys) UpdateStatus(assembly *v1.Assembly) (*v1.Assembly, error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootUpdateSubresourceAction(assemblysResource, "status", assembly), &v1.Assembly{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Assembly), err
}

func (c *FakeAssemblys) Delete(name string, options *meta_v1.DeleteOptions) error {
	_, err := c.Fake.
		Invokes(testing.NewRootDeleteAction(assemblysResource, name), &v1.Assembly{})
	return err
}

func (c *FakeAssemblys) DeleteCollection(options *meta_v1.DeleteOptions, listOptions meta_v1.ListOptions) error {
	action := testing.NewRootDeleteCollectionAction(assemblysResource, listOptions)

	_, err := c.Fake.Invokes(action, &v1.AssemblyList{})
	return err
}

func (c *FakeAssemblys) Get(name string, options meta_v1.GetOptions) (result *v1.Assembly, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootGetAction(assemblysResource, name), &v1.Assembly{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Assembly), err
}

func (c *FakeAssemblys) List(opts meta_v1.ListOptions) (result *v1.AssemblyList, err error) {
	// obj, err := c.Fake.
	// 	Invokes(testing.NewRootListAction(assemblysResource, assemblysKind, opts), &v1.AssemblyList{})
	// if obj == nil {
	// 	return nil, err
	// }
	//
	// label, _, _ := testing.ExtractFromListOptions(opts)
	// if label == nil {
	// 	label = labels.Everything()
	// }
	// list := &v1.AssemblyList{}
	// for _, item := range obj.(*v1.AssemblyList).Items {
	// 	if label.Matches(labels.Set(item.Labels)) {
	// 		list.Items = append(list.Items, item)
	// 	}
	// }

	list := &v1.AssemblyList{
		Items: []v1.Assembly{
			{
				ObjectMeta: meta_v1.ObjectMeta{
					OwnerReferences: []meta_v1.OwnerReference{
						{
							Kind: "AssemblyFactory",
							UID:  "12345",
						},
					},
				},
				Id: "assembly001",
				Status: &v1.AssemblyStatus{
					Phase: v1.AssemblyRunning,
				},
				Spec: &v1.AssemblySpec{},
			},
			{
				ObjectMeta: meta_v1.ObjectMeta{
					OwnerReferences: []meta_v1.OwnerReference{
						{
							Kind: "AssemblyFactory",
							UID:  "12345",
						},
					},
				},
				Id: "assembly002",
				Status: &v1.AssemblyStatus{
					Phase: v1.AssemblyRunning,
				},
				Spec: &v1.AssemblySpec{},
			},
			{
				ObjectMeta: meta_v1.ObjectMeta{
					OwnerReferences: []meta_v1.OwnerReference{
						{
							Kind: "AssemblyFactory",
							UID:  "12345",
						},
					},
				},
				Id: "assembly003",
				Status: &v1.AssemblyStatus{
					Phase: v1.AssemblyRunning,
				},
				Spec: &v1.AssemblySpec{},
			},
		},
	}
	return list, nil
}

// Watch returns a watch.Interface that watches the requested assemblys.
func (c *FakeAssemblys) Watch(opts meta_v1.ListOptions) (watch.Interface, error) {
	return c.Fake.
		InvokesWatch(testing.NewRootWatchAction(assemblysResource, opts))
}

// Patch applies the patch and returns the patched assembly.
func (c *FakeAssemblys) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v1.Assembly, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewRootPatchSubresourceAction(assemblysResource, name, data, subresources...), &v1.Assembly{})
	if obj == nil {
		return nil, err
	}
	return obj.(*v1.Assembly), err
}

func (c *FakeAssemblys) ListMetrics(hpaid string) (result *v1.AssemblyList, err error) {
	opts := meta_v1.ListOptions{}
	obj, err := c.Fake.
		Invokes(testing.NewRootListAction(assemblysResource, assemblysKind, opts), &v1.AssemblyList{})
	if obj == nil {
		return nil, err
	}
	label, _, _ := testing.ExtractFromListOptions(opts)
	if label == nil {
		label = labels.Everything()
	}
	list := &v1.AssemblyList{}
	for _, item := range obj.(*v1.AssemblyList).Items {
		if label.Matches(labels.Set(item.Labels)) {
			list.Items = append(list.Items, item)
		}
	}
	return list, err
}

func (c *FakeAssemblys) GetServices(serviceid string) (result *v1.AssemblyList, err error) {
	asmList := &v1.AssemblyList{
		Items: []v1.Assembly{
			{
				Id: "A001",
				Spec: &v1.AssemblySpec{
					Endpoints: v1.Endpoints{
						Subsets: v1.EndpointSubset{
							Addresses:     []v1.EndpointAddress{{Name: nv1.NetworkPrivateIPv4, IP: "1.1.1.1", ProtocolVersion: "v4", MacAddress: "00:0a:95:9d:68:14"}},
							EndpointPorts: []v1.EndpointPort{{Port: "8888", Protocol: "http"}},
						},
					},
				},
			},
			{
				Id: "A002",
				Spec: &v1.AssemblySpec{
					Endpoints: v1.Endpoints{
						Subsets: v1.EndpointSubset{
							Addresses:     []v1.EndpointAddress{{Name: nv1.NetworkPrivateIPv6, IP: "beef::1:2:3:4", ProtocolVersion: "v6", MacAddress: "00:0a:95:9d:68:14"}},
							EndpointPorts: []v1.EndpointPort{{Port: "1111", Protocol: "http"}},
						},
					},
				},
			},
		},
	}
	return asmList, nil
}

// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	// "fmt"
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// VerticalScalersGetter has a method to return a VerticalScalerInterface.
// A group's client should implement this interface.
type VerticalScalersGetter interface {
	VerticalScalers() VerticalScalerInterface
}

// VerticalScalerInterface has methods to work with VerticalScaler resources.
type VerticalScalerInterface interface {
	Create(*v2.VerticalScaler) (*v2.VerticalScaler, error)
	Update(*v2.VerticalScaler) (*v2.VerticalScaler, error)
	UpdateStatus(*v2.VerticalScaler) (*v2.VerticalScaler, error)
	Delete(name string, options *v1.DeleteOptions) error
	DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error
	Get(name string, options v1.GetOptions) (*v2.VerticalScaler, error)
	ScaleGet(name string) (*corev1.AssemblyFactory, error)
	List(opts v1.ListOptions) (*v2.VerticalScalerList, error)
	Watch(opts v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.VerticalScaler, err error)
	VerticalScalerExpansion
}

// verticalScalers implements VerticalScalerInterface
type verticalScalers struct {
	client rest.Interface
	ns     string
}

// newVerticalScalers returns a VerticalScalers
func newVerticalScalers(c *Autoscalingv1Client) *verticalScalers {
	return &verticalScalers{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a verticalScaler and creates it.  Returns the server's representation of the verticalScaler, and an error, if there is any.
func (c *verticalScalers) Create(verticalScaler *v2.VerticalScaler) (result *v2.VerticalScaler, err error) {
	result = &v2.VerticalScaler{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("verticalscaling").
		Body(verticalScaler).
		Do().
		Into(result)
	return
}

// Update takes the representation of a verticalScaler and updates it. Returns the server's representation of the verticalScaler, and an error, if there is any.
func (c *verticalScalers) Update(verticalScaler *v2.VerticalScaler) (result *v2.VerticalScaler, err error) {
	result = &v2.VerticalScaler{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("verticalscaling").
		Name(verticalScaler.Id).
		Body(verticalScaler).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *verticalScalers) UpdateStatus(verticalScaler *v2.VerticalScaler) (result *v2.VerticalScaler, err error) {
	result = &v2.VerticalScaler{}
	err = c.client.Put().
		Resource("verticalscaling").
		Name(verticalScaler.Id).
		SubResource("status").
		Body(verticalScaler).
		Do().
		Into(result)
	return
}

// Delete takes name of the verticalScaler and deletes it. Returns an error if one occurs.
func (c *verticalScalers) Delete(name string, options *v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("verticalscaling").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *verticalScalers) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("verticalscaling").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the verticalScaler, and returns the corresponding verticalScaler object, and an error if there is any.
func (c *verticalScalers) Get(name string, options v1.GetOptions) (result *v2.VerticalScaler, err error) {
	result = &v2.VerticalScaler{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("verticalscaling").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)

	return
}

/*
func (c *verticalScalers) Get(name string, options v1.GetOptions) (*v2.VerticalScaler, error) {
	return fakeResult(), nil
}

func fakeResult() *v2.VerticalScaler {
	minReplicas := int32(1)
	return &v2.VerticalScaler{
		TypeMeta: metav1.TypeMeta{
			Kind:       "VerticalScaler",
			APIVersion: "v1",
		},
		Id:                 "HSA001",
		Name:               "example1",
		Description:        "Vertical auto scale",
		ScaleType:          "AUTOHS",
		RepresentationSkew: "ACTIVE",
		State:              "",
		Spec: v2.VerticalScalerSpec{
			// ScaleTargetRef: "ASM001",
			ScaleTargetRef: v2.CrossVersionObjectReference{
				Kind:       "ReplicationController",
				Name:       "myapp",
				// APIVersion: tc.resource.api_version,
			},
			MinReplicas:    &minReplicas,
			MaxReplicas:    5,
			Metrics: []v2.MetricSpec{
				{
					Type:   "Resource",
					Object: &v2.ObjectMetricSource{},
					Resource: &v2.ResourceMetricSource{
						Name:           "CPU",
						MinTargetValue: "40",
						MaxTargetValue: "80",
						MetricTimeSpec: v2.MetricTimeSpec{
							ScaleUpBy:         "5m",
							ScaleUpWaitTime:   "5m",
							ScaleDownBy:       "5m",
							ScaleDownWaitTime: "5m",
						},
					},
				},
				{
					Type:   "Resource",
					Object: &v2.ObjectMetricSource{},
					Resource: &v2.ResourceMetricSource{
						Name:           "memory",
						MinTargetValue: "2",
						MaxTargetValue: "4",
						MetricTimeSpec: v2.MetricTimeSpec{},
					},
				},
				{
					Type: "Object",
					Object: &v2.ObjectMetricSource{
						Target:         "hits-per-second",
						TargetValue:    "1000",
						MetricTimeSpec: v2.MetricTimeSpec{},
					},
					Resource: &v2.ResourceMetricSource{},
				},
			},
		},
		Status: v2.VerticalScalerStatus{
			LastScaleTime:   "",
			CurrentReplicas: 1,
			DesiredReplicas: 1,
		},
		CreatedAt: "",
		UpdatedAt: "",
	}
}*/

func (c *verticalScalers) ScaleGet(id string) (result *corev1.AssemblyFactory, err error) {
	result = &corev1.AssemblyFactory{}
	err = c.client.Get().
		Resource("verticalscaling").
		SubResource("scale").
		Name(id).
		Do().
		Into(result)
	return
}

// List takes label and field selectors, and returns the list of VerticalScalers that match those selectors.
func (c *verticalScalers) List(opts v1.ListOptions) (result *v2.VerticalScalerList, err error) {
	result = &v2.VerticalScalerList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("verticalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

/*
func (c *verticalScalers) List(opts v1.ListOptions) (result *v2.VerticalScalerList, err error) {
	return fakeListResult(), nil
}

func fakeListResult() *v2.VerticalScalerList {
	minReplicas := int32(1)
	return &v2.VerticalScalerList{
		TypeMeta: metav1.TypeMeta{
			Kind:       "VerticalScaler",
			APIVersion: "v1",
		},
		ListMeta: metav1.ListMeta{
			SelfLink:        "abc",
			ResourceVersion: "xyz",
		},
		Items: []v2.VerticalScaler{
			v2.VerticalScaler{
				Id:                 "HSA001",
				Name:               "example1",
				Description:        "Vertical auto scale",
				ScaleType:          "AUTOHS",
				RepresentationSkew: "ACTIVE",
				State:              "",
				Spec: v2.VerticalScalerSpec{
					// ScaleTargetRef: "ASM001",
					ScaleTargetRef: v2.CrossVersionObjectReference{
						Kind:       "ReplicationController",
						Name:       "myapp",
						// APIVersion: tc.resource.api_version,
					},
					MinReplicas:    &minReplicas,
					MaxReplicas:    5,
					Metrics: []v2.MetricSpec{
						{
							Type:   "Resource",
							Object: &v2.ObjectMetricSource{},
							Resource: &v2.ResourceMetricSource{
								Name:           "CPU",
								MinTargetValue: "40",
								MaxTargetValue: "80",
								MetricTimeSpec: v2.MetricTimeSpec{
									ScaleUpBy:         "5m",
									ScaleUpWaitTime:   "5m",
									ScaleDownBy:       "5m",
									ScaleDownWaitTime: "5m",
								},
							},
						},
						{
							Type:   "Resource",
							Object: &v2.ObjectMetricSource{},
							Resource: &v2.ResourceMetricSource{
								Name:           "memory",
								MinTargetValue: "2",
								MaxTargetValue: "4",
								MetricTimeSpec: v2.MetricTimeSpec{},
							},
						},
						{
							Type: "Object",
							Object: &v2.ObjectMetricSource{
								Target:         "hits-per-second",
								TargetValue:    "1000",
								MetricTimeSpec: v2.MetricTimeSpec{},
							},
							Resource: &v2.ResourceMetricSource{},
						},
					},
				},
				Status: v2.VerticalScalerStatus{
					LastScaleTime:   "",
					CurrentReplicas: 1,
					DesiredReplicas: 1,
				},
				CreatedAt: "",
				UpdatedAt: "",
			},
		},
	}
}*/

// Watch returns a watch.Interface that watches the requested verticalScalers.
func (c *verticalScalers) Watch(opts v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Watch().
		Namespace(c.ns).
		Resource("verticalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched verticalScaler.
func (c *verticalScalers) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.VerticalScaler, err error) {
	result = &v2.VerticalScaler{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("verticalscaling").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}

// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	// "fmt"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	v2 "k8s.io/api/autoscaling/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	types "k8s.io/apimachinery/pkg/types"
	watch "k8s.io/apimachinery/pkg/watch"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
//	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

)

// HorizontalScalersGetter has a method to return a HorizontalScalerInterface.
// A group's client should implement this interface.
type HorizontalScalersGetter interface {
	HorizontalScalers() HorizontalScalerInterface
}

// HorizontalScalerInterface has methods to work with HorizontalScaler resources.
type HorizontalScalerInterface interface {
	Create(*v2.HorizontalScaler) (*v2.HorizontalScaler, error)
	Update(*v2.HorizontalScaler) (*v2.HorizontalScaler, error)
	UpdateStatus(*v2.HorizontalScaler) (*v2.HorizontalScaler, error)
	Delete(name string, options *v1.DeleteOptions) error
	DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error
	Get(name string, options v1.GetOptions) (*v2.HorizontalScaler, error)
	List(opts v1.ListOptions) (*v2.HorizontalScalerList, error)
	Watch(opts v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.HorizontalScaler, err error)
	HorizontalPodAutoscalerExpansion
}

// horizontalScalers implements HorizontalScalerInterface
type horizontalScalers struct {
	client rest.Interface
	ns     string
}

// newHorizontalPodAutoscalers returns a HorizontalScalers
func newHorizontalScalers(c *Autoscalingv1Client) *horizontalScalers {
	return &horizontalScalers{
		client: c.RESTClient(),
	}
}

// Create takes the representation of a horizontalPodAutoscaler and creates it.  Returns the server's representation of the horizontalPodAutoscaler, and an error, if there is any.
func (c *horizontalScalers) Create(horizontalPodAutoscaler *v2.HorizontalScaler) (result *v2.HorizontalScaler, err error) {
	result = &v2.HorizontalScaler{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("horizontalscaling").
		Body(horizontalPodAutoscaler).
		Do().
		Into(result)
	return
}

// Update takes the representation of a horizontalPodAutoscaler and updates it. Returns the server's representation of the horizontalPodAutoscaler, and an error, if there is any.
func (c *horizontalScalers) Update(horizontalPodAutoscaler *v2.HorizontalScaler) (result *v2.HorizontalScaler, err error) {
	result = &v2.HorizontalScaler{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("horizontalscaling").
		Name(horizontalPodAutoscaler.Id).
		Body(horizontalPodAutoscaler).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *horizontalScalers) UpdateStatus(horizontalPodAutoscaler *v2.HorizontalScaler) (result *v2.HorizontalScaler, err error) {
	result = &v2.HorizontalScaler{}
	err = c.client.Put().
		Resource("horizontalscaling").
		Name(horizontalPodAutoscaler.Id).
		SubResource("status").
		Body(horizontalPodAutoscaler).
		Do().
		Into(result)
	return
}

// Delete takes name of the horizontalPodAutoscaler and deletes it. Returns an error if one occurs.
func (c *horizontalScalers) Delete(name string, options *v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("horizontalscaling").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *horizontalScalers) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("horizontalscaling").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the horizontalPodAutoscaler, and returns the corresponding horizontalPodAutoscaler object, and an error if there is any.
func (c *horizontalScalers) Get(name string, options v1.GetOptions) (result *v2.HorizontalScaler, err error) {
	result = &v2.HorizontalScaler{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("horizontalscaling").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)

	return
}
/*
func (c *horizontalScalers) Get(name string, options v1.GetOptions) (*v2.HorizontalScaler, error) {
	return fakeResult(), nil
}

func fakeResult() *v2.HorizontalScaler {
	minReplicas := int32(1)
	return &v2.HorizontalScaler{
		TypeMeta: metav1.TypeMeta{
			Kind:       "HorizontalScaler",
			APIVersion: "v1",
		},
		Id:                 "HSA001",
		Name:               "example1",
		Description:        "Horizontal auto scale",
		ScaleType:          "AUTOHS",
		RepresentationSkew: "ACTIVE",
		State:              "",
		Spec: v2.HorizontalPodAutoscalerSpec{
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
		Status: v2.HorizontalPodAutoscalerStatus{
			LastScaleTime:   "",
			CurrentReplicas: 1,
			DesiredReplicas: 1,
		},
		CreatedAt: "",
		UpdatedAt: "",
	}
}*/

// List takes label and field selectors, and returns the list of HorizontalScalers that match those selectors.
func (c *horizontalScalers) List(opts v1.ListOptions) (result *v2.HorizontalScalerList, err error) {
	result = &v2.HorizontalScalerList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("horizontalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}
/*
func (c *horizontalScalers) List(opts v1.ListOptions) (result *v2.HorizontalScalerList, err error) {
	return fakeListResult(), nil
}

func fakeListResult() *v2.HorizontalScalerList {
	minReplicas := int32(1)
	return &v2.HorizontalScalerList{
		TypeMeta: metav1.TypeMeta{
			Kind:       "HorizontalScaler",
			APIVersion: "v1",
		},
		ListMeta: metav1.ListMeta{
			SelfLink:        "abc",
			ResourceVersion: "xyz",
		},
		Items: []v2.HorizontalScaler{
			v2.HorizontalScaler{
				Id:                 "HSA001",
				Name:               "example1",
				Description:        "Horizontal auto scale",
				ScaleType:          "AUTOHS",
				RepresentationSkew: "ACTIVE",
				State:              "",
				Spec: v2.HorizontalPodAutoscalerSpec{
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
				Status: v2.HorizontalPodAutoscalerStatus{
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

// Watch returns a watch.Interface that watches the requested horizontalScalers.
func (c *horizontalScalers) Watch(opts v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Get().
		Namespace(c.ns).
		Resource("horizontalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched horizontalPodAutoscaler.
func (c *horizontalScalers) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.HorizontalScaler, err error) {
	result = &v2.HorizontalScaler{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("horizontalscaling").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}

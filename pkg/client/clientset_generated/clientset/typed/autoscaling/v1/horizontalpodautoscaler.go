// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	// "fmt"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/scheme"
	v2 "k8s.io/api/autoscaling/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	types "k8s.io/apimachinery/pkg/types"
	watch "k8s.io/apimachinery/pkg/watch"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
//	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

)

// HorizontalPodAutoscalersGetter has a method to return a HorizontalPodAutoscalerInterface.
// A group's client should implement this interface.
type HorizontalPodAutoscalersGetter interface {
	HorizontalPodAutoscalers(namespace string) HorizontalPodAutoscalerInterface
}

// HorizontalPodAutoscalerInterface has methods to work with HorizontalPodAutoscaler resources.
type HorizontalPodAutoscalerInterface interface {
	Create(*v2.HorizontalPodAutoscaler) (*v2.HorizontalPodAutoscaler, error)
	Update(*v2.HorizontalPodAutoscaler) (*v2.HorizontalPodAutoscaler, error)
	UpdateStatus(*v2.HorizontalPodAutoscaler) (*v2.HorizontalPodAutoscaler, error)
	Delete(name string, options *v1.DeleteOptions) error
	DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error
	Get(name string, options v1.GetOptions) (*v2.HorizontalPodAutoscaler, error)
	List(opts v1.ListOptions) (*v2.HorizontalPodAutoscalerList, error)
	Watch(opts v1.ListOptions) (watch.Interface, error)
	Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.HorizontalPodAutoscaler, err error)
	HorizontalPodAutoscalerExpansion
}

// horizontalPodAutoscalers implements HorizontalPodAutoscalerInterface
type horizontalPodAutoscalers struct {
	client rest.Interface
	ns     string
}

// newHorizontalPodAutoscalers returns a HorizontalPodAutoscalers
func newHorizontalPodAutoscalers(c *Autoscalingv1Client, namespace string) *horizontalPodAutoscalers {
	return &horizontalPodAutoscalers{
		client: c.RESTClient(),
		ns:     namespace,
	}
}

// Create takes the representation of a horizontalPodAutoscaler and creates it.  Returns the server's representation of the horizontalPodAutoscaler, and an error, if there is any.
func (c *horizontalPodAutoscalers) Create(horizontalPodAutoscaler *v2.HorizontalPodAutoscaler) (result *v2.HorizontalPodAutoscaler, err error) {
	result = &v2.HorizontalPodAutoscaler{}
	err = c.client.Post().
		Namespace(c.ns).
		Resource("horizontalpodautoscalers").
		Body(horizontalPodAutoscaler).
		Do().
		Into(result)
	return
}

// Update takes the representation of a horizontalPodAutoscaler and updates it. Returns the server's representation of the horizontalPodAutoscaler, and an error, if there is any.
func (c *horizontalPodAutoscalers) Update(horizontalPodAutoscaler *v2.HorizontalPodAutoscaler) (result *v2.HorizontalPodAutoscaler, err error) {
	result = &v2.HorizontalPodAutoscaler{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("horizontalpodautoscalers").
		Name(horizontalPodAutoscaler.Name).
		Body(horizontalPodAutoscaler).
		Do().
		Into(result)
	return
}

// UpdateStatus was generated because the type contains a Status member.
// Add a +genclientstatus=false comment above the type to avoid generating UpdateStatus().

func (c *horizontalPodAutoscalers) UpdateStatus(horizontalPodAutoscaler *v2.HorizontalPodAutoscaler) (result *v2.HorizontalPodAutoscaler, err error) {
	result = &v2.HorizontalPodAutoscaler{}
	err = c.client.Put().
		Namespace(c.ns).
		Resource("horizontalpodautoscalers").
		Name(horizontalPodAutoscaler.Name).
		SubResource("status").
		Body(horizontalPodAutoscaler).
		Do().
		Into(result)
	return
}

// Delete takes name of the horizontalPodAutoscaler and deletes it. Returns an error if one occurs.
func (c *horizontalPodAutoscalers) Delete(name string, options *v1.DeleteOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("horizontalpodautoscalers").
		Name(name).
		Body(options).
		Do().
		Error()
}

// DeleteCollection deletes a collection of objects.
func (c *horizontalPodAutoscalers) DeleteCollection(options *v1.DeleteOptions, listOptions v1.ListOptions) error {
	return c.client.Delete().
		Namespace(c.ns).
		Resource("horizontalpodautoscalers").
		VersionedParams(&listOptions, scheme.ParameterCodec).
		Body(options).
		Do().
		Error()
}

// Get takes name of the horizontalPodAutoscaler, and returns the corresponding horizontalPodAutoscaler object, and an error if there is any.
func (c *horizontalPodAutoscalers) Get(name string, options v1.GetOptions) (result *v2.HorizontalPodAutoscaler, err error) {
	result = &v2.HorizontalPodAutoscaler{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("horizontalpodautoscalers").
		Name(name).
		VersionedParams(&options, scheme.ParameterCodec).
		Do().
		Into(result)

	return
}
/*
func (c *horizontalPodAutoscalers) Get(name string, options v1.GetOptions) (*v2.HorizontalPodAutoscaler, error) {
	return fakeResult(), nil
}

func fakeResult() *v2.HorizontalPodAutoscaler {
	minReplicas := int32(1)
	return &v2.HorizontalPodAutoscaler{
		TypeMeta: metav1.TypeMeta{
			Kind:       "HorizontalPodAutoscaler",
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

// List takes label and field selectors, and returns the list of HorizontalPodAutoscalers that match those selectors.
func (c *horizontalPodAutoscalers) List(opts v1.ListOptions) (result *v2.HorizontalPodAutoscalerList, err error) {
	result = &v2.HorizontalPodAutoscalerList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("horizontalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}
/*
func (c *horizontalPodAutoscalers) List(opts v1.ListOptions) (result *v2.HorizontalPodAutoscalerList, err error) {
	return fakeListResult(), nil
}

func fakeListResult() *v2.HorizontalPodAutoscalerList {
	minReplicas := int32(1)
	return &v2.HorizontalPodAutoscalerList{
		TypeMeta: metav1.TypeMeta{
			Kind:       "HorizontalPodAutoscaler",
			APIVersion: "v1",
		},
		ListMeta: metav1.ListMeta{
			SelfLink:        "abc",
			ResourceVersion: "xyz",
		},
		Items: []v2.HorizontalPodAutoscaler{
			v2.HorizontalPodAutoscaler{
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

// Watch returns a watch.Interface that watches the requested horizontalPodAutoscalers.
func (c *horizontalPodAutoscalers) Watch(opts v1.ListOptions) (watch.Interface, error) {
	opts.Watch = true
	return c.client.Get().
		Namespace(c.ns).
		Resource("horizontalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Watch()
}

// Patch applies the patch and returns the patched horizontalPodAutoscaler.
func (c *horizontalPodAutoscalers) Patch(name string, pt types.PatchType, data []byte, subresources ...string) (result *v2.HorizontalPodAutoscaler, err error) {
	result = &v2.HorizontalPodAutoscaler{}
	err = c.client.Patch(pt).
		Namespace(c.ns).
		Resource("horizontalpodautoscalers").
		SubResource(subresources...).
		Name(name).
		Body(data).
		Do().
		Into(result)
	return
}

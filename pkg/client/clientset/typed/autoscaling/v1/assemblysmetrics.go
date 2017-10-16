// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	// "fmt"
	// scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	v2 "k8s.io/api/autoscaling/v1"
	// v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// types "k8s.io/apimachinery/pkg/types"
	// watch "k8s.io/apimachinery/pkg/watch"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

)

type AssemblysmetricsGetter interface {
	Assemblysmetrics() AssemblysmetricInterface
}

type AssemblysmetricInterface interface {
	List(id string) (*v2.AssemblysmetricList, error)
	AssemblysmetricExpansion
}

type assemblysmetrics struct {
	client rest.Interface
	ns     string
}

func newAssemblysmetrics(c *Autoscalingv1Client) *assemblysmetrics {
	return &assemblysmetrics{
		client: c.RESTClient(),
	}
}


// func (c *assemblysmetrics) List(id string) (result *v2.AssemblysmetricList, err error) {
// 	result = &v2.AssemblysmetricList{}
// 	err = c.client.Get().
// 		Resource("horizontalscaling").
// 		SubResource("metrics").
// 		Name(id).
// 		// VersionedParams(&opts, scheme.ParameterCodec).
// 		Do().
// 		Into(result)
// 	return
// }

func (c *assemblysmetrics) List(id string) (result *v2.AssemblysmetricList, err error) {

	return fakeResult(), nil
}

func fakeResult() *v2.AssemblysmetricList {

	return &v2.AssemblysmetricList{
	TypeMeta: metav1.TypeMeta{
		Kind:       "HorizontalPodAutoscaler",
		APIVersion: "v1",
	},
	Title:"Assembly metric",
	FromDate: "2001-01-11:16:1010Z",
	ToDate: "2011-01-11:10:1010Z",
	Items: []v2.Item{
		{
		ID:"007",
		Name:"memory",
		Values: []v2.Value{
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},
			{
				Date:"111111",
				Value:80,
			},

		},
	},
	},
}
}

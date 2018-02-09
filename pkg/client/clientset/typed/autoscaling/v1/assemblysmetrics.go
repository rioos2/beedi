// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	// "fmt"
	// scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	// v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type AssemblysmetricsGetter interface {
	Assemblysmetrics() AssemblysmetricInterface
}

type AssemblysmetricInterface interface {
	// List(id string) (*v2.AssemblysmetricList, error)
	List(id string) (v2.AssemblyMetricsInfo, error)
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

func (c *assemblysmetrics) List(id string) (result v2.AssemblyMetricsInfo, err error) {
	// 	result = &v2.AssemblysmetricList{}
	// 	err = c.client.Get().
	// 		Resource("horizontalscaling").
	// 		SubResource("metrics").
	// 		Name(id).
	// 		// VersionedParams(&opts, scheme.ParameterCodec).
	// 		Do().
	// 		Into(result)
	// 	return
	return fakeResult(), nil
}

func fakeResult() v2.AssemblyMetricsInfo {

	return v2.AssemblyMetricsInfo{
		"assembly001": 90, "assembly002": 90, "assembly003": 50,
	}
}

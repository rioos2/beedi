// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	// "fmt"
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	// types "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// watch "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type AssemblysmetricsGetter interface {
	Assemblysmetrics() AssemblysmetricInterface
}

type AssemblysmetricInterface interface {
	List(id string) (*v2.ScalingMetricList, error)
	// List(id string) (*v2.AssemblyMetricsInfo, error)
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

func (c *assemblysmetrics) List(id string) (result *v2.ScalingMetricList, err error) {
	result = &v2.ScalingMetricList{}
	opts := metav1.ListOptions{}
	opts.LabelSelector = "job=rioos_sh_containers"
	err = c.client.Get().
		Resource("horizontalscaling").
		VersionedParams(&opts, scheme.ParameterCodec).
		Name(id).
		SubResource("metrics").
		Do().
		Into(result)
	return
}

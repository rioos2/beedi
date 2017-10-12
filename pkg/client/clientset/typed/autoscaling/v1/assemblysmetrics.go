// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	// "fmt"
	scheme "gitlab.com/rioos/beedi/pkg/client/clientset/scheme"
	v2 "k8s.io/api/autoscaling/v1"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// types "k8s.io/apimachinery/pkg/types"
	// watch "k8s.io/apimachinery/pkg/watch"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
//	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

)

type AssemblysmetricsGetter interface {
	Assemblysmetrics(namespace string) AssemblysmetricInterface
}

type AssemblysmetricInterface interface {
	List(id string, opts v1.ListOptions) (*v2.AssemblysmetricList, error)
	AssemblysmetricExpansion
}

type assemblysmetrics struct {
	client rest.Interface
	ns     string
}

func newAssemblysmetrics(c *Autoscalingv1Client, namespace string) *assemblysmetrics {
	return &assemblysmetrics{
		client: c.RESTClient(),
		ns:     namespace,
	}
}


func (c *assemblysmetrics) List(id string, opts v1.ListOptions) (result *v2.AssemblysmetricList, err error) {
	result = &v2.AssemblysmetricList{}
	err = c.client.Get().
		Namespace(c.ns).
		Resource("horizontalscaling").
		SubResource("metrics").
		Name(id).
		VersionedParams(&opts, scheme.ParameterCodec).
		Do().
		Into(result)
	return
}

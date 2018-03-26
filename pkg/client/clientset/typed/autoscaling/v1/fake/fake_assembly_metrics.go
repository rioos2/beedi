// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	// "testing"
	v2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	testing "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"


)
var horizontalscalerKind = schema.GroupVersionKind{Group: "autoscaling", Version: "v1", Kind: "ScalingMetric"}
type FakeAssemblysmetric struct {
	Fake *FakeAutoscalingv1
}

func (c *FakeAssemblysmetric) List(id string) (result *v2.ScalingMetricList, err error) {
	obj, err := c.Fake.
		Invokes(testing.NewListAction(horizontalscalersResource, horizontalscalerKind, "", metav1.ListOptions{}), &v2.ScalingMetricList{})

	if obj == nil {
		return nil, err
	}

	list := &v2.ScalingMetricList{}
	for _, item := range obj.(*v2.ScalingMetricList).Items {
			list.Items = append(list.Items, item)
	}
	return list, err
}

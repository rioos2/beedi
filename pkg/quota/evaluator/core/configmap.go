/* Copyright (c) 2018 Rio Advancement Inc. */

package core

import (
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/quota"
	"gitlab.com/rioos/beedi/pkg/quota/generic"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
)

// NewSettingMapEvaluator returns an evaluator that can evaluate settingMaps
func NewSettingMapEvaluator(rioClient clientset.Interface) quota.Evaluator {
	return &generic.ObjectCountEvaluator{
		AllowCreateOnUpdate: false,
		InternalGroupKind:   api.Kind("SettingMap"),
		ResourceName:        api.ResourceSettingMaps,
		ListFuncByNamespace: func(namespace string, options metav1.ListOptions) ([]runtime.Object, error) {
			itemList, err := rioClient.Core().SettingMaps(namespace).List(options)
			if err != nil {
				return nil, err
			}
			results := make([]runtime.Object, 0, len(itemList.Items))
			for i := range itemList.Items {
				results = append(results, &itemList.Items[i])
			}
			return results, nil
		},
	}
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package core

import (
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/quota"
	"gitlab.com/rioos/beedi/pkg/quota/generic"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
)

// NewRegistry returns a registry that knows how to deal with core rioos resources
// If an informer factory is provided, evaluators will use them.
func NewRegistry(rioClient clientset.Interface, f informers.SharedInformerFactory) quota.Registry {
	pod := NewPodEvaluator(rioClient, f)
	service := NewServiceEvaluator(rioClient)
	replicationController := NewReplicationControllerEvaluator(rioClient)
	resourceQuota := NewResourceQuotaEvaluator(rioClient)
	secret := NewSecretEvaluator(rioClient)
	settingMap := NewSettingMapEvaluator(rioClient)
	persistentVolumeClaim := NewPersistentVolumeClaimEvaluator(rioClient, f)
	return &generic.GenericRegistry{
		InternalEvaluators: map[schema.GroupKind]quota.Evaluator{
			pod.GroupKind():                   pod,
			service.GroupKind():               service,
			replicationController.GroupKind(): replicationController,
			secret.GroupKind():                secret,
			settingMap.GroupKind():            settingMap,
			resourceQuota.GroupKind():         resourceQuota,
			persistentVolumeClaim.GroupKind(): persistentVolumeClaim,
		},
	}
}

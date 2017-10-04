/*
Copyright 2016 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package core

import (
	"k8s.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions"
	"gitlab.com/rioos/beedi/pkg/quota"
	"gitlab.com/rioos/beedi/pkg/quota/generic"
)

// NewRegistry returns a registry that knows how to deal with core rioos resources
// If an informer factory is provided, evaluators will use them.
func NewRegistry(rioClient clientset.Interface, f informers.SharedInformerFactory) quota.Registry {
	pod := NewPodEvaluator(rioClient, f)
	service := NewServiceEvaluator(rioClient)
	replicationController := NewReplicationControllerEvaluator(rioClient)
	resourceQuota := NewResourceQuotaEvaluator(rioClient)
	secret := NewSecretEvaluator(rioClient)
	configMap := NewConfigMapEvaluator(rioClient)
	persistentVolumeClaim := NewPersistentVolumeClaimEvaluator(rioClient, f)
	return &generic.GenericRegistry{
		InternalEvaluators: map[schema.GroupKind]quota.Evaluator{
			pod.GroupKind():                   pod,
			service.GroupKind():               service,
			replicationController.GroupKind(): replicationController,
			secret.GroupKind():                secret,
			configMap.GroupKind():             configMap,
			resourceQuota.GroupKind():         resourceQuota,
			persistentVolumeClaim.GroupKind(): persistentVolumeClaim,
		},
	}
}

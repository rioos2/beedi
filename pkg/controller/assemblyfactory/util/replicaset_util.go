/*
Copyright 2016 The Kubernetes Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package util

/*
import (
	"fmt"

	"github.com/golang/glog"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	errorsutil "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	"gitlab.com/rioos/beedi/pkg/api"
	corev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/retry"
	"gitlab.com/rioos/beedi/pkg/controller"
	labelsutil "gitlab.com/rioos/beedi/pkg/util/labels"
)

// TODO: use client library instead when it starts to support update retries
//       see https://github.com/kubernetes/kubernetes/issues/21479
type updateRSFunc func(rs *v1.Assembly) error

// UpdateRSWithRetries updates a RS with given applyUpdate function. Note that RS not found error is ignored.
// The returned bool value can be used to tell if the RS is actually updated.
func UpdateRSWithRetries(rsClient corev1.AssemblyInterface, rsLister corelisters.AssemblyLister, namespace, name string, applyUpdate updateRSFunc) (*v1.Assembly, error) {
	var rs *v1.Assembly

	retryErr := retry.RetryOnConflict(retry.DefaultBackoff, func() error {
		var err error
		rs, err = rsLister.Assemblys(namespace).Get(name)
		if err != nil {
			return err
		}
		obj, deepCopyErr := api.Scheme.DeepCopy(rs)
		if deepCopyErr != nil {
			return deepCopyErr
		}
		rs = obj.(*v1.Assembly)
		// Apply the update, then attempt to push it to the apiserver.
		if applyErr := applyUpdate(rs); applyErr != nil {
			return applyErr
		}
		rs, err = rsClient.Update(rs)
		return err
	})

	// Ignore the precondition violated error, but the RS isn't updated.
	if retryErr == errorsutil.ErrPreconditionViolated {
		glog.V(4).Infof("Replica set %s/%s precondition doesn't hold, skip updating it.", namespace, name)
		retryErr = nil
	}

	return rs, retryErr
}

// GetAssemblyHash returns the pod template hash of a Assembly's pod template space
func GetAssemblyHash(rs *v1.Assembly, uniquifier *int64) (string, error) {
	template, err := api.Scheme.DeepCopy(rs.Spec.Template)
	if err != nil {
		return "", err
	}
	rsTemplate := template.(v1.AssemblyTemplateSpec)
	rsTemplate.Labels = labelsutil.CloneAndRemoveLabel(rsTemplate.Labels, v1.DefaultAssemblyFactoryUniqueLabelKey)
	return fmt.Sprintf("%d", controller.ComputeHash(&rsTemplate, uniquifier)), nil
}
*/

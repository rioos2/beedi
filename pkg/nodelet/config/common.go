/*
Copyright 2014 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Common logic used by both http and file channels.
package config

import (
	"crypto/md5"
	"encoding/hex"
	"fmt"

	"gitlab.com/rioos/beedi/pkg/api"
	// "gitlab.com/rioos/beedi/pkg/api/helper"
	// k8s_api_v1 "gitlab.com/rioos/beedi/pkg/api/v1"
	// "gitlab.com/rioos/beedi/pkg/api/validation"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/util/hash"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilyaml "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/yaml"

	"github.com/golang/glog"
)

// Generate a job name that is unique among nodes by appending the nodeName.
func generateJobName(name string, nodeName types.NodeName) string {
	return fmt.Sprintf("%s-%s", name, nodeName)
}

func applyDefaults(job *v1.Job, source string, isFile bool, nodeName types.NodeName) error {
	if len(job.UID) == 0 {
		hasher := md5.New()
		if isFile {
			fmt.Fprintf(hasher, "host:%s", nodeName)
			fmt.Fprintf(hasher, "file:%s", source)
		} else {
			fmt.Fprintf(hasher, "url:%s", source)
		}
		hash.DeepHashObject(hasher, job)
		job.UID = types.UID(hex.EncodeToString(hasher.Sum(nil)[0:]))
		glog.V(5).Infof("Generated UID %q job %q from %s", job.UID, job.Name, source)
	}

	job.Name = generateJobName(job.Name, nodeName)
	glog.V(5).Infof("Generated Name %q for UID %q from URL %s", job.Name, job.UID, source)

	if job.Namespace == "" {
		job.Namespace = metav1.NamespaceDefault
	}
	glog.V(5).Infof("Using namespace %q for job %q from %s", job.Namespace, job.Name, source)

	// Set the Host field to indicate this job is scheduled on the current node.
	job.Spec.NodeID = string(nodeName)

	job.ObjectMeta.SelfLink = getSelfLink(job.Name, job.Namespace)

	if job.Annotations == nil {
		job.Annotations = make(map[string]string)
	}
	// The generated UID is the hash of the file.
	job.Annotations[riotypes.ConfigHashAnnotationKey] = string(job.UID)

	if isFile {
		// Applying the default Taint tolerations to static jobs,
		// so they are not evicted when there are node problems.
		// helper.AddOrUpdateTolerationInJob(job, &api.Toleration{
		// 	Operator: "Exists",
		// 	Effect:   api.TaintEffectNoExecute,
		// })
	}

	// Set the default status to pending.
	job.Status.Phase = v1.JobPending
	return nil
}

func getSelfLink(name, namespace string) string {
	var selfLink string
	if len(namespace) == 0 {
		namespace = metav1.NamespaceDefault
	}
	selfLink = fmt.Sprintf("/api/"+api.Registry.GroupOrDie(api.GroupName).GroupVersion.Version+"/namespaces/%s/jobs/%s", namespace, name)
	return selfLink
}

type defaultFunc func(job *v1.Job) error

func tryDecodeSingleJob(data []byte, defaultFn defaultFunc) (parsed bool, job *v1.Job, err error) {
	// JSON is valid YAML, so this should work for everything.
	json, err := utilyaml.ToJSON(data)
	if err != nil {
		return false, nil, err
	}
	obj, err := runtime.Decode(api.Codecs.UniversalDecoder(), json)
	if err != nil {
		return false, job, err
	}

	newJob, ok := obj.(*v1.Job)
	// Check whether the object could be converted to single job.
	if !ok {
		err = fmt.Errorf("invalid job: %#v", obj)
		return false, job, err
	}

	// Apply default values and validate the job.
	if err = defaultFn(newJob); err != nil {
		return true, job, err
	}
	// if errs := validation.ValidateJob(newJob); len(errs) > 0 {
	// 	err = fmt.Errorf("invalid job: %v", errs)
	// 	return true, job, err
	// }
	v1Job := &v1.Job{}
	// if err := k8s_api_v1.Convert_api_Job_To_v1_Job(newJob, v1Job, nil); err != nil {
	// 	return true, nil, err
	// }
	return true, v1Job, nil
}

// func tryDecodeJobList(data []byte, defaultFn defaultFunc) (parsed bool, jobs v1.JobList, err error) {
// 	obj, err := runtime.Decode(api.Codecs.UniversalDecoder(), data)
// 	if err != nil {
// 		return false, jobs, err
// 	}
//
// 	newJobs, ok := obj.(*api.JobList)
// 	// Check whether the object could be converted to list of jobs.
// 	if !ok {
// 		err = fmt.Errorf("invalid jobs list: %#v", obj)
// 		return false, jobs, err
// 	}
//
// 	// Apply default values and validate jobs.
// 	for i := range newJobs.Items {
// 		newJob := &newJobs.Items[i]
// 		if err = defaultFn(newJob); err != nil {
// 			return true, jobs, err
// 		}
// 		if errs := validation.ValidateJob(newJob); len(errs) > 0 {
// 			err = fmt.Errorf("invalid job: %v", errs)
// 			return true, jobs, err
// 		}
// 	}
// 	v1Jobs := &v1.JobList{}
// 	/*MEGAM*/
// 	/*if err := k8s_api_v1.Convert_api_JobList_To_v1_JobList(newJobs, v1Jobs, nil); err != nil {
// 		return true, jobs, err
// 	}*/
// 	return true, *v1Jobs, err
// }

/*
Copyright (c) 2018 Rio Advancement Inc.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package nodelet

import (
	"fmt"
	"strings"
	"time"

	"github.com/golang/glog"
	apihelpers "gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	jobs "gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

const (
	runOnceManifestDelay     = 1 * time.Second
	runOnceMaxRetries        = 10
	runOnceRetryDelay        = 10 * time.Second
	runOnceRetryDelayBackoff = 2
)

type RunAssemblyResult struct {
	Assembly *v1.Assembly
	Err      error
}

// RunOnce polls from one configuration update and run the associated assemblys.
func (nl *Nodelet) RunOnce(jobMgr *jobs.JobController) ([]RunAssemblyResult, error) {
	glog.Infof("Sync process starting .....")
	nl.jobManager = jobMgr
	if jobMgr == nil {
		return nil, fmt.Errorf("Jobserver not initialized cannot sync assemblys")
	}
	// Setup filesystem directories.
	if err := nl.setupDataDirs(); err != nil {
		return nil, err
	}

	// TODO: instead of getting all assembly get assemblys by node id
	// selector := fields.SelectorFromSet(fields.Set{"meta_data.rioos_sh_instance_id": nl.nodeID})
	// metav1.ListOptions{FieldSelector: selector.String()}
	assemblyList, err := nl.aranClient.CoreV1().Assemblys().List(metav1.ListOptions{})
	if err != nil {
		return nil, err
	}

	assemblys := nl.filterNodeAssemblys(assemblyList)
	// Sync local cache
	for _, assembly := range assemblys {

		if assembly.DeletedAt == "" {
			nl.assemblyManager.UpdateAssembly(assembly)
			nl.statusManager.SetAssemblyStatus(assembly, assembly.Status)
			// nl.probeManager.AddAssembly(assembly)
		}
	}
	results, err := nl.runOnce(assemblys, runOnceRetryDelay)
	if err != nil {
		glog.Errorf("Error to sync assemblys err: [%v] ", err)
	}
	return results, err
}

func (nl *Nodelet) filterNodeAssemblys(assemblyList *v1.AssemblyList) []*v1.Assembly {
	results := make([]*v1.Assembly, 0)
	for _, assembly := range assemblyList.Items {
		if assembly.NodeName() == nl.apiGeneratedId && assembly.Status.Phase != v1.AssemblyDestroyed {
			asm := new(v1.Assembly)
			*asm = assembly
			results = append(results, asm)
		}
	}
	return results
}

// runOnce runs a given set of assemblys and returns their status.
func (nl *Nodelet) runOnce(assemblys []*v1.Assembly, retryDelay time.Duration) (results []RunAssemblyResult, err error) {
	ch := make(chan RunAssemblyResult)
	admitted := []*v1.Assembly{}
	for _, assembly := range assemblys {
		// Check if we can admit the assembly.
		if ok, reason, message := nl.canAdmitAssembly(assembly); !ok {
			nl.rejectAssembly(assembly, reason, message)
			results = append(results, RunAssemblyResult{assembly, nil})
			continue
		}

		admitted = append(admitted, assembly)
		go func(assembly *v1.Assembly) {
			err := nl.runAssembly(assembly, retryDelay)
			ch <- RunAssemblyResult{assembly, err}
		}(assembly)
	}

	glog.Infof("Waiting for %d assemblys", len(admitted))
	failedAssemblys := []string{}
	for i := 0; i < len(admitted); i++ {
		res := <-ch
		results = append(results, res)
		if res.Err != nil {
			// TODO(proppy): report which containers failed the assembly.
			glog.Infof("Failed to start assembly %q: %v", format.Assembly(res.Assembly), res.Err)
			failedAssemblys = append(failedAssemblys, format.Assembly(res.Assembly))
		} else {
			glog.Infof("started assembly %q", format.Assembly(res.Assembly))
		}
	}
	if len(failedAssemblys) > 0 {
		return results, fmt.Errorf("error running assemblys: %v", failedAssemblys)
	}
	glog.Infof("%d assemblys started", len(assemblys))
	return results, err
}

// rejectAssembly records an event about the assembly with the given reason and message,
// and updates the assembly to the failed phase in the status manage.
func (nl *Nodelet) rejectAssembly(assembly *v1.Assembly, reason, message string) {
	nl.recorder.Eventf(assembly, nil, v1.EventTypeWarning, reason, message)
	nl.statusManager.SetAssemblyStatus(assembly, &v1.AssemblyStatus{
		Phase:   v1.AssemblyFailed,
		Reason:  reason,
		Message: "Assembly " + message})
}

// canAdmitAssembly determines if a assembly can be admitted, and gives a reason if it
// cannot. "assembly" is new assembly, while "assemblys" are all admitted assemblys
// The function returns a boolean value indicating whether the assembly
// can be admitted, a brief single-word reason and a message explaining why
// the assembly cannot be admitted.
func (nl *Nodelet) canAdmitAssembly(assembly *v1.Assembly) (bool, string, string) {
	// TODO: When disk space scheduling is implemented (#11976), remove the out-of-disk check here and
	// add the disk space predicate to predicates.GeneralPredicates.

	if assembly.Status.Phase == v1.AssemblyFailed {
		return false, assembly.Status.Reason, assembly.Status.Message
	}

	if nl.isOutOfDisk() {
		glog.Warningf("Failed to admit assembly %v - %s", format.Assembly(assembly), "predicate fails due to OutOfDisk")
		return false, "OutOfDisk", "cannot be started due to lack of disk space."
	}

	return true, "", ""
}

// runAssembly runs a single assembly and wait until all containers are running.
func (nl *Nodelet) runAssembly(assembly *v1.Assembly, retryDelay time.Duration) error {
	delay := retryDelay
	retry := 0
	for {
		var err error
		var status *rioruntime.AssemblyStatus
		if assembly.InstanceID() != "" {
			switch {
			case assembly.IsContainer():
				if runtime, rerr := nl.GetContainerRuntime(); rerr == nil {
					status, err = runtime.GetAssemblyStatus(assembly.Id, assembly.Name, assembly.Account)
				}
			case assembly.IsMachine():
				if runtime, rerr := nl.GetMachineRuntime(); rerr == nil {
					status, err = runtime.GetAssemblyStatus(assembly.InstanceID(), assembly.Id, assembly.Name)
				}
			default:
				err = fmt.Errorf("Unready runtime plugin that supports (%s).", assembly.ProvisionerType())
			}
		} else {
			if isDeployPending(assembly) || isDeletionPending(assembly) {
				instances := make([]*rioruntime.InstanceStatus, 0)
				instances = append(instances, &rioruntime.InstanceStatus{
					State: rioruntime.InstanceStatePartial,
				})
				status = &rioruntime.AssemblyStatus{
					ID:               assembly.Id,
					Name:             assembly.Name,
					Account:          assembly.Account,
					InstanceStatuses: instances,
				}
			}
		}

		if err != nil || status == nil {
			return fmt.Errorf("Unable to get status for assembly %q: %v", format.Assembly(assembly), err)
		}

		if nl.isAssemblyRunning(assembly, status) {
			glog.Infof("assembly %q instances running", format.Assembly(assembly))
			return nil
		}

		glog.Infof("assembly %q instances not running: syncing", format.Assembly(assembly))

		if err = nl.syncAssembly(syncAssemblyOptions{
			assembly:       assembly,
			assemblyStatus: status,
		}); err != nil && strings.Contains(err.Error(), "not implemented") {
			return fmt.Errorf("error syncing assembly %q: %v", format.Assembly(assembly), err)
		}

		if err != nil {
			glog.Infof("error syncing assembly %q: %v", format.Assembly(assembly), err)
		}
		if retry >= runOnceMaxRetries {
			return fmt.Errorf("timeout error: assembly %q containers not running after %d retries", format.Assembly(assembly), runOnceMaxRetries)
		}
		// TODO(proppy): health checking would be better than waiting + checking the state at the next iteration.
		glog.Infof("assembly %q instances synced, waiting for %v", format.Assembly(assembly), delay)
		time.Sleep(delay)
		retry++
		delay *= runOnceRetryDelayBackoff
	}
	return nil
}

// Partially depleyed
func isDeployPending(assembly *v1.Assembly) bool {
	return (assembly.Status.Phase == v1.AssemblyScheduled ||
		assembly.Status.Phase == v1.AssemblyInitializing ||
		assembly.Status.Phase == v1.AssemblyInitialized)
}

// Partially deleted
func isDeletionPending(assembly *v1.Assembly) bool {
	return assembly.DeletedAt != "" && !(assembly.IsConditionTrue(v1.AssemblyHypervisorRemove) &&
		assembly.IsConditionTrue(v1.AssemblyStorageClean) &&
		assembly.IsConditionTrue(v1.NetworkAddressRemove))
}

// Request submitted to stop assembly but not stopped return true
func shouldStopAssembly(assembly *v1.Assembly, state rioruntime.InstanceState) bool {
	return (assembly.Status.Phase == v1.AssemblyStop ||
		assembly.Status.Phase == v1.AssemblyStopped) &&
		state != rioruntime.InstanceStateExited &&
		assembly.DeletedAt == ""
}

// Fully completed assembly if runtime state is stopped return true
func shouldStartAssembly(assembly *v1.Assembly, state rioruntime.InstanceState) bool {
	return assembly.DeletedAt == "" && assembly.Status.Phase == v1.AssemblyRunning && state == rioruntime.InstanceStateExited
}

// isAssemblyRunning returns true if all containers of a manifest are running.
func (nl *Nodelet) isAssemblyRunning(assembly *v1.Assembly, status *rioruntime.AssemblyStatus) bool {
	// TODO: set container name
	cs := status.FindInstanceStatusByName(assembly.Name)
	if cs == nil || cs.State != rioruntime.InstanceStateRunning {
		glog.Infof("Container (%q) for assembly %q not running", assembly.Name, format.Assembly(assembly))
		return false
	}
	return true
}

func (nl *Nodelet) syncAssembly(opts syncAssemblyOptions) error {
	cs := opts.assemblyStatus.FindInstanceStatusByName(opts.assembly.Name)
	if cs == nil {
		return fmt.Errorf("Instance (%s) state empty", opts.assembly.Name)
	}
	glog.Infof("Instance (%s) current state (%s) ", opts.assembly.Name, cs.State)

	var action jobv1.ActionType
	job := &jobv1.Job{
		ObjectMeta: apihelpers.FormObjectMeta(opts.assembly, opts.assembly.Id, apihelpers.ConcatRandonString(opts.assembly.Name, 3)),
		Id:         fmt.Sprintf("%s/%s", opts.assembly.Name, opts.assembly.Id),
		Spec: &jobv1.Spec{
			Group:  jobv1.AssemblyJob,
			NodeID: nl.apiGeneratedId,
		},
		Status: &jobv1.JobStatus{
			Phase:   jobv1.JobPending,
			Message: "Nodelet resyncing existing assembly",
			Reason:  "Sync existing assembly",
		},
	}

	switch {
	case shouldStartAssembly(opts.assembly, cs.State):
		action = jobv1.ActionStart
	case isDeployPending(opts.assembly):
		action = jobv1.ActionDeploy
	case shouldStopAssembly(opts.assembly, cs.State):
		action = jobv1.ActionStop
	case isDeletionPending(opts.assembly):
		action = jobv1.ActionDelete
	default:
		glog.Infof("Sync no need job operation for assembly (%q)", format.Assembly(opts.assembly))
		return nil
	}
	glog.Infof("Sync assembly (%q) initiates (%v) process", format.Assembly(opts.assembly), action)
	joblist := make([]*jobv1.Job, 0)
	job.Spec.Action = action
	jobUpdate := nodetypes.JobUpdate{
		Jobs:   append(joblist, job),
		Op:     jobv1.AssemblyJob,
		Source: nodetypes.ApiserverSource,
	}
	if err := nl.jobManager.Merge(jobUpdate); err != nil {
		return err
	}

	glog.Infof("Sync process initialized for assembly (%q)", format.Assembly(opts.assembly))
	return nil
}

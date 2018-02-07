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

package lifecycle

import "gitlab.com/rioos/beedi/pkg/apis/core/v1"

// PodAdmitAttributes is the context for a pod admission decision.
// The member fields of this struct should never be mutated.
type PodAdmitAttributes struct {
	// the pod to evaluate for admission
	Pod *v1.Pod
	//Pod *v1.Assembly
	// all pods bound to the nodelet excluding the pod being evaluated
	OtherPods []*v1.Pod
}

// PodAdmitResult provides the result of a pod admission decision.
type PodAdmitResult struct {
	// if true, the pod should be admitted.
	Admit bool
	// a brief single-word reason why the pod could not be admitted.
	Reason string
	// a brief message explaining why the pod could not be admitted.
	Message string
}

// PodAdmitHandler is notified during pod admission.
type PodAdmitHandler interface {
	// Admit evaluates if a pod can be admitted.
	Admit(attrs *PodAdmitAttributes) PodAdmitResult
}

// PodAdmitTarget maintains a list of handlers to invoke.
type PodAdmitTarget interface {
	// AddPodAdmitHandler adds the specified handler.
	AddPodAdmitHandler(a PodAdmitHandler)
}

// PodSyncLoopHandler is invoked during each sync loop iteration.
type PodSyncLoopHandler interface {
	// ShouldSync returns true if the pod needs to be synced.
	// This operation must return immediately as its called for each pod.
	// The provided pod should never be modified.
	ShouldSync(pod *v1.Pod) bool
}

// PodSyncLoopTarget maintains a list of handlers to pod sync loop.
type PodSyncLoopTarget interface {
	// AddPodSyncLoopHandler adds the specified handler.
	AddPodSyncLoopHandler(a PodSyncLoopHandler)
}

// ShouldEvictResponse provides the result of a should evict request.
type ShouldEvictResponse struct {
	// if true, the pod should be evicted.
	Evict bool
	// a brief CamelCase reason why the pod should be evicted.
	Reason string
	// a brief message why the pod should be evicted.
	Message string
}

// PodSyncHandler is invoked during each sync pod operation.
type PodSyncHandler interface {
	// ShouldEvict is invoked during each sync pod operation to determine
	// if the pod should be evicted from the nodelet.  If so, the pod status
	// is updated to mark its phase as failed with the provided reason and message,
	// and the pod is immediately killed.
	// This operation must return immediately as its called for each sync pod.
	// The provided pod should never be modified.
	ShouldEvict(pod *v1.Pod) ShouldEvictResponse
}

// PodSyncTarget maintains a list of handlers to pod sync.
type PodSyncTarget interface {
	// AddPodSyncHandler adds the specified handler
	AddPodSyncHandler(a PodSyncHandler)
}

// PodLifecycleTarget groups a set of lifecycle interfaces for convenience.
type PodLifecycleTarget interface {
	PodAdmitTarget
	PodSyncLoopTarget
	PodSyncTarget
}

// PodAdmitHandlers maintains a list of handlers to pod admission.
type PodAdmitHandlers []PodAdmitHandler

// AddPodAdmitHandler adds the specified observer.
func (handlers *PodAdmitHandlers) AddPodAdmitHandler(a PodAdmitHandler) {
	*handlers = append(*handlers, a)
}

// PodSyncLoopHandlers maintains a list of handlers to pod sync loop.
type PodSyncLoopHandlers []PodSyncLoopHandler

// AddPodSyncLoopHandler adds the specified observer.
func (handlers *PodSyncLoopHandlers) AddPodSyncLoopHandler(a PodSyncLoopHandler) {
	*handlers = append(*handlers, a)
}

// PodSyncHandlers maintains a list of handlers to pod sync.
type PodSyncHandlers []PodSyncHandler

// AddPodSyncHandler adds the specified handler.
func (handlers *PodSyncHandlers) AddPodSyncHandler(a PodSyncHandler) {
	*handlers = append(*handlers, a)
}

// AssemblyAdmitAttributes is the context for a assembly admission decision.
// The member fields of this struct should never be mutated.
type AssemblyAdmitAttributes struct {
	// the assembly to evaluate for admission
	Assembly *v1.Assembly
	//Assembly *v1.Assembly
	// all assemblys bound to the nodelet excluding the assembly being evaluated
	OtherAssemblys []*v1.Assembly
}

// AssemblyAdmitResult provides the result of a assembly admission decision.
type AssemblyAdmitResult struct {
	// if true, the assembly should be admitted.
	Admit bool
	// a brief single-word reason why the assembly could not be admitted.
	Reason string
	// a brief message explaining why the assembly could not be admitted.
	Message string
}

// AssemblyAdmitHandler is notified during assembly admission.
type AssemblyAdmitHandler interface {
	// Admit evaluates if a assembly can be admitted.
	Admit(attrs *AssemblyAdmitAttributes) AssemblyAdmitResult
}

// AssemblyAdmitTarget maintains a list of handlers to invoke.
type AssemblyAdmitTarget interface {
	// AddAssemblyAdmitHandler adds the specified handler.
	AddAssemblyAdmitHandler(a AssemblyAdmitHandler)
}

// AssemblySyncLoopHandler is invoked during each sync loop iteration.
type AssemblySyncLoopHandler interface {
	// ShouldSync returns true if the assembly needs to be synced.
	// This operation must return immediately as its called for each assembly.
	// The provided assembly should never be modified.
	ShouldSync(assembly *v1.Assembly) bool
}

// AssemblySyncLoopTarget maintains a list of handlers to assembly sync loop.
type AssemblySyncLoopTarget interface {
	// AddAssemblySyncLoopHandler adds the specified handler.
	AddAssemblySyncLoopHandler(a AssemblySyncLoopHandler)
}

// AssemblySyncHandler is invoked during each sync assembly operation.
type AssemblySyncHandler interface {
	// ShouldEvict is invoked during each sync assembly operation to determine
	// if the assembly should be evicted from the nodelet.  If so, the assembly status
	// is updated to mark its phase as failed with the provided reason and message,
	// and the assembly is immediately killed.
	// This operation must return immediately as its called for each sync assembly.
	// The provided assembly should never be modified.
	ShouldEvict(assembly *v1.Assembly) ShouldEvictResponse
}

// AssemblySyncTarget maintains a list of handlers to assembly sync.
type AssemblySyncTarget interface {
	// AddAssemblySyncHandler adds the specified handler
	AddAssemblySyncHandler(a AssemblySyncHandler)
}

// AssemblyLifecycleTarget groups a set of lifecycle interfaces for convenience.
type AssemblyLifecycleTarget interface {
	AssemblyAdmitTarget
	AssemblySyncLoopTarget
	AssemblySyncTarget
}

// AssemblyAdmitHandlers maintains a list of handlers to assembly admission.
type AssemblyAdmitHandlers []AssemblyAdmitHandler

// AddAssemblyAdmitHandler adds the specified observer.
func (handlers *AssemblyAdmitHandlers) AddAssemblyAdmitHandler(a AssemblyAdmitHandler) {
	*handlers = append(*handlers, a)
}

// AssemblySyncLoopHandlers maintains a list of handlers to assembly sync loop.
type AssemblySyncLoopHandlers []AssemblySyncLoopHandler

// AddAssemblySyncLoopHandler adds the specified observer.
func (handlers *AssemblySyncLoopHandlers) AddAssemblySyncLoopHandler(a AssemblySyncLoopHandler) {
	*handlers = append(*handlers, a)
}

// AssemblySyncHandlers maintains a list of handlers to assembly sync.
type AssemblySyncHandlers []AssemblySyncHandler

// AddAssemblySyncHandler adds the specified handler.
func (handlers *AssemblySyncHandlers) AddAssemblySyncHandler(a AssemblySyncHandler) {
	*handlers = append(*handlers, a)
}

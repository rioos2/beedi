/* Copyright (c) 2017 RioCorp Inc. */

package manager

import (
  utilversion "gitlab.com/rioos/beedi/pkg/util/version"
	// "k8s.io/client-go/util/flowcontrol"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
  "k8s.io/api/core/v1"
  "k8s.io/apimachinery/pkg/types"
  "io"
  "fmt"
)

var ErrNotYetImplemented error = fmt.Errorf("virtlet manager not implemented this method")
	// Type returns the type of the container runtime.
	func (v *runtimeManager) Type() string {
    return ""
  }

	// Version returns the version information of the container runtime.
		func (v *runtimeManager) Version() (rioruntime.Version, error) {
      ver := &utilversion.Version{}
      return ver, ErrNotYetImplemented
    }


  // APIVersion returns the cached API version information of the container
	// runtime. Implementation is expected to update this cache periodically.
	// This may be different from the runtime engine's version.
	// TODO(random-liu): We should fold this into Version()

  func (v *runtimeManager) APIVersion() (rioruntime.Version, error) {
  	return &utilversion.Version{}, ErrNotYetImplemented
  }

	// Status returns the status of the runtime. An error is returned if the Status
	// function itself fails, nil otherwise.
	  func (v *runtimeManager) Status() (*rioruntime.RuntimeStatus, error) {
      return &rioruntime.RuntimeStatus{}, ErrNotYetImplemented
    }
	// GetPods returns a list of containers grouped by pods. The boolean parameter
	// specifies whether the runtime returns all containers including those already
	// exited and dead containers (used for garbage collection).
	func (v *runtimeManager) GetPods(all bool) ([]*rioruntime.Pod, error) {
    p := []*rioruntime.Pod{}
    return p, ErrNotYetImplemented
  }
	// GarbageCollect removes dead containers using the specified container gc policy
	// If allSourcesReady is not true, it means that nodelet doesn't have the
	// complete list of pods from all avialble sources (e.g., apiserver, http,
	// file). In this case, garbage collector should refrain itself from aggressive
	// behavior such as removing all containers of unrecognized pods (yet).
	// If evictNonDeletedPods is set to true, containers and sandboxes belonging to pods
	// that are terminated, but not deleted will be evicted.  Otherwise, only deleted pods will be GC'd.
	// TODO: Revisit this method and make it cleaner.
	func (v *runtimeManager) GarbageCollect(gcPolicy rioruntime.ContainerGCPolicy, allSourcesReady bool, evictNonDeletedPods bool) error {
    return ErrNotYetImplemented
  }
	// // Syncs the running pod into the desired pod.
	// func (v *runtimeManager) SyncPod(pod *v1.Pod, podStatus *rioruntime.PodStatus, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) rioruntime.PodSyncResult {
  //     return rioruntime.PodSyncResult{}
  // }

	// KillPod kills all the containers of a pod. Pod may be nil, running pod must not be.
	// TODO(random-liu): Return PodSyncResult in KillPod.
	// gracePeriodOverride if specified allows the caller to override the pod default grace period.
	// only hard kill paths are allowed to specify a gracePeriodOverride in the nodelet in order to not corrupt user data.
	// it is useful when doing SIGKILL for hard eviction scenarios, or max grace period during soft eviction scenarios.
	func (v *runtimeManager) 	KillPod(pod *v1.Pod, runningPod rioruntime.Pod, gracePeriodOverride *int64) error {
    return ErrNotYetImplemented
  }
	// GetPodStatus retrieves the status of the pod, including the
	// information of all containers in the pod that are visble in Runtime.
	func (v *runtimeManager) 	GetPodStatus(uid types.UID, name, namespace string) (*rioruntime.PodStatus, error) {
    return &rioruntime.PodStatus{}, ErrNotYetImplemented
  }
	// Returns the filesystem path of the pod's network namespace; if the
	// runtime does not handle namespace creation itself, or cannot return
	// the network namespace path, it should return an error.
	// TODO: Change ContainerID to a Pod ID since the namespace is shared
	// by all containers in the pod.
	func (v *runtimeManager) 	GetNetNS(containerID rioruntime.ContainerID) (string, error) {
    return "", ErrNotYetImplemented
  }
	// Returns the container ID that represents the Pod, as passed to network
	// plugins. For example, if the runtime uses an infra container, returns
	// the infra container's ContainerID.
	// TODO: Change ContainerID to a Pod ID, see GetNetNS()
	func (v *runtimeManager) 	GetPodContainerID(*rioruntime.Pod) (rioruntime.ContainerID, error) {
    return rioruntime.ContainerID{}, ErrNotYetImplemented
  }
	// TODO(vmarmol): Unify pod and containerID args.
	// GetContainerLogs returns logs of a specific container. By
	// default, it returns a snapshot of the container log. Set 'follow' to true to
	// stream the log. Set 'follow' to false and specify the number of lines (e.g.
	// "100" or "all") to tail the log.
	func (v *runtimeManager) 	GetContainerLogs(pod *v1.Pod, containerID rioruntime.ContainerID, logOptions *v1.PodLogOptions, stdout, stderr io.Writer) (err error) {
    return
  }
	// Delete a container. If the container is still running, an error is returned.
	func (v *runtimeManager) 	DeleteContainer(containerID rioruntime.ContainerID) error {
    return ErrNotYetImplemented
  }

	// UpdatePodCIDR sends a new podCIDR to the runtime.
	// This method just proxies a new runtimeConfig with the updated
	// CIDR value down to the runtime shim.
	func (v *runtimeManager) 	UpdatePodCIDR(podCIDR string) error {
    return ErrNotYetImplemented
  }

  // ImageService provides methods to image-related methods.
	// ImageService

  // PullImage pulls an image from the network to local storage using the supplied
  // secrets if necessary. It returns a reference (digest or ID) to the pulled image.
  func (v *runtimeManager) 	PullImage(image rioruntime.ImageSpec, pullSecrets []v1.Secret) (string, error) {
    return "", ErrNotYetImplemented
  }
  // GetImageRef gets the reference (digest or ID) of the image which has already been in
  // the local storage. It returns ("", nil) if the image isn't in the local storage.
	func (v *runtimeManager) 	GetImageRef(image rioruntime.ImageSpec) (string, error) {
    return "", ErrNotYetImplemented
  }
  // Gets all images currently on the machine.
	func (v *runtimeManager) ListImages() ([]rioruntime.Image, error) {
    imgs  := []rioruntime.Image{}
    return imgs, ErrNotYetImplemented
  }
  // Removes the specified image.
	func (v *runtimeManager) RemoveImage(image rioruntime.ImageSpec) error {
    return ErrNotYetImplemented
  }
  // Returns Image statistics.
	func (v *runtimeManager) ImageStats() (*rioruntime.ImageStats, error) {
    return &rioruntime.ImageStats{}, ErrNotYetImplemented
  }

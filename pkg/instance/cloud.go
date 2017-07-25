/*
Copyright 2014 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package instance

import (
	"time"

	// "k8s.io/api/core/v1"
	// "k8s.io/apimachinery/pkg/api/resource"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/types"
)

// Instance represents a image used by vms or containers on a node. All method
// implementations of methods in the instance interface must be idempotent.
type Instance interface {
	// GetPath returns the image to which the instance should be deployed for the
	// assembly.
	// GetPath() string

	// // MetricsProvider embeds methods for exposing metrics (e.g.
	// // used, available space).
	// MetricsProvider
}

// Attributes represents the attributes of this mounter.
type Attributes struct {
	ReadOnly        bool
	Managed         bool
	SupportsSELinux bool
}

// Deleter removes the resource from the underlying storage provider. Calls
// to this method should block until the deletion is complete. Any error
// returned indicates the volume has failed to be reclaimed. A nil return
// indicates success.
type Deleter interface {
	// This method should block until completion.
	// deletedVolumeInUseError returned from this function will not be reported
	// as error and it will be sent as "Info" event to the PV being deleted. The
	// volume controller will retry deleting the volume in the next periodic
	// sync. This can be used to postpone deletion of a volume that is being
	// detached from a node. Deletion of such volume would fail anyway and such
	// error would confuse users.
	Delete() error
}

// Attacher can attach a volume to a node.
type Deployer interface {
	Instance
	// Attaches the volume specified by the given spec to the node with the given Name.
	// On success, returns the device path where the device was attached on the
	// node.
	Deploy(spec *Spec, nodeName types.NodeName) (string, error)

	// VolumesAreAttached checks whether the list of volumes still attached to the specified
	// node. It returns a map which maps from the volume spec to the checking result.
	// If an error is occurred during checking, the error will be returned
	InstancesAreDeployed(specs []*Spec, nodeName types.NodeName) (map[*Spec]bool, error)

	// WaitForAttach blocks until the device is attached to this
	// node. If it successfully attaches, the path to the device
	// is returned. Otherwise, if the device does not attach after
	// the given timeout period, an error will be returned.
	WaitForDeploy(spec *Spec, devicePath string, timeout time.Duration) (string, error)

	// GetDeviceMountPath returns a path where the device should
	// be mounted after it is attached. This is a global mount
	// point which should be bind mounted for individual volumes.
	// GetDeviceResources(spec *Spec) (string, error)

	// MountDevice mounts the disk to a global path which
	// individual pods can then bind mount
	//AllocatResources(spec *Spec, devicePath string, deviceMountPath string) error
}

// type BulkVolumeVerifier interface {
// 	// BulkVerifyVolumes checks whether the list of volumes still attached to the
// 	// the clusters in the node. It returns a map which maps from the volume spec to the checking result.
// 	// If an error occurs during check - error should be returned and volume on nodes
// 	// should be assumed as still attached.
// 	BulkVerifyVolumes(volumesByNode map[types.NodeName][]*Spec) (map[types.NodeName]map[*Spec]bool, error)
// }

// Detacher can detach a volume from a node.
type Destroyer interface {
	// Detach the given device from the node with the given Name.
	Destroy(deviceName string, nodeName types.NodeName) error
}

// // NewDeletedVolumeInUseError returns a new instance of DeletedVolumeInUseError
// // error.
// func NewDeletedVolumeInUseError(message string) error {
// 	return deletedVolumeInUseError(message)
// }

// type deletedVolumeInUseError string
//
// var _ error = deletedVolumeInUseError("")
//
// // IsDeletedVolumeInUse returns true if an error returned from Delete() is
// // deletedVolumeInUseError
// func IsDeletedVolumeInUse(err error) bool {
// 	switch err.(type) {
// 	case deletedVolumeInUseError:
// 		return true
// 	default:
// 		return false
// 	}
// }
//
// func (err deletedVolumeInUseError) Error() string {
// 	return string(err)
// }

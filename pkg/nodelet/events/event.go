// Copyright (c) 2018 Rio Advancement Inc.

package events

import (
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

const (
	// Container event reason list
	ContainerCreate         = "ContainerCreate"
	ContainerStarted        = "ContainerStart"
	ContainerRunning        = "ContainerRunning"
	FailedToCreateContainer = "ContainerCreateFailed"
	FailedToStartContainer  = "ContainerStartFailed"
	KillingContainer        = "ContainerDeleted"
	PreemptContainer        = "Preempting"
	BackOffStartContainer   = "BackOff"
	ExceededGracePeriod     = "ExceededGracePeriod"

	// audits event reason list

	// Scheduled event reason list
	FailedScheduling = "FailedScheduling"
	Scheduled        = "Scheduled"

	// Nodelet event reason list
	NewJobReceived          = "NewJobReceived"
	AddNewNetwork           = "AddNewNetwork"
	MachineCreating         = "DigitalCloudCreate"
	MachineCreated          = "DigitalCloudCreated"
	MachineFailed           = "DigitalCloudFailed"
	PullingImage            = "PullingImage"
	SourceImageCloning      = "CloningImage"
	PulledImage             = "PulledImage"
	FailedToPullImage       = "Failed"
	FailedToInspectImage    = "InspectFailed"
	ErrImageNeverPullPolicy = "ErrImageNeverPull"
	BackOffPullImage        = "BackOffPullImage"

	// nodelet event reason list
	NodeReady                            = "NodeAddedToCluster"
	NodeNotReady                         = "NodeNotReady"
	NodeSchedulable                      = "NodeSchedulable"
	NodeNotSchedulable                   = "NodeNotSchedulable"
	StartingNodelet                      = "Starting"
	NodeletSetupFailed                   = "NodeletSetupFailed"
	NodeRebooted                         = "Rebooted"
	NodeHasSufficientMemory              = "NodeHasSufficientMemory"
	NodeHasDiskPressure                  = "NodeHasDiskPressure"
	NodeHasNoDiskPressure                = "NodeHasNoDiskPressure"
	NodeOutOfDisk                        = "NodeOutOfDisk"
	NodeHasSufficientDisk                = "NodeHasSufficientDisk"
	FailedAttachVolume                   = "FailedAttachVolume"
	FailedDetachVolume                   = "FailedDetachVolume"
	FailedMountVolume                    = "FailedMount"
	FailedUnMountVolume                  = "FailedUnMount"
	SuccessfulDetachVolume               = "SuccessfulDetachVolume"
	SuccessfulMountVolume                = "SuccessfulMountVolume"
	SuccessfulUnMountVolume              = "SuccessfulUnMountVolume"
	HostPortConflict                     = "HostPortConflict"
	NodeSelectorMismatching              = "NodeSelectorMismatching"
	InsufficientFreeCPU                  = "InsufficientFreeCPU"
	InsufficientFreeMemory               = "InsufficientFreeMemory"
	OutOfDisk                            = "OutOfDisk"
	HostNetworkNotSupported              = "HostNetworkNotSupported"
	UndefinedShaper                      = "NilShaper"
	ContainerGCFailed                    = "ContainerGCFailed"
	ImageGCFailed                        = "ImageGCFailed"
	FailedNodeAllocatableEnforcement     = "FailedNodeAllocatableEnforcement"
	SuccessfulNodeAllocatableEnforcement = "NodeAllocatableEnforced"
	UnsupportedMountOption               = "UnsupportedMountOption"
	UsedDefaultImageSize                 = "UsedDefaultImageSize"

	StorageAddToCluster      = "StorageAddToCluster"
	StorageRemoveFromCluster = "StorageRemoveFromCluster"

	FailedDeployInstance = "FailedDeploy"
	// Image manager event reason list
	InvalidDiskCapacity = "InvalidDiskCapacity"
	FreeDiskSpaceFailed = "FreeDiskSpaceFailed"

	// Probe event reason list
	ContainerUnhealthy = "Unhealthy"

	// Pod worker event reason list
	FailedSync = "FailedSync"

	// Config event reason list
	FailedValidation = "FailedValidation"

	// Lifecycle hooks
	FailedPostStartHook   = "FailedPostStartHook"
	FailedPreStopHook     = "FailedPreStopHook"
	UnfinishedPreStopHook = "UnfinishedPreStopHook"
)

// ToObjectReference takes an old style object reference and converts it to a client-go one
func ToObjectReference(ref *corev1.ObjectReference) *corev1.ObjectReference {
	if ref == nil {
		return nil
	}
	return &corev1.ObjectReference{
		Kind:            ref.Kind,
		Namespace:       ref.Namespace,
		Name:            ref.Name,
		UID:             ref.UID,
		APIVersion:      ref.APIVersion,
		ResourceVersion: ref.ResourceVersion,
		FieldPath:       ref.FieldPath,
	}
}

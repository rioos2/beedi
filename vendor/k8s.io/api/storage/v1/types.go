// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient=true
// +nonNamespaced=true

// Storage describes the parameters for a class of storage for
// which PersistentVolumes can be dynamically provisioned.
//
// Storages are non-namespaced; the name of the storage class
// according to etcd is in ObjectMeta.Name.
type Storage struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard object's metadata.
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ObjectMeta `json:"object_meta" protobuf:"bytes,1,opt,name=metadata"`

	// Provisioner indicates the type of the provisioner.
	Provisioner string `json:"provisioner" protobuf:"bytes,2,opt,name=provisioner"`

	// Parameters holds the parameters for the provisioner that should
	// create volumes of this storage class.
	// +optional
	Parameters map[string]string `json:"parameters,omitempty" protobuf:"bytes,3,rep,name=parameters"`

	Id string `json:"id"`

	HostIP string `json:"host_ip"`

	StorageType StorageType `json:"storage_type"`

	Name string `json:"name"`

	Status StorageStatus `json:"status"`

}

type StorageStatus struct {
	HealthStatus string `json:"health_status"`
	Message string `json:"message"`
	Reason  string `json:"reason"`
}

type StorageType string

var (
	StorageISCSI StorageType = "iscsi"

	StorageNFS StorageType = "nfs"

	StorageCephRBD StorageType = "rbd"
)

func (s StorageType) String() string {
  switch s {
  case StorageISCSI:
		return "riocorp.io/iscsi"
	case StorageNFS:
		return "riocorp.io/nfs"
	case StorageCephRBD:
		return "riocorp.io/rbd"
	default:
	  return string(s)
  }
}

type StorageConditionType string

// These are valid conditions of pod.
const (
	// StorageScheduled represents status of the scheduling process for this pod.
	StorageScheduled StorageConditionType = "StorageScheduled"
	// PodReady means the pod is able to service requests and should be added to the
	// load balancing pools of all matching services.
	StorageReady StorageConditionType = "Ready"
	// PodInitialized means that all init containers in the pod have started successfully.
	StorageInitialized StorageConditionType = "Initialized"
	// PodReasonUnschedulable reason in PodScheduled PodCondition means that the scheduler
	// can't schedule the pod right now, for example due to insufficient resources in the cluster.
	StorageReasonUnschedulable = "Unschedulable"
)

// StorageList is a collection of storage classes.
type StorageList struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard list metadata
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ListMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`

	// Items is the list of Storages
	Items []Storage `json:"items" protobuf:"bytes,2,rep,name=items"`
}

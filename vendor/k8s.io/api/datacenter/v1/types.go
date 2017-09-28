// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient=true
// +nonNamespaced=true

// Datacenter describes the parameters for a class of datacenter for
// which PersistentVolumes can be dynamically provisioned.
//
// Datacenters are non-namespaced; the name of the datacenter class
// according to etcd is in ObjectMeta.Name.
type Datacenter struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard object's metadata.
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ObjectMeta `json:"object_meta" protobuf:"bytes,1,opt,name=metadata"`

	// Parameters holds the parameters for the provisioner that should
	// create volumes of this datacenter class.
	// +optional
	Parameters map[string]string `json:"parameters,omitempty" protobuf:"bytes,3,rep,name=parameters"`

	Id string `json:"id"`

	HostIP string `json:"host_ip"`

	DatacenterType DatacenterType `json:"datacenter_type"`

	Name string `json:"name"`

	Status DatacenterStatus `json:"status"`

}

type DatacenterStatus struct {
	HealthStatus string `json:"health_status"`
	Message string `json:"message"`
	Reason  string `json:"reason"`
}

type DatacenterType string

var (
	DatacenterISCSI DatacenterType = "iscsi"

	DatacenterNFS DatacenterType = "nfs"

	DatacenterCephRBD DatacenterType = "rbd"
)


type DatacenterConditionType string

// These are valid conditions of pod.
const (
	// DatacenterScheduled represents status of the scheduling process for this pod.
	DatacenterScheduled DatacenterConditionType = "DatacenterScheduled"
	// PodReady means the pod is able to service requests and should be added to the
	// load balancing pools of all matching services.
	DatacenterReady DatacenterConditionType = "Ready"
	// PodInitialized means that all init containers in the pod have started successfully.
	DatacenterInitialized DatacenterConditionType = "Initialized"
	// PodReasonUnschedulable reason in PodScheduled PodCondition means that the scheduler
	// can't schedule the pod right now, for example due to insufficient resources in the cluster.
	DatacenterReasonUnschedulable = "Unschedulable"
)

// DatacenterList is a collection of datacenter classes.
type DatacenterList struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard list metadata
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ListMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`

	// Items is the list of Datacenters
	Items []Datacenter `json:"items" protobuf:"bytes,2,rep,name=items"`
}

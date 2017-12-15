// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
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

	Id string `json:"id"`

	Nodes []string `json:"nodes"`

	Networks []string `json:"networks"`

	Storage string `json:"storage"`

	HostIP string `json:"host_ip"`

	DatacenterType DatacenterType `json:"datacenter_type"`

	AdvancedSettings map[string]string `json:"advanced_settings"`

	Name string `json:"name"`

	Flag string `json:"flag"`

	Currency string `json:"currency"`

	Enabled bool `json:"enabled"`

	Status DatacenterStatus `json:"status"`
}

type DatacenterStatus struct {
	Phase      string                `json:"phase"`
	Message    string                `json:"message"`
	Reason     string                `json:"reason"`
	Conditions []DatacenterCondition `json:"conditions"`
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

	StorageAccessReady DatacenterConditionType = "StorageAccessReady"
	// PodReady means the pod is able to service requests and should be added to the
	// load balancing pools of all matching services.
	DatacenterReady DatacenterConditionType = "Ready"
	// PodInitialized means that all init containers in the pod have started successfully.
	DatacenterInitialized DatacenterConditionType = "Initialized"
	// PodReasonUnschedulable reason in PodScheduled PodCondition means that the scheduler
	// can't schedule the pod right now, for example due to insufficient resources in the cluster.
	DatacenterReasonUnschedulable = "Unschedulable"
)

type DatacenterCondition struct {
	ConditionType DatacenterConditionType `json:"condition_type"`

	Status ConditionStatus `json:"status"`
	/*MEGAM*/
	// +optional
	//LastProbeTime metav1.Time
	LastProbeTime string `json:"last_probe_time"`
	// +optional
	//LastTransitionTime metav1.Time
	LastTransitionTime string `json:"last_transition_time"`

	LastUpdateTime string `json:"last_update_time"`
	
	// +optional
	Reason string `json:"reason"`
	// +optional
	Message string `json:"message"`
}

// The below types are used by rio_client and api_server.

type ConditionStatus string

// These are valid condition statuses. "ConditionTrue" means a resource is in the condition;
// "ConditionFalse" means a resource is not in the condition; "ConditionUnknown" means rioos
// can't decide if a resource is in the condition or not. In the future, we could add other
// intermediate conditions, e.g. ConditionDegraded.
const (
	ConditionTrue    ConditionStatus = "True"
	ConditionFalse   ConditionStatus = "False"
	ConditionUnknown ConditionStatus = "Unknown"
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

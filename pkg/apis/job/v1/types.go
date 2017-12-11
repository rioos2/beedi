/*Copyright 2017 The Rioos Authors.*/

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// +genclient=true
// +nonNamespaced=true

// Network describes the parameters for a class of datacenter for
// which PersistentVolumes can be dynamically provisioned.
//
// Networks are non-namespaced; the name of the datacenter class
// according to etcd is in ObjectMeta.Name.
type Job struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard object's metadata.
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ObjectMeta `json:"object_meta" protobuf:"bytes,1,opt,name=metadata"`

	Id string `json:"id"`

	Spec *Spec `json:"spec"`

	Status *JobStatus `json:"status"`

	CreatedAt string `json:"created_at"`
}

type JobGroupType string

const (
	//
	AssemblyJob JobGroupType = "assembly"
	ServiceJob  JobGroupType = "service"
	BackupJob   JobGroupType = "backup"
	SnapshotJob JobGroupType = "snapshot"
	UnknownJobs JobGroupType = "unknown"
)

type ActionType string

const (
<<<<<<< HEAD
	ActionDeploy    ActionType = "deploy"
	// deletes the running vm/continer and updates status
	ActionDelete    ActionType = "delete"
	// deletes the running vm/continer and removes record from db
	ActionRemove    ActionType = "remove"
	ActionCreate    ActionType = "create"
	ActionStop      ActionType = "stop"
	ActionForceStop ActionType = "forcestop"
	ActionStart     ActionType = "start"
	ActionRestart   ActionType = "restart"
	ReleaseCompute  ActionType = "release_compute"
=======
	ActionDeploy         ActionType = "deploy"
	ActionDelete         ActionType = "delete"
	ActionCreate         ActionType = "create"
	ActionStop           ActionType = "stop"
	ActionForceStop      ActionType = "forcestop"
	ActionStart          ActionType = "start"
	ActionRestart        ActionType = "restart"
	ActionReleaseCompute ActionType = "releasecompute"
>>>>>>> origin/master
)

type Spec struct {
	Group     JobGroupType      `json:"group"`
	Action    ActionType        `json:"action"`
	NodeID    string            `json:"node_id"`
	TargetRef string            `json:"target_ref"`
	Selector  map[string]string `json:"selector"`
}

type JobPhase string

const (
	JobInitialized  JobPhase = "initialized"
	JobInitializing JobPhase = "initializing"
	JobPending      JobPhase = "Pending"
	// ServiceCreate
)

type JobStatus struct {
	Phase      JobPhase       `json:"phase"`
	Message    string         `json:"message"`
	Reason     string         `json:"reason"`
	Conditions []JobCondition `json:"conditions"`
}

type JobConditionType string

// These are valid conditions of pod.
const (
	// NetworkScheduled represents status of the scheduling process for this pod.
	JobScheduled JobConditionType = "NetworkScheduled"
	// PodReady means the pod is able to service requests and should be added to the
	// load balancing pools of all matching services.
	JobReady JobConditionType = "Ready"
)

type JobCondition struct {
	Type JobConditionType `json:"condition_type"`

	Status ConditionStatus `json:"status"`
	/*MEGAM*/
	// +optional
	//LastProbeTime metav1.Time
	LastProbeTime string `json:"last_probe_time"`
	// +optional
	//LastTransitionTime metav1.Time
	LastTransitionTime string `json:"last_transition_time"`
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

// NetworkList is a collection of datacenter classes.
type JobList struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard list metadata
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ListMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`

	// Items is the list of Networks
	Items []Job `json:"items" protobuf:"bytes,2,rep,name=items"`
}

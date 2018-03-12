/* Copyright (c) 2018 Rio Advancement Inc. */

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
	PlanJob     JobGroupType = "planfactory"
	BuildJob    JobGroupType = "build"
	UnknownJobs JobGroupType = "unknown"
)

// Nodelet job config update jobs to channel based on this list
// we can able to add groups at runtime
var SupportedGroups []JobGroupType = []JobGroupType{AssemblyJob, ServiceJob, BackupJob, SnapshotJob, PlanJob, BuildJob}

type ActionType string

const (
	// deploy new vm/continer action
	ActionDeploy ActionType = "deploy"
	// deletes the running vm/continer and updates status
	ActionDelete ActionType = "delete"
	// deletes the running vm/continer and removes record from db
	ActionRemove         ActionType = "remove"
	ActionCreate         ActionType = "create"
	ActionStop           ActionType = "stop"
	ActionForceStop      ActionType = "forcestop"
	ActionStart          ActionType = "start"
	ActionRestart        ActionType = "restart"
	ActionReleaseCompute ActionType = "release_compute"
	ActionScaleUp        ActionType = "scale_up"
	ActionScaleDown      ActionType = "scale_down"
)

type Spec struct {
	Group    JobGroupType      `json:"group"`
	Action   ActionType        `json:"action"`
	NodeID   string            `json:"node_id"`
	Selector map[string]string `json:"selector"`
}

type JobPhase string

const (
	JobInitialized  JobPhase = "initialized"
	JobInitializing JobPhase = "initializing"
	JobDone         JobPhase = "done"
	JobFailed       JobPhase = "failed"
	JobPending      JobPhase = "pending"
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

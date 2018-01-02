/*
Copyright 2017 The Rioos Authors.
*/

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type PlanFactory struct {
	metav1.TypeMeta `json:"type_meta"`

	metav1.ObjectMeta `json:"object_meta"`

	Id string `json:"id"`

	Category string `json:"category"`

	Version string `json:"version"`

	Description string `json:"description"`

	Icon string `json:"icon"`

	Characteristics map[string]string `json:"characteristics"`

	Ports []Port `json:"ports"`

	Environments map[string]Environment `json:"envs"`

	Lifecycle *Lifecycle `json:"lifecycle"`

	Status *PlanStatus
}

type PlanFactoryList struct {
	metav1.TypeMeta `json:"type_meta,inline"`

	metav1.ListMeta `json:"metadata,omitempty"`

	Items []PlanFactory `json:"items"`
}

type PlanPhase string

const (
	PlanSyncPending PlanPhase = "SyncPending"

	PlanSyncInitializing PlanPhase = "SyncInitializing"

	PlanSyncInProgress PlanPhase = "SyncInProgress"

	PlanReady PlanPhase = "Ready"
)

type PlanConditionType string

const (
	PlanDownloadFinish PlanConditionType = "DownloadComplete"

	PlanRegistryPush PlanConditionType = "RegistryPush"
)

type PlanStatus struct {
	Phase      PlanPhase       `json:"phase"`
	Message    string          `json:"message"`
	Reason     string          `json:"reason"`
	Conditions []PlanCondition `json:"conditions"`
}

type PlanCondition struct {
	Type PlanConditionType `json:"condition_type"`

	Status ConditionStatus `json:"status"`
	// +optional
	LastProbeTime string `json:"last_probe_time"`
	// +optional
	LastTransitionTime string `json:"last_transition_time"`
	// +optional
	LastUpdateTime string `json:"last_update_time"`
	// +optional
	Reason string `json:"reason"`
	// +optional
	Message string `json:"message"`
}

type Port struct {
	// Number of port to expose on the host.
	// If specified, this must be a valid port number, 0 < x < 65536.
	// If HostNetwork is specified, this must match ContainerPort.
	// Most containers do not need this.
	// +optional
	HostPort int32 `json:"hostPort,omitempty" protobuf:"varint,2,opt,name=hostPort"`
	// Number of port to expose on the pod's IP address.
	// This must be a valid port number, 0 < x < 65536.
	ContainerPort int32 `json:"containerPort" protobuf:"varint,3,opt,name=containerPort"`
	// Protocol for port. Must be UDP or TCP.
	// Defaults to "TCP".
	// +optional
	Protocol Protocol `json:"protocol,omitempty" protobuf:"bytes,4,opt,name=protocol,casttype=Protocol"`
	// What host IP to bind the external port to.
	// +optional
	HostIP string `json:"hostIP,omitempty" protobuf:"bytes,5,opt,name=hostIP"`
}

func (p *PlanFactory) Match(key string) string {
	if len(p.Characteristics[key]) > 0 {
		return p.Characteristics[key]
	}
	return ""
}

func (a *PlanFactory) NewObject() metav1.ObjectMeta {
	obj := &metav1.ObjectMeta{
		Namespace:   a.Namespace,
		UserId:      a.UserId,
		Labels:      a.Labels,
		ClusterName: a.ClusterName,
	}
	obj.Initializers = &metav1.Initializers{}
	obj.Finalizers = []string{}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion: "v1",
			Kind:       "PlanFactory",
			UID:        a.Id,
			Name:       a.Name,
		},
	})
	return *obj
}

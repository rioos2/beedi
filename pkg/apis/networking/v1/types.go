// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// +genclient=true
// +nonNamespaced=true

// Network describes the parameters for a class of datacenter for
// which PersistentVolumes can be dynamically provisioned.
//
// Networks are non-namespaced; the name of the datacenter class
// according to etcd is in ObjectMeta.Name.
type Network struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard object's metadata.
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ObjectMeta `json:"object_meta" protobuf:"bytes,1,opt,name=metadata"`

	Id string `json:"id"`

	Name string `json:"name"`

	NetworkType string `json:"network_type"`

	SubnetIP string `json:"subnet_ip"`

	DNS string `json:"network_dns"`

	Netmask string `json:"netmask"`

	Gateway string `json:"gateway"`
	// host_ip which applicable bridge for this network {"192.168.2.0":"riopri"}
	BridgeHostsMap map[string]string `json:"bridge_hosts"`

	UsedBits []int `json:"used_bits"`

	Status NetworkStatus `json:"status"`
}

type NetworkStatus struct {
	Phase      string             `json:"phase"`
	Message    string             `json:"message"`
	Reason     string             `json:"reason"`
	Conditions []NetworkCondition `json:"conditions"`
}

const (
	NetworkPublicIPv4 = "public_ipv4"

	NetworkPublicIPv6 = "public_ipv6"

	NetworkPrivateIPv4 = "private_ipv4"

	NetworkPrivateIPv6 = "private_ipv6"
)

var (
	NetworkAllTypes = []string{NetworkPublicIPv4, NetworkPublicIPv6, NetworkPrivateIPv4, NetworkPrivateIPv6}

	NetworkPrivateTypes = []string{NetworkPrivateIPv4, NetworkPrivateIPv6}

	NetworkPublicTypes = []string{NetworkPublicIPv4, NetworkPublicIPv6}

	NetworkIP4Types = []string{NetworkPrivateIPv4, NetworkPublicIPv4}

	NetworkIP6Types = []string{NetworkPrivateIPv6, NetworkPublicIPv6}
)

type NetworkConditionType string

// These are valid conditions of pod.
const (
	DefaultTimeToLease = 86400
	IP4Version         = "v4"
	IP6Version         = "v6"
	IP4type            = "A"
	IP6type            = "AAAA"

	// NetworkScheduled represents status of the scheduling process for this pod.
	NetworkScheduled NetworkConditionType = "NetworkScheduled"
	// PodReady means the pod is able to service requests and should be added to the
	// load balancing pools of all matching services.
	NetworkReady NetworkConditionType = "Ready"
	// PodInitialized means that all init containers in the pod have started successfully.
	NetworkInitialized NetworkConditionType = "Initialized"
	// PodReasonUnschedulable reason in PodScheduled PodCondition means that the scheduler
	// can't schedule the pod right now, for example due to insufficient resources in the cluster.
	NetworkReasonUnschedulable = "Unschedulable"
	DockerNetworkBridgeName    = "com.docker.network.bridge.name"
)

type NetworkCondition struct {
	Type NetworkConditionType `json:"condition_type"`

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
type NetworkList struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard list metadata
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ListMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`

	// Items is the list of Networks
	Items []Network `json:"items" protobuf:"bytes,2,rep,name=items"`
}

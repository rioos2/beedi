// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

const (
	RioosCephUsername = "rioos_sh_ceph_user"
	RioosHostname     = "rioos_sh_hostname"
)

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

	Type StorageType `json:"storage_type"`

	StorageInfo *StorageSettings `json:"storage_info"`

	NodeInfo NodeSystemInfo `json:"node_info"`

	Name string `json:"name"`

	Status *Status `json:"status"`
}

// NodeSystemInfo is a set of ids/uuids to uniquely identify the node.
type NodeSystemInfo struct {
	// MachineID reported by the node. For unique machine identification
	// in the cluster this field is preferred. Learn more from man(5)
	// machine-id: http://man7.org/linux/man-pages/man5/machine-id.5.html
	MachineID string `json:"machine_id" protobuf:"bytes,1,opt,name=machineID"`
	// SystemUUID reported by the node. For unique machine identification
	// MachineID is preferred. This field is specific to Red Hat hosts
	// https://access.redhat.com/documentation/en-US/Red_Hat_Subscription_Management/1/html/RHSM/getting-system-uuid.html
	SystemUUID string `json:"system_uuid" protobuf:"bytes,2,opt,name=systemUUID"`
	// Boot ID reported by the node.
	BootID string `json:"boot_id" protobuf:"bytes,3,opt,name=bootID"`
	// Kernel Version reported by the node from 'uname -r' (e.g. 3.16.0-0.bpo.4-amd64).
	KernelVersion string `json:"kernel_version" protobuf:"bytes,4,opt,name=kernelVersion"`
	// OS Image reported by the node from /etc/os-release (e.g. Debian GNU/Linux 7 (wheezy)).
	OSImage string `json:"os_image" protobuf:"bytes,5,opt,name=osImage"`
	// Nodelet Version reported by the node.
	StorletVersion string `json:"storlet_version" protobuf:"bytes,7,opt,name=nodeletVersion"`
	// The Operating System reported by the node
	OperatingSystem string `json:"operating_system" protobuf:"bytes,9,opt,name=operatingSystem"`
	// The Architecture reported by the node
	Architecture string `json:"architecture" protobuf:"bytes,10,opt,name=architecture"`
}

type StorageType string

const (
	ISCSI       = "rioos_sh/iscsi"
	NFS         = "rioos_sh/nfs"
	RBD         = "rioos_sh/rbd"
	LOCAL       = "rioos_sh/local"
	OpenIO      = "rioos_sh/open-io"
	NexentaEdge = "rioos_sh/nexenta-edge"
	CephFS      = "rioos_sh/cephfs"
	CEPHOSD     = "rioos_sh/ceph-osd"

	DefaultLocalPath  = "/var/lib/rioos/storages/local"
	DefaultNfsPath    = "/var/lib/rioos/storages/nfs"
	DefaultRbdPath    = "/var/lib/rioos/storages/rbd"
	DefaultIscsiPath  = "/var/lib/rioos/storages/iscsi"
	DefaultOpenIOPath = "/var/lib/rioos/storages/open-io"
	DefaultPoolDir    = "default"
	DefaultHost       = "localhost"

	ImagePathSuffix   = "/machlet/images/"
	VmPathSuffix      = "/machlet/vms/"
	DefaultDiskPrefix = "disk-"

	RioOSCephClusterUUID = "rioos_sh_ceph_cluster_uuid"

	// Ceph Storage arguments
	RioosCephPoolName    = "rioos_sh_ceph_pool_name"
	RioosCephMonitorIP   = "rioos_sh_ceph_monitor_ip"
	RioosCephMonitorPort = "rioos_sh_ceph_monitor_port"
	RioosCephUser        = "rioos_sh_ceph_user"
	RioosCephSecretKey   = "ceph_client_admin_keyring"
	RioosCephAdminSecret = "rioos_sh_ceph_admin_secret_id"
)

var SupportedStorages []string = []string{NFS, LOCAL, RBD, CephFS}

var (
	StorageISCSI StorageType = ISCSI

	StorageNFS StorageType = NFS

	StorageCephRBD StorageType = RBD

	StorageCephOSD StorageType = CEPHOSD

	LocalStorage StorageType = LOCAL

	StorageOpenIO StorageType = OpenIO
)

const ()

func (s StorageType) String() string {
	return string(s)
}

func Type(s string) StorageType {
	switch s {
	case ISCSI:
		return StorageISCSI
	case NFS:
		return StorageNFS
	case RBD:
		return StorageCephRBD
	case CEPHOSD:
		return StorageCephOSD
	case LOCAL:
		return LocalStorage
	case OpenIO:
		return StorageOpenIO
	default:
		return StorageType(s)
	}
}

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

// StorageList is a collection of storage classes.
type StorageConnectorList struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard list metadata
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ListMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`

	// Items is the list of Storages
	Items []Storage `json:"items" protobuf:"bytes,2,rep,name=items"`
}

// StoragePool describes the parameters for a class of storage for
// which PersistentVolumes can be dynamically provisioned.
//
// StoragePools are non-namespaced; the name of the storage class
// according to etcd is in ObjectMeta.Name.
type StoragePool struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard object's metadata.
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ObjectMeta `json:"object_meta" protobuf:"bytes,1,opt,name=metadata"`

	// Parameters holds the parameters for the provisioner that should
	// create volumes of this storage class.
	// +optional
	//TODO temp fix 'remove omitempty' unitl  https://gitlab.com/rioos/aran/issues/126
	Parameters map[string]string `json:"parameters" protobuf:"bytes,3,rep,name=parameters"`

	RemoteStorageDisks map[string][]string `json:"remote_storage_disks,omitempty"`

	Id string `json:"id"`

	ConnectorId string `json:"connector_id"`

	Status *Status `json:"status"`

	StorageInfo *StorageSettings `json:"storage_info"`
}

type StorageSettings struct {
	Disks []Disk `json:"disks"`
}

type Disk struct {
	Disk     string `json:"disk"`
	Type     string `json:"disk_type"`
	Mounted  string `json:"point"`
	Size     string `json:"size"`
	UsedSize string `json:"used_size"`
}

type Status struct {
	Phase      PhaseType   `json:"phase"`
	Message    string      `json:"message"`
	Reason     string      `json:"reason"`
	Conditions []Condition `json:"conditions"`
}

type Condition struct {
	Type           StorageConditionType `json:"condition_type"`
	Message        string               `json:"message"`
	Reason         string               `json:"reason"`
	Status         ConditionStatus      `json:"status"`
	LastProbeTime  string               `json:"last_probe_time"`
	LastUpdateTime string               `json:"last_update_time"`

	// +optional
	LastTransitionTime string `json:"last_transition_time"`
}

type PhaseType string

// phase states for storage connector.
const (
	// StorageScheduled represents status of the scheduling process for this pod.
	// PodReady means the pod is able to service requests and should be added to the
	// load balancing pools of all matching services.
	StorageReady PhaseType = "Ready"
	// PodInitialized means that all init containers in the pod have started successfully.
	StorageInitialized PhaseType = "Initialized"

	StorageNotReady PhaseType = "NotReady"

	// PodReasonUnschedulable reason in PodScheduled PodCondition means that the scheduler
	// can't schedule the pod right now, for example due to insufficient resources in the cluster.
	StorageReasonUnschedulable = "Unschedulable"
)

// phase states for storage pool.
const (
	// StorageScheduled represents status of the scheduling process for this pod.
	// PodReady means the pod is able to service requests and should be added to the
	// load balancing pools of all matching services.
	StoragePoolReady PhaseType = "Ready"

	StoragePoolPending PhaseType = "pending"
	// PodInitialized means that all init containers in the pod have started successfully.
	StoragePoolInitialized PhaseType = "Initialized"

	StorageUnschedulable PhaseType = "Unschedulable"

	StoragePoolReasonUnschedulable = "Unschedulable"
)

type StorageConditionType string

// These are valid conditions of storage connector.
const (
	StorageConditionReady StorageConditionType = "Ready"
)

// These are valid conditions of storagepool.
const (
	// PodReady means the pod is able to service requests and should be added to the
	// load balancing pools of all matching services.
	StoragePoolAccessReady StorageConditionType = "AccessReady"

	DiskClusterReady StorageConditionType = "DiskClusterReady"

	CephClusterInitialized StorageConditionType = "CephClusterInitialized"
)

// These are valid conditions of storageconnector.
const ()

// StoragePoolList is a collection of storage classes.
type StoragePoolList struct {
	metav1.TypeMeta `json:"type_meta"`
	// Standard list metadata
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ListMeta `json:"metadata,omitempty" protobuf:"bytes,1,opt,name=metadata"`

	// Items is the list of StoragePools
	Items []StoragePool `json:"items" protobuf:"bytes,2,rep,name=items"`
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

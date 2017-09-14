/* Copyright (c) 2017 RioCorp Inc. */

package virtruntime

import (
	"fmt"
	// "io"
	// "net/url"
	"reflect"
	"strings"
	"time"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	// "k8s.io/client-go/tools/remotecommand"
	"k8s.io/client-go/util/flowcontrol"
	// runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/container/apis/cri/v1alpha1/runtime"
	// "gitlab.com/rioos/beedi/pkg/volume"
)

// ImageSpec is an internal representation of an image.  Currently, it wraps the
// value of a Container's Image field, but in the future it will include more detailed
// information about the different image types.
type ImageSpec struct {
	Image string
}

// ImageStats contains statistics about all the images currently available.
type ImageStats struct {
	// Total amount of storage consumed by existing images.
	TotalStorageBytes uint64
}

type LibvirtRuntime interface {
	// Status returns the status of the runtime. An error is returned if the Status
	// function itself fails, nil otherwise.
	//  // GetAssemblys returns a list of Instances grouped by assemblys. The boolean parameter
	// specifies whether the runtime returns all Instances including those already
	// exited and dead Instances (used for garbage collection).
	GetAssemblys(all bool) ([]*Assembly, error)
	// Syncs the running assembly into the desired assembly.
	SyncAssembly(assembly *v1.Assembly, apiAssemblyStatus v1.AssemblyStatus, assemblyStatus *AssemblyStatus, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) AssemblySyncResult
	// KillAssembly kills all the Instances of a assembly. Assembly may be nil, running assembly must not be.
	// TODO(random-liu): Return AssemblySyncResult in KillAssembly.
	// gracePeriodOverride if specified allows the caller to override the assembly default grace period.
	// only hard kill paths are allowed to specify a gracePeriodOverride in the nodelet in order to not corrupt user data.
	// it is useful when doing SIGKILL for hard eviction scenarios, or max grace period during soft eviction scenarios.
	KillAssembly(assembly *v1.Assembly, runningAssembly Assembly, gracePeriodOverride *int64) error
	// GetAssemblyStatus retrieves the status of the assembly, including the
	// information of all Instances in the assembly that are visble in Runtime.
	GetAssemblyStatus(uid types.UID, name, namespace string) (*AssemblyStatus, error)
	// Returns the Instance ID that represents the Assembly, as passed to network
	// plugins. For example, if the runtime uses an infra Instance, returns
	// the infra Instance's InstanceID.
	// TODO: Change InstanceID to a Assembly ID, see GetNetNS()
	GetAssemblyInstanceID(*Assembly) (InstanceID, error)
}

type ImageService interface {
	// PullImage pulls an image from the network to local storage using the supplied
	// secrets if necessary. It returns a reference (digest or ID) to the pulled image.
	PullImage(image ImageSpec, pullSecrets []v1.Secret) (string, error)
	// GetImageRef gets the reference (digest or ID) of the image which has already been in
	// the local storage. It returns ("", nil) if the image isn't in the local storage.
	GetImageRef(image ImageSpec) (string, error)
	// Gets all images currently on the machine.
	ListImages() ([]Image, error)
	// Removes the specified image.
	RemoveImage(image ImageSpec) error
	// Returns Image statistics.
	ImageStats() (*ImageStats, error)
}

// Assembly is a group of containers.
type Assembly struct {
	// The ID of the pod, which can be used to retrieve a particular pod
	// from the pod list returned by GetAssemblys().
	ID types.UID
	// The name and namespace of the pod, which is readable by human.
	Name      string
	Namespace string
	// List of containers that belongs to this pod. It may contain only
	// running containers, or mixed with dead ones (when GetAssemblys(true)).
	Instances []*Instance
	// List of sandboxes associated with this pod. The sandboxes are converted
	// to Instance temporariliy to avoid substantial changes to other
	// components. This is only populated by kuberuntime.
	// TODO: use the runtimeApi.AssemblySandbox type directly.
	Sandboxes []*Instance
}

// AssemblyPair contains both runtime#Assembly and api#Assembly
type AssemblyPair struct {
	// APIAssembly is the v1.Assembly
	APIAssembly *v1.Assembly
	// RunningAssembly is the pod defined in pkg/nodelet/container/runtime#Assembly
	RunningAssembly *Assembly
}

// InstanceID is a type that identifies a Instance.
type InstanceID struct {
	// The type of the Instance runtime. e.g. 'docker', 'rkt'.
	Type string
	// The identification of the Instance, this is comsumable by
	// the underlying Instance runtime. (Note that the Instance
	// runtime interface still takes the whole struct as input).
	ID string
}

func BuildInstanceID(typ, ID string) InstanceID {
	return InstanceID{Type: typ, ID: ID}
}

// Convenience method for creating a InstanceID from an ID string.
func ParseInstanceID(instanceID string) InstanceID {
	var id InstanceID
	if err := id.ParseString(instanceID); err != nil {
		glog.Error(err)
	}
	return id
}

func (c *InstanceID) ParseString(data string) error {
	// Trim the quotes and split the type and ID.
	parts := strings.Split(strings.Trim(data, "\""), "://")
	if len(parts) != 2 {
		return fmt.Errorf("invalid Instance ID: %q", data)
	}
	c.Type, c.ID = parts[0], parts[1]
	return nil
}

func (c *InstanceID) String() string {
	return fmt.Sprintf("%s://%s", c.Type, c.ID)
}

func (c *InstanceID) IsEmpty() bool {
	return *c == InstanceID{}
}

func (c *InstanceID) MarshalJSON() ([]byte, error) {
	return []byte(fmt.Sprintf("%q", c.String())), nil
}

func (c *InstanceID) UnmarshalJSON(data []byte) error {
	return c.ParseString(string(data))
}

type InstanceState string

const (
	InstanceStateCreated InstanceState = "created"
	InstanceStateRunning InstanceState = "running"
	InstanceStateExited  InstanceState = "exited"
	// This unknown encompasses all the states that we currently don't care.
	InstanceStateUnknown InstanceState = "unknown"
)

// Instance provides the runtime information for a Instance, such as ID, hash,
// state of the Instance.
type Instance struct {
	// The ID of the Instance, used by the Instance runtime to identify
	// a Instance.
	ID InstanceID
	// The name of the Instance, which should be the same as specified by
	// v1.Instance.
	Name string
	// The image name of the Instance, this also includes the tag of the image,
	// the expected form is "NAME:TAG".
	Image string
	// The id of the image used by the Instance.
	ImageID string
	// Hash of the Instance, used for comparison. Optional for Instances
	// not managed by nodelet.
	Hash uint64
	// State is the state of the Instance.
	State InstanceState
}

// AssemblyStatus represents the status of the assembly and its Instances.
// v1.AssemblyStatus can be derived from examining AssemblyStatus and v1.Assembly.
type AssemblyStatus struct {
	// ID of the assembly.
	ID types.UID
	// Name of the assembly.
	Name string
	// Namspace of the assembly.
	Namespace string
	// IP of the assembly.
	IP string
	// Status of Instances in the assembly.
	InstanceStatuses []*InstanceStatus
	// Status of the assembly sandbox.
	// // Only for kuberuntime now, other runtime may keep it nil.
	// SandboxStatuses []*runtimeapi.AssemblySandboxStatus
}

// InstanceStatus represents the status of a Instance.
type InstanceStatus struct {
	// ID of the Instance.
	ID InstanceID
	// Name of the Instance.
	Name string
	// Status of the Instance.
	State InstanceState
	// Creation time of the Instance.
	CreatedAt time.Time
	// Start time of the Instance.
	StartedAt time.Time
	// Finish time of the Instance.
	FinishedAt time.Time
	// Exit code of the Instance.
	ExitCode int
	// Name of the image, this also includes the tag of the image,
	// the expected form is "NAME:TAG".
	Image string
	// ID of the image.
	ImageID string
	// Hash of the Instance, used for comparison.
	Hash uint64
	// Number of times that the Instance has been restarted.
	RestartCount int
	// A string explains why Instance is in such a status.
	Reason string
	// Message written by the Instance before exiting (stored in
	// TerminationMessagePath).
	Message string
}

// FindInstanceStatusByName returns Instance status in the assembly status with the given name.
// When there are multiple Instances' statuses with the same name, the first match will be returned.
func (assemblyStatus *AssemblyStatus) FindInstanceStatusByName(InstanceName string) *InstanceStatus {
	for _, instanceStatus := range assemblyStatus.InstanceStatuses {
		if instanceStatus.Name == InstanceName {
			return instanceStatus
		}
	}
	return nil
}

// Get Instance status of all the running Instances in a assembly
func (assemblyStatus *AssemblyStatus) GetRunningInstanceStatuses() []*InstanceStatus {
	runningInstanceStatuses := []*InstanceStatus{}
	for _, instanceStatus := range assemblyStatus.InstanceStatuses {
		if instanceStatus.State == InstanceStateRunning {
			runningInstanceStatuses = append(runningInstanceStatuses, instanceStatus)
		}
	}
	return runningInstanceStatuses
}

// Basic information about a Instance image.
type Image struct {
	// ID of the image.
	ID string
	// Other names by which this image is known.
	RepoTags []string
	// Digests by which this image is known.
	RepoDigests []string
	// The size of the image in bytes.
	Size int64
}

type EnvVar struct {
	Name  string
	Value string
}

// RuntimeConditionType is the types of required runtime conditions.
type RuntimeConditionType string

const (
	// RuntimeReady means the runtime is up and ready to accept basic Instances.
	RuntimeReady RuntimeConditionType = "RuntimeReady"
	// NetworkReady means the runtime network is up and ready to accept Instances which require network.
	NetworkReady RuntimeConditionType = "NetworkReady"
)

// RuntimeStatus contains the status of the runtime.
type RuntimeStatus struct {
	// Conditions is an array of current observed runtime conditions.
	Conditions []RuntimeCondition
}

// GetRuntimeCondition gets a specified runtime condition from the runtime status.
func (r *RuntimeStatus) GetRuntimeCondition(t RuntimeConditionType) *RuntimeCondition {
	for i := range r.Conditions {
		c := &r.Conditions[i]
		if c.Type == t {
			return c
		}
	}
	return nil
}

// String formats the runtime status into human readable string.
func (s *RuntimeStatus) String() string {
	var ss []string
	for _, c := range s.Conditions {
		ss = append(ss, c.String())
	}
	return fmt.Sprintf("Runtime Conditions: %s", strings.Join(ss, ", "))
}

// RuntimeCondition contains condition information for the runtime.
type RuntimeCondition struct {
	// Type of runtime condition.
	Type RuntimeConditionType
	// Status of the condition, one of true/false.
	Status bool
	// Reason is brief reason for the condition's last transition.
	Reason string
	// Message is human readable message indicating details about last transition.
	Message string
}

// String formats the runtime condition into human readable string.
func (c *RuntimeCondition) String() string {
	return fmt.Sprintf("%s=%t reason:%s message:%s", c.Type, c.Status, c.Reason, c.Message)
}

type Assemblys []*Assembly

// FindAssemblyByID finds and returns a assembly in the assembly list by UID. It will return an empty assembly
// if not found.
func (p Assemblys) FindAssemblyByID(assemblyUID types.UID) Assembly {
	for i := range p {
		if p[i].ID == assemblyUID {
			return *p[i]
		}
	}
	return Assembly{}
}

// FindAssemblyByFullName finds and returns a assembly in the assembly list by the full name.
// It will return an empty assembly if not found.
func (p Assemblys) FindAssemblyByFullName(assemblyFullName string) Assembly {
	for i := range p {
		if BuildAssemblyFullName(p[i].Name, p[i].Namespace) == assemblyFullName {
			return *p[i]
		}
	}
	return Assembly{}
}

// FindAssembly combines FindAssemblyByID and FindAssemblyByFullName, it finds and returns a assembly in the
// assembly list either by the full name or the assembly ID. It will return an empty assembly
// if not found.
func (p Assemblys) FindAssembly(assemblyFullName string, assemblyUID types.UID) Assembly {
	if len(assemblyFullName) > 0 {
		return p.FindAssemblyByFullName(assemblyFullName)
	}
	return p.FindAssemblyByID(assemblyUID)
}

// FindInstanceByName returns a Instance in the assembly with the given name.
// When there are multiple Instances with the same name, the first match will
// be returned.
func (p *Assembly) FindInstanceByName(InstanceName string) *Instance {
	for _, c := range p.Instances {
		if c.Name == InstanceName {
			return c
		}
	}
	return nil
}

func (p *Assembly) FindInstanceByID(id InstanceID) *Instance {
	for _, c := range p.Instances {
		if c.ID == id {
			return c
		}
	}
	return nil
}

func (p *Assembly) FindSandboxByID(id InstanceID) *Instance {
	for _, c := range p.Sandboxes {
		if c.ID == id {
			return c
		}
	}
	return nil
}

// ToAPIAssembly converts Assembly to v1.Assembly. Note that if a field in v1.Assembly has no
// corresponding field in Assembly, the field would not be populated.
func (p *Assembly) ToAPIAssembly() *v1.Assembly {
	var assembly v1.Assembly
	assembly.UID = p.ID
	assembly.Name = p.Name
	assembly.Namespace = p.Namespace

	for _, c := range p.Instances {
		var Instance v1.Instance
		Instance.Name = c.Name
		// Instance.Image = c.Image
		//assembly.Spec.Instances = append(assembly.Spec.Instances, Instance)
	}
	return &assembly
}

// IsEmpty returns true if the assembly is empty.
func (p *Assembly) IsEmpty() bool {
	return reflect.DeepEqual(p, &Assembly{})
}

// GetAssemblyFullName returns a name that uniquely identifies a assembly.
func GetAssemblyFullName(assembly *v1.Assembly) string {
	// Use underscore as the delimiter because it is not allowed in assembly name
	// (DNS subdomain format), while allowed in the Instance name format.
	return assembly.Name + "_" + assembly.Namespace
}

// Build the assembly full name from assembly name and namespace.
func BuildAssemblyFullName(name, namespace string) string {
	return name + "_" + namespace
}

// Parse the assembly full name.
func ParseAssemblyFullName(assemblyFullName string) (string, string, error) {
	parts := strings.Split(assemblyFullName, "_")
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", fmt.Errorf("failed to parse the assembly full name %q", assemblyFullName)
	}
	return parts[0], parts[1], nil
}

// Option is a functional option type for Runtime, useful for
// completely optional settings.
type Option func(LibvirtRuntime)

// Sort the Instance statuses by creation time.
type SortInstanceStatusesByCreationTime []*InstanceStatus

func (s SortInstanceStatusesByCreationTime) Len() int      { return len(s) }
func (s SortInstanceStatusesByCreationTime) Swap(i, j int) { s[i], s[j] = s[j], s[i] }
func (s SortInstanceStatusesByCreationTime) Less(i, j int) bool {
	return s[i].CreatedAt.Before(s[j].CreatedAt)
}

const (
	// MaxAssemblyTerminationMessageLogLength is the maximum bytes any one assembly may have written
	// as termination message output across all Instances. Instances will be evenly truncated
	// until output is below this limit.
	MaxAssemblyTerminationMessageLogLength = 1024 * 12
	// MaxInstanceTerminationMessageLength is the upper bound any one Instance may write to
	// its termination message path. Contents above this length will be truncated.
	MaxInstanceTerminationMessageLength = 1024 * 4
	// MaxInstanceTerminationMessageLogLength is the maximum bytes any one Instance will
	// have written to its termination message when the message is read from the logs.
	MaxInstanceTerminationMessageLogLength = 1024 * 2
	// MaxInstanceTerminationMessageLogLines is the maximum number of previous lines of
	// log output that the termination message can contain.
	MaxInstanceTerminationMessageLogLines = 80
)

/*
a := &v1.Assembly{
  TypeMeta: v1.TypeMeta{
    Kind:"Assembly",
    APIVersion:"v1"
    },
  ObjectMeta: v1.ObjectMeta{
    Name:"",
    GenerateName:"",
    Namespace:"",
    SelfLink:"",
    UID:"",
    ResourceVersion:"",
    Generation:0,
    CreationTimestamp: v1.Time{
      Time: time.Time{
        wall:0x0,
        ext:0,
        loc: (*time.Location)(nil)
        }
      },
    DeletionTimestamp:(*v1.Time)(nil),
    DeletionGracePeriodSeconds:(*int64)(nil),
    Labels:map[string]string(nil),
    Annotations:map[string]string(nil),
    OwnerReferences:[]v1.OwnerReference(nil),
    Initializers:(*v1.Initializers)(nil),
    Finalizers:[]string(nil),
    ClusterName:""
  },
  Id:"789720603266400256",
  ParentId:"78090000000001",
  URI:"/v1/assemblys",
  Name:"ubuntu",
  Description:"centosinstallation",
  Tags:[]string{"centos"},
  NodeName:"",
  IPs:v1.JsonPairs(nil),
  Plan:"",
  Urls:[]string{" "},
  Status:v1.AssemblyStatus{
    InstanceID:"",
    Phase:"pending",
    Message:"",
    Reason:"",
    Conditions:[]v1.AssemblyCondition{
      v1.AssemblyCondition{
        Type:"",
        Status:" ",
        LastProbeTime:v1.Time{Time:time.Time{wall:0x0, ext:0, loc:(*time.Location)(nil)}},
        LastTransitionTime:v1.Time{Time:time.Time{wall:0x0, ext:0, loc:(*time.Location)(nil)}},
        Reason:"", Message:""
        }
      }
    },
  Spec:v1.AssemblySpec{
    AssemblyFactory: (*v1.AssemblyFactory)(nil),
    Affinity: (*v1.Affinity)(nil),
    Tolerations:[]v1.Toleration(nil),
    NodeSelector:map[string]string(nil)
    },
  UpdatedAt:"",
  CreatedAt:""
}



{
  "type_meta":{
    "kind":"Assembly",
    "apiVersion":"v1"
  },
"object_meta":{
    "name":"ubuntu-test-1",
    "generateName":"",
    "namespace":"default",
    "selfLink":"/api/v1/assemblys/789720603266400256",
    "uid":"789720603266400256",
    "resourceVersion":"",
    "generation":0,
    "deletionGracePeriodSeconds":10,
    "labels":"",
    "annotations":"",
    "ownerReferences":[],
    "initializers":"",
    "finalizers":[],
    "clusterName":"",
},
"id":"789720603266400256",
"parentId":"78090000000001",
"uri":"/v1/assemblys",
"name":"ubuntu-test-1",
"description":"centos installation",
"tags":["centos", "centos_7.2"],
"nodeName":"vijaywk",
"ips":[{"key":"ipv4","value":"192.168.1.100"}],
"plan":"",
"urls":[
""
],
"status":{
  "instanceID":"",
  "phase":"pending",
  "message":"",
  "reason":"",
  "conditions":[{
    "type":"",
    "status":" ",
    "lastProbeTime":"",
    "lastTransitionTime":"",
    "reason":"",
    "message":""
    }]
  },
"spec":{
  "assembly_factory":"nil",
  "affinity":"nil",
  "tolerations":[],
  "nodeselector":{"virtlet":"vijaywk"},
  },
"updated_at":"",
"created_at":""
}

*/

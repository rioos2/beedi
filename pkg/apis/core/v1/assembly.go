/* Copyright (c) 2017 RioCorp Inc. */

package v1

import (
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	DefaultImageName    = "rioos_2.0"
	CONTAINER_HOST_PORT = "http.host.port"
	CONTAINER_PORT      = "http.container.port"
	PlanProviderName    = "digital:rioos:instance::provided_by"
	// PlanVersion         = "digital:rioos:image::version"
	PlanVersion         = "version"
	RioOSImageExtention = "digital:rioos:image::extention"
	CONTAINER_IMAGE     = "digital:rioos:container_image::name"
	RioosInstanceID     = "digital:rioos:instance:id"
	RioosAssemblyNode   = "digital:rioos:scheduled::node"
	RioosAssemblyStorageType = "digital:rioos:storage::type"
)

// Returns the CPU limit if specified.
func (asm *Assembly) Cpu() string {
	af := asm.getFactory()
	if af != nil {
		return af.CPU()
	}
	return "1"
}

// Returns the Memory limit if specified.
func (asm *Assembly) Memory() string {
	af := asm.getFactory()
	if af != nil {
		return af.Memory()
	}
	return "1 GiB"
}

func (asm *Assembly) CpuShares() int {
	if cpu, err := strconv.Atoi(asm.Cpu()); err != nil {
		return cpu
	}
	// if i, err := strconv.ParseInt(cpu, 10, 64); err != nil {
	// 	return i
	// }
	return 1
}

func (asm *Assembly) Storage() string {
	af := asm.getFactory()
	if af != nil {
		return af.Storage()
	}
	return "5 GiB"
}

func (asm *Assembly) GetImageName() string {
	af := asm.getFactory()
	if af != nil {
		return af.ImageName()
	}
	return DefaultImageName
}

// Build the assembly full name from assembly name and domain.
func BuildAssemblyFullName(name, domain string) string {
	return name + "-" + domain
}

func (asm *Assembly) factoryOk() bool {
	return (asm.Spec != nil && asm.Spec.AssemblyFactory != nil)
}

func (asm *Assembly) GetFactory() *AssemblyFactory {
	return asm.getFactory()
}

func (asm *Assembly) getFactory() *AssemblyFactory {
	if asm.factoryOk() {
		return asm.Spec.AssemblyFactory
	}
	return nil
}

func (asm *Assembly) Region() string {
	return asm.ClusterName
}

func (asm *Assembly) IsConditionTrue(ctype AssemblyConditionType) bool {
	conds := asm.Status.Conditions
	for _, cond := range conds {
		if cond.ConditionType == ctype && cond.Status == ConditionTrue {
			return true
		}
	}
	return false
}

func (asm *Assembly) ContainerImageName() string {
	af := asm.getFactory()
	if af != nil {
		return af.ContainerImageName()
	}
	return ""
}

func (asm *Assembly) InstanceID() string {
	return asm.ObjectMeta.Labels[RioosInstanceID]
}

func (af *AssemblyFactory) Region() string {
	return af.ClusterName
}

func (asm *Assembly) provisionName() string {
	af := asm.getFactory()
	if af != nil {
		return af.provisionName()
	}
	return ""
}

func (asm *Assembly) IsContainer() bool {
	af := asm.getFactory()
	if af != nil {
		return af.isContainer()
	}
	return false
}

func (asm *Assembly) IsMachine() bool {
	af := asm.getFactory()
	if af != nil {
		return af.isMachine()
	}
	return false
}

func (asm *Assembly) IsBlockChain() bool {
	af := asm.getFactory()
	if af != nil {
		return af.isBlockChain()
	}
	return false
}

func (asm *Assembly) ProvisionerType() string {
	// have to check provider engine type also
	switch {
	case asm.IsContainer():
		return "container"
	case asm.IsMachine():
		return "virtualmachine"
	case asm.IsBlockChain():
		return "blockchain"
	default:
		return asm.provisionName()
	}
}

func (a *Assembly) GetFullName() string {
	if a.Namespace == "" {
		return a.Namespace
	}
	return a.Namespace + "/" + a.Name
}

func (asm *Assembly) InstanceType() string {
	// have to check provider engine type also
	switch {
	case asm.IsContainer():
		return "docker:container"
	case asm.IsMachine():
		return "libvirt:virtualmachine"
	case asm.IsBlockChain():
		return "blockchain"
	default:
		return asm.provisionName()
	}
}

func (a *Assembly) ParentId() string {
	for _, owner := range a.ObjectMeta.GetOwnerReferences() {
		if owner.Kind == "AssemblyFactory" {
			return owner.UID
		}
	}
	return ""
}

func (a *Assembly) Resources() map[string]string {
	af := a.getFactory()
	if af != nil {
		return af.Resources
	}
	return nil
}

func (a *Assembly) NodeName() string {
	return a.Metadata[RioosAssemblyNode]
}

func (a *Assembly) Volumes() []Volume {
	if a.Spec != nil {
		return a.Spec.Volumes
	}
	return []Volume{}
}

func (a *Assembly) SecretId() string {
	af := a.getFactory()
	if af != nil {
		return af.Secret.Id
	}
	return ""
}

func (a *Assembly) NewObject() metav1.ObjectMeta {
	obj := &metav1.ObjectMeta{
		Namespace:   a.Namespace,
		UserId:      a.UserId,
		ClusterName: a.ClusterName,
	}
	obj.Initializers = &metav1.Initializers{}
	obj.Finalizers = []string{}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion: "v1",
			Kind:       "Assembly",
			UID:        a.Id,
			Name:       a.Name,
		},
	})
	return *obj
}

func (a *Assembly) Ports() []Port {
	af := a.getFactory()
	if af != nil {
		return af.Ports()
	}
	return []Port{}
}

func (a *Assembly) ContainerV1() *Container {
	container := &Container{
		Name:  a.Name,
		Image: a.ContainerImageName(),
	}
	ports := []ContainerPort{}
	for _, port := range a.Ports() {
		c := ContainerPort{
			ContainerPort: port.ContainerPort,
			HostPort:      port.HostPort,
			HostIP:        port.HostIP,
			Protocol:      port.Protocol,
		}
		ports = append(ports, c)
	}

	container.Ports = ports
	return container
}

func (a *AssemblyFactory) NewObject() metav1.ObjectMeta {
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
			Kind:       "AssemblyFactory",
			UID:        a.Id,
			Name:       a.Name,
		},
	})
	return *obj
}

func Device(path string) string {
	switch filepath.Ext(path) {
	case ".iso":
		return "cdrom"
	case ".qcow2", ".qcow":
		return "disk"
	case ".img", ".raw":
		return "disk"
	}
	return ""
}

func DeviceType(path string) string {
	switch filepath.Ext(path) {
	case ".iso":
		return "raw"
	case ".qcow2", ".qcow":
		return "qcow2"
	case ".img", ".raw":
		return "raw"
	}
	return ""
}

func (ac *Assembly) RemoveOldCondition(asmCond AssemblyConditionType) {
	copyCond := make([]AssemblyCondition, 0)
	for _, c := range ac.Status.Conditions {
		if c.ConditionType != asmCond {
			copyCond = append(copyCond, c)
		}
	}
	ac.Status.Conditions = copyCond
}

func (af *AssemblyFactory) ContainerImageName() string {
	if result := af.Resources[CONTAINER_IMAGE]; result != "" {
		return result
	}

	return af.containerImageName()
}

func (af *AssemblyFactory) Storage() string {
	return af.Resources["storage"]
}

func (af *AssemblyFactory) Memory() string {
	return af.Resources["memory"]
}

func (af *AssemblyFactory) CPU() string {
	return af.Resources["cpu"]
}

func (af *AssemblyFactory) isContainer() bool {
	if af.Spec.Plan != nil && af.Spec.Plan.Category != "" {
		return strings.Contains(af.Spec.Plan.Category, "container")
	}
	return false
}

func (af *AssemblyFactory) provisionName() string {
	return af.Annotations[PlanProviderName]
}

func (af *AssemblyFactory) isMachine() bool {
	if af.Spec.Plan != nil && af.Spec.Plan.Category != "" {
		return strings.Contains(af.Spec.Plan.Category, "virtualmachine")
	}
	return false
}

func (af *AssemblyFactory) isBlockChain() bool {
	if af.Spec.Plan != nil && af.Spec.Plan.Category != "" {
		return strings.Contains(af.Spec.Plan.Category, "blockchain")
	}
	return false
}

func (af *AssemblyFactory) ImageName() (result string) {
	var image, version string
	if af.Spec.Plan != nil && af.Spec.Plan.Name != "" {
		image = af.Spec.Plan.Name
	}

	if image == "" {
		result = DefaultImageName
		return
	}

	if version = af.Version(); version != "" {
		result = image + "_" + version
	}
	if extention := af.ImageExtention(); extention != "" {
		result = result + "." + extention
	}
	return
}

func (af *AssemblyFactory) containerImageName() (result string) {
	var image, version string
	if af.Spec.Plan != nil && af.Spec.Plan.Name != "" {
		image = af.Spec.Plan.Name
	}

	result = image

	if version = af.Version(); version != "" {
		result = image + ":" + version
	}
	return
}

func (af *AssemblyFactory) Version() string {
	var vers string
	if af.Spec.Plan != nil && len(af.Spec.Plan.Version) > 0 {
		vers = af.Spec.Plan.Version
	}
	if vers != "" {
		return vers
	}
	return ""
}

func (af *AssemblyFactory) Ports() []Port {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.Ports
	}
	return []Port{}
}

func (af *AssemblyFactory) ImageExtention() string {
	if af.Spec.Plan != nil && len(af.Spec.Plan.Match("extension")) > 0 {
		return af.Spec.Plan.Match("extension")
	}
	return "img"
}

func (p *Plan) Match(key string) string {
	if len(p.Characteristics[key]) > 0 {
		return p.Characteristics[key]
	}
	return ""
}

func (i InstanceType) String() string {
	return string(i)
}

func (i InstanceType) Provisioner() string {
	strs := strings.Split(string(i), "::")
	if len(strs) > 1 {
		prs := strings.Split(strs[0], ":")
		if len(prs) > 2 {
			return prs[2]
		}
	}
	return ""
}

func (i InstanceType) Instance() string {
	strs := strings.Split(string(i), "::")
	if len(strs) > 1 {
		return strs[1]
	}
	return ""
}

func (a *Assembly) NewAssemblyJob(group jobv1.JobGroupType, action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Jobs",
			APIVersion: "v1",
		},
		ObjectMeta: a.NewObject(),
		Spec: &jobv1.Spec{
			Selector:  map[string]string{"assembly_name": a.Name},
			Group:     group,
			Action:    action,
			NodeID:    a.NodeName(),
			TargetRef: string(a.Id),
		},
		Status: &jobv1.JobStatus{
			Phase:   jobv1.JobPending,
			Message: "new job process initialzing",
			Conditions: []jobv1.JobCondition{
				{
					Type:   "",
					Status: "",
				},
			},
		},
	}
}

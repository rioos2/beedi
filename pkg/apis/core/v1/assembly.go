/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package v1

import (
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"path/filepath"
	"strconv"
	"strings"
)

const (
	// defaultCpu throttle value is 100%
	defaultThrottle = 100
)

// Returns the CPU limit if specified.
func (asm *Assembly) Cpu() string {
	af := asm.getFactory()
	if af != nil {
		return af.CPU()
	}
	return "0"
}

// Returns the Memory limit if specified.
func (asm *Assembly) Memory() string {
	af := asm.getFactory()
	if af != nil {
		return af.Memory()
	}
	return "0 GiB"
}

func (asm *Assembly) CpuShares() int {
	af := asm.getFactory()
	if af != nil {
		return af.CpuShares()
	}
	return 0
}

func (asm *Assembly) CpuMilliValue() int64 {
	af := asm.getFactory()
	if af != nil {
		return af.CpuMilliValue()
	}
	return 0
}

func (af *AssemblyFactory) CpuMilliValue() int64 {
	// TODO: get from assemblyfactory
	throttle := defaultThrottle
	return int64(af.CpuShares()*(throttle/100)) * int64(1000)
}

func (asm *Assembly) Storage() string {
	af := asm.getFactory()
	if af != nil {
		return af.Storage()
	}
	return "0 GiB"
}

func (asm *Assembly) GetImageName() string {
	af := asm.getFactory()
	if af != nil {
		return af.ImageName()
	}
	return ""
}

func (asm *Assembly) DiskDriver() string {
	af := asm.getFactory()
	if af != nil {
		return af.diskDriver()
	}
	return ""
}

func (asm *Assembly) GetImageNameWithExtension() string {
	af := asm.getFactory()
	if af != nil {
		return af.ImageNameWithExtension()
	}
	return ""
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
	return asm.Metadata[RioosInstanceID]
}

func (af *AssemblyFactory) Region() string {
	return af.ClusterName
}

func (asm *Assembly) Endpoints() Endpoints {
	if asm.Spec != nil {
		return asm.Spec.Endpoints
	}
	return Endpoints{}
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

func (asm *Assembly) IsTemplate() bool {
	af := asm.getFactory()
	if af != nil {
		return af.isTemplate()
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
	case asm.IsTemplate():
		return "template"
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

func (s *Service) ParentId() string {
	for _, owner := range s.ObjectMeta.GetOwnerReferences() {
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
	del := int64(2)
	block := true
	obj := &metav1.ObjectMeta{
		Namespace:   a.Namespace,
		Account:     a.Account,
		ClusterName: a.ClusterName,
		Name:        a.Name,
		Annotations: map[string]string{"rioos.sh/assembly": a.Name},
		Labels:      map[string]string{"group": "development"},
		DeletionGracePeriodSeconds: &del,
	}
	// obj.Initializers = &metav1.Initializers{}
	obj.Finalizers = []string{}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion:         a.APIVersion,
			Kind:               a.Kind,
			UID:                a.Id,
			Name:               a.Name,
			BlockOwnerDeletion: &block,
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
		Account:     a.Account,
		Labels:      a.Labels,
		ClusterName: a.ClusterName,
		Annotations: a.Annotations,
		Name:        a.Name,
	}
	// obj.Initializers = &metav1.Initializers{}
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

func (ac *AssemblyStatus) IsConditionTrue(asmCond AssemblyConditionType) (avail bool, ok bool) {
	for _, c := range ac.Conditions {
		if c.ConditionType == asmCond {
			avail = true
			ok = c.Status == ConditionTrue
			break
		}
	}
	return
}

func (af *AssemblyFactory) ContainerImageName() string {
	if result := af.Resources[CONTAINER_IMAGE]; result != "" {
		return result
	}

	return af.containerImageName()
}

func (af *AssemblyFactory) CpuShares() int {
	cpuu := af.CPU()
	if cpu, err := strconv.Atoi(cpuu); err == nil {
		return cpu
	}
	return 0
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

func (af *AssemblyFactory) provisionName() string {
	return af.Annotations[PlanProviderName]
}

func (af *AssemblyFactory) diskDriver() string {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.diskDriver()
	}
	return ""
}

func (af *AssemblyFactory) isContainer() bool {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.isContainer()
	}
	return false
}

func (af *AssemblyFactory) isMachine() bool {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.isMachine()
	}
	return false
}

func (af *AssemblyFactory) isBlockChain() bool {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.isBlockChain()
	}
	return false
}

func (af *AssemblyFactory) isTemplate() bool {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.isTemplate()
	}
	return false
}

func (af *AssemblyFactory) ImageName() (result string) {
	if af.Spec.Plan != nil {
		result = af.Spec.Plan.ImageName()
	}
	return
}

func (af *AssemblyFactory) ImageNameWithExtension() (result string) {
	if af.Spec.Plan != nil {
		result = af.Spec.Plan.ImageNameWithExtension()
	}
	return
}

func (af *AssemblyFactory) containerImageName() (result string) {
	if af.Spec.Plan != nil {
		result = af.Spec.Plan.ImageName()
	}
	return
}

func (af *AssemblyFactory) Version() string {
	var vers string
	if af.Spec.Plan != nil {
		vers = af.Spec.Plan.version()
	}
	return vers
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

func (a *Assembly) NewAssemblyJob(action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta: metav1.TypeMeta{
			Kind:       "Jobs",
			APIVersion: "v1",
		},
		ObjectMeta: a.NewObject(),
		Spec: &jobv1.Spec{
			Selector: map[string]string{"rioos_sh/assembly_name": a.Name},
			Group:    jobv1.AssemblyJob,
			Action:   action,
			NodeID:   a.NodeName(),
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

func (v *Volume) OwnerId(kind string) string {
	for _, owner := range v.GetOwnerReferences() {
		if kind == owner.Kind {
			return owner.UID
		}
	}
	return ""
}

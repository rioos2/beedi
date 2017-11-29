/* Copyright (c) 2017 RioCorp Inc. */

package v1

import (
	"strconv"
	"strings"
)

const (
	DefaultImageName    = "rioos_2.0"
	CONTAINER_HOST_PORT = "http.host.port"
	CONTAINER_PORT      = "http.container.port"
	PlanProviderName    = "org.megam.vm::provided_by"
	// PlanVersion         = "org.rioos.image::version"
	PlanVersion         = "version"
	RioOSImageExtention = "org.rioos.image::extention"
	CONTAINER_IMAGE     = "rioos.container.image::name"
	RioosInstanceID     = "org:rioos:instance:id"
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

func (asm *Assembly) GetFullName() string {
	if domain := asm.Domain(); domain != "" {
		return asm.Name + "." + domain
	}
	return asm.Name
}

// Build the assembly full name from assembly name and domain.
func BuildAssemblyFullName(name, domain string) string {
	return name + "-" + domain
}

func (asm *Assembly) factoryOk() bool {
	return (&asm.Spec != nil && &asm.Spec.AssemblyFactory != nil)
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
	af := asm.getFactory()
	if af != nil {
		return af.Region()
	}
	return ""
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

func (af *AssemblyFactory) Region() string {
	if af.Properties != nil {
		return af.Properties.Region
	}
	return ""
}

func (asm *Assembly) Domain() string {
	af := asm.getFactory()
	if af != nil {
		return af.Domain()
	}
	return ""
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

func (asm *Assembly) InstanceType() string {
	// have to check provider engine type also
	switch {
	case asm.IsContainer():
		return "docker:container"
	case asm.IsMachine():
		return "virtualmachine:libvirt"
	case asm.IsBlockChain():
		return "blockchain"
	default:
		return asm.provisionName()
	}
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

func (asm *Assembly) HostPort() string {
	af := asm.getFactory()
	if af != nil {
		return af.HostPort()
	}
	return ""
}

func (asm *Assembly) ContainerPort() string {
	af := asm.getFactory()
	if af != nil {
		return af.ContainerPort()
	}
	return ""
}

func (af *AssemblyFactory) Domain() string {
	if af.Properties != nil {
		return af.Properties.Domain
	}
	return ""
}

func (af *AssemblyFactory) ContainerImageName() string {
	if result := af.ComponentCollection[CONTAINER_IMAGE]; result != "" {
		return result
	}

	return af.containerImageName()
}

func (af *AssemblyFactory) Storage() string {
	return af.ComponentCollection["storage"]
}

func (af *AssemblyFactory) Memory() string {
	return af.ComponentCollection["memory"]
}

func (af *AssemblyFactory) CPU() string {
	return af.ComponentCollection["cpu"]
}

func (af *AssemblyFactory) isContainer() bool {
	if af.Plan != nil && af.Plan.GroupName != "" {
		return strings.Contains(af.Plan.GroupName, "container")
	}
	return false
}

func (af *AssemblyFactory) provisionName() string {
	if af.Plan != nil && af.Plan.GroupName != "" {
		names := strings.Split(af.Plan.GroupName, "_")
		if len(names) > 0 {
			return names[0]
		}
	}
	return ""
}

func (af *AssemblyFactory) isMachine() bool {
	if af.Plan != nil && af.Plan.GroupName != "" {
		return strings.Contains(af.Plan.GroupName, "virtualmachine")
	}
	return false
}

func (af *AssemblyFactory) isBlockChain() bool {
	if af.Plan != nil && af.Plan.GroupName != "" {
		return strings.Contains(af.Plan.GroupName, "blockchain")
	}
	return false
}

func (af *AssemblyFactory) ImageName() (result string) {
	/*MEGAM*/
	var image, version string
	if af.Plan != nil && af.Plan.GroupName != "" {
		im := strings.Split(af.Plan.GroupName, "_")
		image = im[len(im)-1]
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
	if af.Plan != nil && af.Plan.GroupName != "" {
		im := strings.Split(af.Plan.GroupName, "_")
		image = im[len(im)-1]
	}
  result = image

	if version = af.Version(); version != "" {
		result = image + ":" + version
	}

	return
}

func (af *AssemblyFactory) Version() string {
	/*MEGAM*/
	var vers string
	if af.Plan != nil && len(af.Plan.Services) > 0 {
		vers = af.Plan.Match(PlanVersion)
	}
	if vers != "" {
		return vers
	}
	return ""
}

func (af *AssemblyFactory) ImageExtention() string {
	var ext string
	if af.Plan != nil && len(af.Plan.Services) > 0 {
		ext = af.Plan.Match(RioOSImageExtention)
	}
	if ext != "" {
		return ext
	}
	return "img"
}

func (af *AssemblyFactory) isServicesEmpty() bool {
	if af.Plan != nil && len(af.Plan.Services) > 0 {
		return false
	}
	return true
}

func (af *AssemblyFactory) HostPort() string {
	if !af.isServicesEmpty() {
		return af.Plan.Match(CONTAINER_HOST_PORT)
	}
	return ""
}

func (af *AssemblyFactory) ContainerPort() string {
	if !af.isServicesEmpty() {
		return af.Plan.Match(CONTAINER_PORT)
	}
	return ""
}

func (p *Plan) Match(key string) string {
	if p.Services != nil {
		for _, ps := range p.Services {
			if len(ps.Characteristics) > 0 {
				return ps.Characteristics[key]
			}
		}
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

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package v1

import (
	// "fmt"
	// "gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	// jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// "path/filepath"
	// "regexp"
	"strconv"
	// "strings"
	"time"
)

func (s *StacksFactoryStatus) GetCondition(afType StacksFactoryConditionType) *StacksFactoryCondition {
	if s.Conditions == nil {
		s.Conditions = []StacksFactoryCondition{}
	}
	for _, cond := range s.Conditions {
		if cond.Type == afType {
			return &cond
		}
	}
	return nil
}

func (s *StacksFactoryStatus) SetCondition(afType StacksFactoryConditionType, status ConditionStatus, reason, message string) {
	if s.Conditions == nil {
		s.Conditions = make([]StacksFactoryCondition, 0)
	}
	s.RemoveCondition(afType)
	s.Conditions = append(s.Conditions, StacksFactoryCondition{
		Type:               afType,
		Status:             status,
		Reason:             reason,
		Message:            message,
		LastTransitionTime: time.Now().String(),
		LastUpdateTime:     time.Now().String(),
	})
}

func (s *StacksFactoryStatus) RemoveCondition(bcfType StacksFactoryConditionType) {
	newConds := make([]StacksFactoryCondition, 0)
	if s.Conditions == nil {
		s.Conditions = newConds
		return
	}
	for _, cond := range s.Conditions {
		if cond.Type != bcfType {
			newConds = append(newConds, cond)
		}
	}
	s.Conditions = newConds
}

func (af *StacksFactory) IsMachine() bool {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.isMachine()
	}
	return false
}

func (af *StacksFactory) IsContainer() bool {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.isContainer()
	}
	return false
}

func (af *StacksFactory) CpuShares() int {
	cpuu := af.CPU()
	if cpu, err := strconv.Atoi(cpuu); err == nil {
		return cpu
	}
	return 0
}

func (af *StacksFactory) Storage() string {
	return af.Resources["storage"]
}

func (af *StacksFactory) Memory() string {
	return af.Resources["memory"]
}

func (af *StacksFactory) CPU() string {
	return af.Resources["cpu"]
}

func (asm *StacksFactoryStatus) IsConditionTrue(ctype StacksFactoryConditionType) bool {
	for _, cond := range asm.Conditions {
		if cond.Type == ctype && cond.Status == ConditionTrue {
			return true
		}
	}
	return false
}

/*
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
	return emptySize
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

func (af *StacksFactory) CpuMilliValue() int64 {
	// TODO: get from assemblyfactory
	throttle := defaultThrottle
	return int64(af.CpuShares()*(throttle/100)) * int64(1000)
}

// Build the assembly full name from assembly name and domain.
func BuildAssemblyFullName(name, domain string) string {
	return name + "-" + domain
}

func (af *StacksFactory) Region() string {
	return af.ClusterName
}
func (af *StacksFactory) ContainerImageName() string {
	if result := af.Resources[CONTAINER_IMAGE]; result != "" {
		return result
	}

	return af.containerImageName()
}

func (af *StacksFactory) diskDriver() string {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.diskDriver()
	}
	return ""
}

func (af *StacksFactory) isStacks() bool {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.isStacks()
	}
	return false
}

func (af *StacksFactory) isTemplate() bool {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.isTemplate()
	}
	return false
}

func (af *StacksFactory) ImageName() (result string) {
	if af.Spec.Plan != nil {
		result = af.Spec.Plan.ImageName()
	}
	return
}

func (af *StacksFactory) ImageNameWithExtension() (result string) {
	if af.Spec.Plan != nil {
		result = af.Spec.Plan.ImageNameWithExtension()
	}
	return
}

func (af *StacksFactory) containerImageName() (result string) {
	if af.Spec != nil && af.Spec.Plan != nil {
		result = af.Spec.Plan.ImageName()
	}
	return
}

func (af *StacksFactory) Version() string {
	var vers string
	if af.Spec.Plan != nil {
		vers = af.Spec.Plan.version()
	}
	return vers
}

func (af *StacksFactory) Ports() []Port {
	if af.Spec.Plan != nil {
		return af.Spec.Plan.Ports
	}
	return []Port{}
}

func (af *StacksFactory) PlanFactory() *PlanFactory {
	if af.Spec.Plan != nil {
		return af.Spec.Plan
	}
	return nil
}

func (af *StacksFactory) ImageExtension() string {
	if af.Spec.Plan != nil && len(af.Spec.Plan.Match(RioOSImageExtension)) > 0 {
		return af.Spec.Plan.Match(RioOSImageExtension)
	}
	return "img"
}
*/

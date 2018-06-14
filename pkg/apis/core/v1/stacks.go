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

func (s *StacksFactoryStatus) GetCondition(sfType StacksFactoryConditionType) *StacksFactoryCondition {
	if s.Conditions == nil {
		s.Conditions = []StacksFactoryCondition{}
	}
	for _, cond := range s.Conditions {
		if cond.Type == sfType {
			return &cond
		}
	}
	return nil
}

func (s *StacksFactoryStatus) SetCondition(sfType StacksFactoryConditionType, status ConditionStatus, reason, message string) {
	if s.Conditions == nil {
		s.Conditions = make([]StacksFactoryCondition, 0)
	}
	s.RemoveCondition(sfType)
	s.Conditions = append(s.Conditions, StacksFactoryCondition{
		Type:               sfType,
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

func (sf *StacksFactory) IsMachine() bool {

	if sf.Spec.Plan != nil && sf.Spec.Plan.Plans != nil {
		for _, plan := range sf.Spec.Plan.Plans {
			return plan.isMachine()
		}
	}
	return false
}

func (sf *StacksFactory) IsContainer() bool {
	if sf.Spec.Plan != nil && sf.Spec.Plan.Plans != nil {
		for _, plan := range sf.Spec.Plan.Plans {
			return plan.isContainer()
		}
	}
	return false
}

func (sf *StacksFactory) CpuShares() int {
	cpuu := sf.CPU()
	if cpu, err := strconv.Atoi(cpuu); err == nil {
		return cpu
	}
	return 0
}

func (sf *StacksFactory) Storage() string {
	return sf.Resources["storage"]
}

func (sf *StacksFactory) Memory() string {
	return sf.Resources["memory"]
}

func (sf *StacksFactory) CPU() string {
	return sf.Resources["cpu"]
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
	sf := asm.getFactory()
	if sf != nil {
		return sf.CPU()
	}
	return "0"
}

// Returns the Memory limit if specified.
func (asm *Assembly) Memory() string {
	sf := asm.getFactory()
	if sf != nil {
		return sf.Memory()
	}
	return emptySize
}

func (asm *Assembly) CpuShares() int {
	sf := asm.getFactory()
	if sf != nil {
		return sf.CpuShares()
	}
	return 0
}

func (asm *Assembly) CpuMilliValue() int64 {
	sf := asm.getFactory()
	if sf != nil {
		return sf.CpuMilliValue()
	}
	return 0
}

func (sf *StacksFactory) CpuMilliValue() int64 {
	// TODO: get from assemblyfactory
	throttle := defaultThrottle
	return int64(sf.CpuShares()*(throttle/100)) * int64(1000)
}

// Build the assembly full name from assembly name and domain.
func BuildAssemblyFullName(name, domain string) string {
	return name + "-" + domain
}

func (sf *StacksFactory) Region() string {
	return sf.ClusterName
}
func (sf *StacksFactory) ContainerImageName() string {
	if result := sf.Resources[CONTAINER_IMAGE]; result != "" {
		return result
	}

	return sf.containerImageName()
}

func (sf *StacksFactory) diskDriver() string {
	if sf.Spec.Plan != nil {
		return sf.Spec.Plan.diskDriver()
	}
	return ""
}

func (sf *StacksFactory) isStacks() bool {
	if sf.Spec.Plan != nil {
		return sf.Spec.Plan.isStacks()
	}
	return false
}

func (sf *StacksFactory) isTemplate() bool {
	if sf.Spec.Plan != nil {
		return sf.Spec.Plan.isTemplate()
	}
	return false
}

func (sf *StacksFactory) ImageName() (result string) {
	if sf.Spec.Plan != nil {
		result = sf.Spec.Plan.ImageName()
	}
	return
}

func (sf *StacksFactory) ImageNameWithExtension() (result string) {
	if sf.Spec.Plan != nil {
		result = sf.Spec.Plan.ImageNameWithExtension()
	}
	return
}

func (sf *StacksFactory) containerImageName() (result string) {
	if sf.Spec != nil && sf.Spec.Plan != nil {
		result = sf.Spec.Plan.ImageName()
	}
	return
}

func (sf *StacksFactory) Version() string {
	var vers string
	if sf.Spec.Plan != nil {
		vers = sf.Spec.Plan.version()
	}
	return vers
}

func (sf *StacksFactory) Ports() []Port {
	if sf.Spec.Plan != nil {
		return sf.Spec.Plan.Ports
	}
	return []Port{}
}

func (sf *StacksFactory) PlanFactory() *PlanFactory {
	if sf.Spec.Plan != nil {
		return sf.Spec.Plan
	}
	return nil
}

func (sf *StacksFactory) ImageExtension() string {
	if sf.Spec.Plan != nil && len(sf.Spec.Plan.Match(RioOSImageExtension)) > 0 {
		return sf.Spec.Plan.Match(RioOSImageExtension)
	}
	return "img"
}
*/

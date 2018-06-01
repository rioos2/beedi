/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"strconv"
)

func (sc *Service) RemoveCondition(serCond ServiceConditionType) {
	copyCond := make([]ServiceCondition, 0)
	for _, c := range sc.Status.Conditions {
		if c.ConditionType != serCond {
			copyCond = append(copyCond, c)
		}
	}
	sc.Status.Conditions = copyCond
}

func (sc *Service) CpuShares() int {
	cpuu := sc.Metadata[RioosLBContainerCPU]
	if cpu, err := strconv.Atoi(cpuu); err == nil {
		return cpu
	}
	return 0
}

// Returns the Memory limit if specified.
func (sc *Service) Memory() string {
	memory := sc.Metadata[RioosLBContainerMemory]
	if memory != "" {
		return memory
	}
	return "1 GiB"
}

func (sc *Service) Storage() string {
	disk := sc.Metadata[RioosLBContainerDisk]
	if disk != "" {
		return disk
	}
	return "3 GiB"
}

func (sc *Service) ProvisionerType() string {
	category := sc.Metadata[RioosLBImageCategory]
	if category != "" {
		return category
	}
	return "container"
}

func (sc *Service) ImageName() string {
	return sc.Metadata[RioosLBImageName]
}

func (sc *Service) GetNodeID() string {
	return sc.Metadata[RioosServiceNode]
}

func (s *Service) NewServiceJob(action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta:   apihelpers.TypeMeta(jobv1.Job{}),
		ObjectMeta: apihelpers.FormObjectMeta(s, s.Id, apihelpers.ConcatRandonString(s.Name, 5)),
		Spec: &jobv1.Spec{
			Group:  jobv1.ServiceJob,
			Action: action,
			NodeID: s.GetNodeID(),
		},
		Status: &jobv1.JobStatus{
			Phase:   jobv1.JobPending,
			Message: fmt.Sprintf("New service job is initialzing for (%s)", s.Name),
			Conditions: []jobv1.JobCondition{
				{
					Type:   "",
					Status: "",
				},
			},
		},
	}
}

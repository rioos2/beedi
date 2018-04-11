/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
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

func (sc *Service) NodeName() string {
	return sc.Metadata[RioosServiceNode]
}

func (s *Service) NewObject() metav1.ObjectMeta {
	del := int64(2)
	block := true
	obj := &metav1.ObjectMeta{
		Namespace:   s.Namespace,
		Account:     s.Account,
		ClusterName: s.ClusterName,
		Name:        s.Name,
		Annotations: map[string]string{"rioos_sh/service": s.Name},
		Labels:      map[string]string{"group": "development"},
		DeletionGracePeriodSeconds: &del,
	}
	obj.Finalizers = []string{}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion:         s.APIVersion,
			Kind:               s.Kind,
			UID:                s.Id,
			Name:               s.Name,
			BlockOwnerDeletion: &block,
		},
	})
	return *obj
}

func (s *Service) NewServiceJob(action jobv1.ActionType) *jobv1.Job {
	return &jobv1.Job{
		TypeMeta:   apihelpers.TypeMeta(jobv1.Job{}),
		ObjectMeta: s.NewObject(),
		Spec: &jobv1.Spec{
			Group:  jobv1.ServiceJob,
			Action: action,
			NodeID: s.NodeName(),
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

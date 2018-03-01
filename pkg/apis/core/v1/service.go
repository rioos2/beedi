/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import (
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"strconv"
)

func (sc *Service) RemoveOldCondition(serCond ServiceConditionType) {
	copyCond := make([]ServiceCondition, 0)
	for _, c := range sc.Status.Conditions {
		if c.ConditionType != serCond {
			copyCond = append(copyCond, c)
		}
	}
	sc.Status.Conditions = copyCond
}

func (sc *Service) CpuShares() int64 {
	cpu := sc.Spec.Selector["rioos_sh/loadbalancer.cpu"]
	if i, err := strconv.ParseInt(cpu, 10, 64); err != nil {
		return i
	}
	return int64(0)
}

func (sc *Service) ProvisionerType() string {
	return sc.Spec.Selector["rioos_sh/loadbalancer.imagein"]
}

func (sc *Service) ImageName() string {
	return sc.Spec.Selector["rioos_sh/loadbalancer.imagename"]
}

func (sc *Service) NodeName() string {
	return sc.Spec.Selector[RioosServiceNode]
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
		TypeMeta: metav1.TypeMeta{
			Kind:       "Jobs",
			APIVersion: "v1",
		},
		ObjectMeta: s.NewObject(),
		Spec: &jobv1.Spec{
			Selector: map[string]string{"rioos_sh/service_name": s.Name},
			Group:    jobv1.ServiceJob,
			Action:   action,
			NodeID:   s.NodeName(),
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

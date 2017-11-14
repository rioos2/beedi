/* Copyright (c) 2017 RioCorp Inc. */

package v1

import (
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
  cpu := sc.Spec.Selector["rio.digital/loadbalancer.cpu"]
  if i, err := strconv.ParseInt(cpu, 10, 64); err != nil {
    return i
  }
  return int64(0)
}

func (sc *Service) ProvisionerType() string {
  return sc.Spec.Selector["rio.digital/loadbalancer.imagein"]
}

func (sc *Service) ImageName() string {
  return sc.Spec.Selector["rio.digital/loadbalancer.imagename"]
}

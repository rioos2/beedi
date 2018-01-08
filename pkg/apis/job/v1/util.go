/* Copyright (c) 2017 RioCorp Inc. */

package v1

import (

)

func (j *Job) IsValid() bool {
  if j.Spec != nil && j.Status != nil {
    return len(j.Spec.NodeID) > 0 && len(j.Ref()) > 0
  }
  return false
}

func (j *Job) NodeID() string {
    if j.Spec != nil {
      return j.Spec.NodeID
    }
   return ""
}

func (j *Job) Ref() string {
  owners := j.GetOwnerReferences()
  if len(owners) <= 0 {
    return ""
  }
  return owners[0].UID
}

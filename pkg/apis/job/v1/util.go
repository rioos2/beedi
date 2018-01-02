/* Copyright (c) 2017 RioCorp Inc. */

package v1

import (

)

func (j *Job) IsValid() bool {
  if j.Spec != nil && j.Status != nil {
    return len(j.Spec.NodeID) > 0
  }
  return false
}

// Copyright (c) 2017 RioCorp Inc.

package v1

import (
  "strings"
)
// Plan name should be in the format 1_virtualmachine_ubuntu
func (p *Plan) GetImageName() string {
  pname := strings.Split(p.Name, "_")
  if len(pname) > 2 {
    return pname[2] + p.Match(PlanOSVersion)
  } else {
    return "rioos_2.0"
  }
}

func (p *Plan) Match(k CharacteristicType) string {
  for _, s := range p.Services {
    for _, v := range s.Characteristics {
      if  k ==  v.Type {
         return "_" + string(v.Type)
      }
    }
  }
  return ""
}

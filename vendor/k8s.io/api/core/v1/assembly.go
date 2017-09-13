/* Copyright (c) 2017 RioCorp Inc. */

package v1
/*
import (
	"k8s.io/apimachinery/pkg/api/resource"
  "strings"
)

const (
  DefaultImageName = "rioos_2.0"
  SERVICE_TYPE = "org.megam.vm::version"
)

// Returns the CPU limit if specified.
func (asm *Assembly) Cpu() string {
	return ""
}

// Returns the Memory limit if specified.
func (asm *Assembly) Memory() string {
	return ""
}

func (asm *Assembly) GetImageName() string {
  af := asm.getFactory()
  if af != nil {
   return af.ImageName()
  }
	return DefaultImageName
}

func (asm *Assembly) GetFullName() string {
  if assembly.Name != "" {
    return assembly.Name + asm.Domain()
  }
  return ""
}

func (asm *Assembly) factoryOk() bool {
  return asm.Spec != nil && asm.Spec.AsemblyFactory != nil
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

func (asm *Assembly) Domain() string {
  af := asm.getFactory()
  if af != nil {
   return af.Domain()
  }
  return ""
}

func (af *AssemblyFactory) Domain() string {
    if af.Properties != nil && af.Properties.Domain != "" {
      return af.Properties.Domain
    }
  return ""
}

func (af *AssemblyFactory) ImageName() string {
   var image,version string
    if af.Plan != nil && af.Plan.Name != "" {
       im := strings.Split(af.Plan.Name, "_")
       image =  im[len(im)-1]
    }
    // version := af.Version()
    if image != "" {
      return image + version
    }
  return DefaultImageName
}

// func (af *AsemblyFactory) Version() string {
//    var image string
//     if af.Plan != nil && len(af.Plan.Services) > 0 {
//        vers := af.Plan.Services.Match(SERVICE_TYPE)
//        image =  im[len(im)-1]
//     }
//     version := af.Version()
//     if image != "" {
//       return image + version
//     }
//   return ""
// }
*/

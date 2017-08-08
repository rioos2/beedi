// Copyright (c) 2017 RioCorp Inc.

package assemblycreate

// // import (
// // 	"fmt"
// // 	"gitlab.com/rioos/beedi/pkg/api"
// // 	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
// // 	clientv1 "k8s.io/api/core/v1"
// // 	"testing"
// // )
// //
// // func TestAssemblyCreateSync(t *testing.T) {
// // 	assemblyFactory := &clientv1.AssemblyFactory{
// // 		Status: clientv1.AssemblyFactoryStatus{
// // 			Phase: "Initializing",
// // 		},
// // 	}
// // 	if assemblyFactory.Status.Phase == clientv1.AssemblyFactoryInitializing {
// //
// // 		assembly := acc.makeAssemblyFromAssemblyFactory(assemblyFactory, key)
// assembly := clientv1.Assembly{}
// assembly.Name = assemblyFactory.Name
// assembly.ParentId = key
// assembly.Status.Phase = clientv1.AssemblyPending
// //
// // 		for i := 0; i < assemblyFactory.Replicas; i++ {
// // 			assembly.Name = assembly.Name + strconv.Itoa(i)
// // 			assembly.Tags = append(assembly.Tags, name)
// // 			acc.aranClient.CoreV1().Assemblys().Create(&assembly)
// // 			if err != nil {
// // 				return err
// // 			}
// // 		}
// // 		assemblyFactory.Status.Phase = clientv1.AssemblyFactoryInitializied
// // 		copy, err := api.Scheme.DeepCopy(assemblyFactory)
// // 		if err != nil {
// // 			return err
// // 		}
// // 		af := copy.(*clientv1.AssemblyFactory)
// // 		af, err = acc.aranClient.CoreV1().AssemblyFactorys().UpdateStatus(af)
// // 		if err != nil {
// // 			return err
// // 		}
// //
// // 	}
// // 	return nil
// // }

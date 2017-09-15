// Copyright (c) 2017 RioCorp Inc.

package assemblycreate

import (
	// "fmt"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset/fake"
	clientv1 "k8s.io/api/core/v1"
	"testing"
 "strconv"
)

func TestAssemblyCreateSync(t *testing.T) {
	assemblyFactory := &clientv1.AssemblyFactory{
		Status: &clientv1.AssemblyFactoryStatus{
			Phase: "Initializing",
		},
		Replicas: 2,
	}
	if assemblyFactory.Status.Phase == clientv1.AssemblyFactoryInitializing {

		// assembly := acc.makeAssemblyFromAssemblyFactory(assemblyFactory, key)
		assembly := clientv1.Assembly{
			Status: &clientv1.AssemblyStatus{},
		}
		assembly.Name = assemblyFactory.Name
		// assembly.ParentId = key
		assembly.Status.Phase = clientv1.AssemblyPending
  fakeClient := &fake.Clientset{}

		for i := 0; i < assemblyFactory.Replicas; i++ {
			assembly.Name = assembly.Name + strconv.Itoa(i)
			assembly.Tags = append(assembly.Tags, assemblyFactory.Name + strconv.Itoa(i))
			fakeClient.CoreV1().Assemblys().Create(&assembly)
		}
		assemblyFactory.Status.Phase = clientv1.AssemblyFactoryInitializied
		copy, err := api.Scheme.DeepCopy(assemblyFactory)
		if err != nil {
			t.Errorf("Failed while processing DeepCopy")
		}
		af := copy.(*clientv1.AssemblyFactory)
		af, err = fakeClient.CoreV1().AssemblyFactorys().UpdateStatus(af)
		if err != nil {
			t.Errorf("Could not update status")
		}
	}
}

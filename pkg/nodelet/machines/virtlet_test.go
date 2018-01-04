/*
Copyright 2017 The RioOS.Digital Authors.
*/

package machines

import (
  "fmt"
  "testing"
  "github.com/stretchr/testify/assert"
  // "github.com/stretchr/testify/require"
  clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
  "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
  testapiv1 "gitlab.com/rioos/beedi/pkg/apis/testing"
  rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
  fakemanager "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/manager/fake"
)


func newVirtManger(contextdir  string) *VirtletManager {
  return &VirtletManager{
    contextStoragePath: contextdir,
  }
}

func newTestVirtManager(fakeClient clientset.Interface,
	libvirtUri string) (rioruntime.Machines, error ) {
  return &VirtletManager{
  		aranClient:  fakeClient,
  		runtimes:    map[rioruntime.VirtServer]rioruntime.Machines{
        rioruntime.Libvirt: fakemanager.NewFakeLibvirtManager(libvirtUri),
      },
  	}, nil
}

func TestCreateContextISO(t *testing.T) {
  asm := testapiv1.TestAssembly()
  config := &rioruntime.MachineConfig{
    Object: rioruntime.Object{
      Id:                  asm.Id,
      DomainName:          asm.Name,
      Labels: map[string]string{"test": "hello"},
    },
  }
	virt := newVirtManger("/tmp/")


  _, err := virt.CreateContextISO(config)
	assert.NoError(t, err)
  defer virt.remove(virt.contextStoragePath + asm.Id)
}

func TestCreateMachine(t *testing.T) {
  asm := testapiv1.TestAssembly()
  config := &rioruntime.MachineConfig{
    Object: rioruntime.Object{
      Id:                  asm.Id,
      DomainName:          asm.Name,
      Labels: map[string]string{"test": "hello"},
    },
  }
  virt, err := newTestVirtManager(&fake.Clientset{}, "libvirt:///system/")
  assert.NoError(t, err)
  _, err = virt.CreateMachine(config)
	assert.NoError(t, err)

}


func TestCreateMachineFail(t *testing.T) {
  asm := testapiv1.TestAssembly()
  config := &rioruntime.MachineConfig{
    Object: rioruntime.Object{
      Id:                  asm.Id,
      DomainName:          asm.Name,
      Labels: map[string]string{"test": "hello"},
    },
  }
  virt := newVirtManger("/tmp/")
  _, err := virt.CreateMachine(config)
	assert.Error(t, err)
}

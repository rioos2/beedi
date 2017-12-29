/*
Copyright 2017 The RioOS.Digital Authors.
*/

package machines

import (
  "fmt"
  "testing"
  "github.com/stretchr/testify/assert"
  // "github.com/stretchr/testify/require"
  testapiv1 "gitlab.com/rioos/beedi/pkg/apis/testing"
  rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)


func newVirtManger(contextdir  string) *VirtletManager {
  return &VirtletManager{
    contextStoragePath: contextdir,
  }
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


  vol, err := virt.CreateContextISO(config)
  fmt.Printf("********************** vol %#v", vol)
	assert.NoError(t, err)
  defer virt.remove(virt.contextStoragePath + asm.Id)
  // actions := tc.testClient.Actions()
  // require.Len(t, len(actions), 1)

}

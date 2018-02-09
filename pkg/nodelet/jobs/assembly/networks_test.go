/*Copyright (c) 2018 Rio Advancement Inc.*/

package assembly

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	// "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	// corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

func TestNetworkAllocateSuccess(t *testing.T) {
	tc := &testCase{
		nodeId: "nod12345",
	}

	jobIfc := tc.setupController(t)
	obj := tc.testAssembly()

	asmJob, ok := jobIfc.(*AssemblyJob)
	require.True(t, ok)

	_, err := asmJob.addNewNetwork(obj)

	assert.NoError(t, err)
	// actions := tc.testClient.Actions()
	// require.Len(t, len(actions), 1)

}

func TestNetworkAllocateFailureInvalidSubnet(t *testing.T) {
	tc := &testCase{
		nodeId: "nod12345",
	}

	jobIfc := tc.setupController(t)
	asmJob, ok := jobIfc.(*AssemblyJob)
	require.True(t, ok)
	obj := tc.testFailNetworkList()
	tc.testClient.AddReactor("list", "networks", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()
		return true, obj, nil
	})

	asm := tc.testAssembly()
	delete(asm.Spec.AssemblyFactory.Resources, "private_ipv4")
	_, err := asmJob.addNewNetwork(asm)
	assert.Error(t, err)
	actions := tc.testClient.Actions()
	require.Len(t, actions, 3)
}

func TestVNCPortAllocateSuccess(t *testing.T) {
	tc := &testCase{
		nodeId: "nod12345",
	}

	jobIfc := tc.setupController(t)
	obj := tc.testAssembly()

	asmJob, ok := jobIfc.(*AssemblyJob)
	require.True(t, ok)

	err := asmJob.setNewVNCPortInAssembly(obj)

	assert.NoError(t, err)
	actions := tc.testClient.Actions()
	require.Len(t, actions, 1)
}

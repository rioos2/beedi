/*Copyright 2017 The Rioos Authors.*/

package assembly

import (
	"fmt"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"sync"
	"testing"

	"time"

	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	networkingv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/pkg/credentialprovider"
	cadvisorapi "github.com/google/cadvisor/info/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/jobs"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	fakemachines "gitlab.com/rioos/beedi/pkg/nodelet/machines"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	dockertest "gitlab.com/rioos/beedi/pkg/nodelet/containers/docker"
	// clientfake "gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	apitest "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/testing"
	// runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	// riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	containertest "gitlab.com/rioos/beedi/pkg/nodelet/runtime/testing"
)

type fakeResource struct {
	uuid        string
	name        string
	api_version string
	kind        string
}

const (
	namespace = "test-rioos"
	userAccount = "info@riocorp.io"
)

type fakeAssemblyWorker struct {
}

type fakeServiceWorker struct {
}

type testCase struct {
	sync.Mutex
	jobGroup  v1.JobGroupType
	jobAction v1.ActionType
	nodeId    string

	processed chan string
	// Target resource information.
	resource *fakeResource

	// Last scale time
	lastScaleTime *metav1.Time

	// override the test clients
	testClient *fake.Clientset
}

func (tc *testCase) setupController(t *testing.T) jobs.JobInterface {
	fmt.Printf("prepare fake client ")

	if tc.testClient == nil {
		tc.testClient = tc.prepareTestClient(t)
	}

	machine, err := fakemachines.NewFakeVirtManager(tc.testClient, "faketest:///libvirt.sock")
	assert.NoError(t, err)
	// fakeRuntimeService, fakeImageService, manager, err := createTestRuntimeManager()
	_, _, manager, err := createTestRuntimeManager()
	assert.NoError(t, err)
	asmJob := NewAssemblyJob(
		tc.testClient,
		map[rioruntime.Virtualization]rioruntime.Provisioner{
			rioruntime.MACHINE:   machine,
			rioruntime.CONTAINER: manager,
		},
	)

	return asmJob
}

func (tc *testCase) testJobs() []*v1.Job {
	jobName := "job-test"
	testassembly := "asm1001"
	return []*v1.Job{
		&v1.Job{
			ObjectMeta: metav1.ObjectMeta{
				Name:     jobName,
				SelfLink: "api/v1/" + "/jobs/" + jobName,
				OwnerReferences: []metav1.OwnerReference{
					{
						Kind:       tc.resource.kind,
						Name:       tc.resource.name,
						APIVersion: "v1",
					},
				},
			},
			Spec: &v1.Spec{
				Group:     v1.AssemblyJob,
				Action:    v1.ActionDeploy,
				NodeID:    tc.nodeId,
				TargetRef: testassembly,
			},
			Status: &v1.JobStatus{
				Phase: v1.JobPending,
			},
		},
	}
}

// func TestAssemblyJobRunTest(t *testing.T) {
//   tc := &testCase{
//     nodeId: "nod12345",
//   }
//   jobCtrl := tc.setupController(t)
// 	done := make(chan struct{})
// 		jobCtrl.Run(done,tc.nodeId, "127.0.0.1")
//     jobCtrl.SetJob(nodetypes.JobUpdate{
//        Jobs: testJob(tc.resource.name, tc.resource.kind),
//        Op: v1.AssemblyJob,
//     })
// 	time.Sleep(10 * time.Second)
// 	close(done)
// }

func TestAssemblyJobDeployMachineSuccess(t *testing.T) {
	tc := &testCase{
		nodeId: "nod12345",
	}

	jobIfc := tc.setupController(t)
	obj := tc.testAssembly()

	tc.testClient.AddReactor("get", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj.Spec.Volumes = []corev1.Volume{
			{
				Target: "/tmp/nodelet/ubuntu_16.04.img",
				Id: "vol1001",
				Size: "2048 MiB",
			},
			{
				Target: "/tmp/nodelet/context.iso",
				Id: "vol1001",
				Size: "10 KiB",
			},
		}
		return true, obj, nil
	})


	asmJob, ok := jobIfc.(*AssemblyJob)
	require.True(t, ok)

	asmJob.serveJobs(nodetypes.JobUpdate{
		Jobs: tc.testJobs(),
		Op:   v1.AssemblyJob,
	})
	time.Sleep(2 * time.Second)
	// assert.NoError(t, storlet.updateStorageStatus(fakeStorage))
	actions := tc.testClient.Actions()

	fmt.Printf("\n***************client actions %v ", actions)
	require.Len(t, actions, 13)
// get assemblys
// list datacenters
// get nodes
// list networks
// create v1 endpoints
// update assemblys // have to remove
// update assemblys
// update  assemblys status
// create volumes
// update v1 assemblys // have to remove
// update v1 assemblys
// update v1 assemblys status
// update jobs
	// t.Error("testing assembly job")
	require.True(t, actions[5].Matches("update", "assemblys"))
	require.Equal(t, actions[7].GetSubresource(), "status")

}

func TestAssemblyNetworkUnavailable(t *testing.T) {
	tc := &testCase{
		nodeId: "nod12345",
	}

	jobIfc := tc.setupController(t)
	obj := tc.testAssembly()

	delete(obj.Spec.AssemblyFactory.Resources, "private_ipv4")

	tc.testClient.AddReactor("get", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()
		return true, obj, nil
	})


	asmJob, ok := jobIfc.(*AssemblyJob)
	require.True(t, ok)

	asmJob.serveJobs(nodetypes.JobUpdate{
		Jobs: tc.testJobs(),
		Op:   v1.AssemblyJob,
	})
	time.Sleep(2 * time.Second)
	// assert.NoError(t, storlet.updateStorageStatus(fakeStorage))
	actions := tc.testClient.Actions()
	// get  v1 assemblys
	// list  v1 datacenters
	// get  v1 nodes
	// list v1 networks
	fmt.Printf("\n***************client actions %v ", actions)
	require.Len(t, actions, 4)
	require.True(t, actions[1].Matches("list", "datacenters"))
	require.True(t, actions[3].Matches("list", "networks"))
}

func TestAssemblyJobDeployMachinePrimaryDiskFailure(t *testing.T) {
	tc := &testCase{
		nodeId: "nod12345",
	}

	jobIfc := tc.setupController(t)
	obj := tc.testAssembly()

	tc.testClient.AddReactor("get", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()
		return true, obj, nil
	})

	asmJob, ok := jobIfc.(*AssemblyJob)
	require.True(t, ok)

	asmJob.serveJobs(nodetypes.JobUpdate{
		Jobs: tc.testJobs(),
		Op:   v1.AssemblyJob,
	})
	time.Sleep(2 * time.Second)
	// assert.NoError(t, storlet.updateStorageStatus(fakeStorage))
	actions := tc.testClient.Actions()
	// get assemblys
	// list datacenters
	// get nodes
	// list networks
	// create endpoints
	// update assemblys
	// update assemblys
	// update  assemblys status
	fmt.Printf("\n***************client actions %v ", actions)
	require.Len(t, actions, 8)
	require.True(t, actions[5].Matches("update", "assemblys"))
	require.Equal(t, actions[7].GetSubresource(), "status")

}



func createTestRuntimeManager() (*apitest.FakeRuntimeService, *apitest.FakeImageService, rioruntime.Provisioner, error) {
	return customTestRuntimeManager(&credentialprovider.BasicDockerKeyring{})
}

func customTestRuntimeManager(keyring *credentialprovider.BasicDockerKeyring) (*apitest.FakeRuntimeService, *apitest.FakeImageService, rioruntime.Provisioner, error) {
	fakeRuntimeService := apitest.NewFakeRuntimeService()
	fakeImageService := apitest.NewFakeImageService()
	// Only an empty machineInfo is needed here, because in unit test all containers are besteffort,
	// data in machineInfo is not used. If burstable containers are used in unit test in the future,
	// we may want to set memory capacity.
	machineInfo := &cadvisorapi.MachineInfo{}
	osInterface := &containertest.FakeOS{}
	manager, err := dockertest.NewFakeRioRuntimeManager(fakeRuntimeService, fakeImageService, machineInfo, osInterface, &containertest.FakeRuntimeHelper{}, keyring)

	return fakeRuntimeService, fakeImageService, manager, err
}

func TestAssemblyJobDeployContainer(t *testing.T) {
	tc := &testCase{
		nodeId: "nod12345",
	}

	jobIfc := tc.setupController(t)

	asmJob, ok := jobIfc.(*AssemblyJob)
	require.True(t, ok)
	tc.testClient.AddReactor("get", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := tc.testAssembly()
		obj.Spec.AssemblyFactory.Spec.Plan.Category = "container"

		return true, obj, nil
	})

	asmJob.serveJobs(nodetypes.JobUpdate{
		Jobs: tc.testJobs(),
		Op:   v1.AssemblyJob,
	})
	// assert.NoError(t, storlet.updateStorageStatus(fakeStorage))
	actions := tc.testClient.Actions()
	time.Sleep(2 * time.Second)
	fmt.Printf("\n*********container deploy actions %v  ******\n ", actions)
	// require.Len(t, actions, 1)
	// t.Error("testing assembly job")
	// require.True(t, actions[0].Matches("update", "storages"))
	// require.Equal(t, actions[0].GetSubresource(), "status")

}


func (tc *testCase) prepareTestClient(t *testing.T) *fake.Clientset {
	testassembly := "asm1001"
	// assemblyNamePrefix := "test-assembly"
	// TODO: also test with TargetSelector
	// selector := map[string]string{"name": assemblyNamePrefix}

	tc.Lock()

	// TODO(madhusudancs): HPA only supports resources in extensions/v1beta1 right now. Add
	// tests for "v1" replicationcontrollers when HPA adds support for cross-group scale.
	if tc.resource == nil {
		tc.resource = &fakeResource{
			name:        "test-assembly",
			api_version: "v1",
			kind:        "Assembly",
			uuid:        testassembly,
		}
	}

	tc.Unlock()

	fakeClient := &fake.Clientset{}
	fakeClient.AddReactor("list", "jobs", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()
		obj := tc.testjobList()
		return true, obj, nil
	})

	fakeClient.AddReactor("list", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := tc.testAssemblyList()
		return true, obj, nil
	})

	fakeClient.AddReactor("list", "datacenters", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := tc.testDatacenterList()
		return true, obj, nil
	})

	fakeClient.AddReactor("list", "networks", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := tc.testNetworkList()
		return true, obj, nil
	})

	// fakeWatch := watch.NewFake()
	// fakeClient.AddWatchReactor("*", core.DefaultWatchReactor(fakeWatch, nil))

	return fakeClient
}

func (tc *testCase) testjobList() *v1.JobList {
	testassembly1 := "asm1001"
	jobName := "test-job1"
	return &v1.JobList{
		Items: []v1.Job{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      jobName,
					Namespace: namespace,
					SelfLink:  "api/v1/" + "/jobs/" + jobName,
					OwnerReferences: []metav1.OwnerReference{
						{
							Kind:       tc.resource.kind,
							Name:       tc.resource.name,
							APIVersion: tc.resource.api_version,
						},
					},
				},
				Spec: &v1.Spec{
					Group:     v1.AssemblyJob,
					Action:    v1.ActionDeploy,
					NodeID:    tc.nodeId,
					TargetRef: testassembly1,
				},
				Status: &v1.JobStatus{
					Phase: v1.JobPending,
				},
			},
		},
	}
}

func (tc *testCase) testAssembly() *corev1.Assembly {
	testassembly := "asm1001"
	return &corev1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      tc.resource.name,
			Namespace: namespace,
			UserId:    userAccount,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:       "AssemblyFactory",
					Name:       tc.resource.name,
					UID:        "asf1001",
					APIVersion: tc.resource.api_version,
				},
			},
			ClusterName: "chennai",
		},
		Id: testassembly,
		Spec: &corev1.AssemblySpec{
			AssemblyFactory: &corev1.AssemblyFactory{
				ObjectMeta: metav1.ObjectMeta{
					Name:            tc.resource.name,
					Namespace:       namespace,
					UID:             tc.resource.uuid,
					UserId:          userAccount,
					OwnerReferences: []metav1.OwnerReference{},
				},
				Replicas: 1,
				PlanUri:  "/v2/rioos/ubuntu",
				Secret: corev1.Secret{
					Id: "sct10001",
				},
				Resources: map[string]string{
					"cpu":          "1",
					"memory":       "1 GiB",
					"storage":      "10 GiB",
					"compute_type": "cpu",
					"storage_type": "hdd",
					"private_ipv4": "true",
				},
				Spec: &corev1.AssemblyFactorySpec{
					Plan: &corev1.Plan{
						Id:       "pln1001",
						Category: "virtualmachine",
						Version:  "16.04",
					},
					RestartPolicy: corev1.RestartPolicyAlways,
				},
				Status: &corev1.AssemblyFactoryStatus{
					// Phase:      corev1.AssemblyFactoryInitialized,
					Conditions: []corev1.AssemblyFactoryCondition{},
				},
			},
		},
		Status: &corev1.AssemblyStatus{
			Phase:      corev1.AssemblyInitialized,
			Conditions: []corev1.AssemblyCondition{},
		},
	}
}

func (tc *testCase) testAssemblyList() *corev1.AssemblyList {
	testassembly1 := "asm1001"
	return &corev1.AssemblyList{
		Items: []corev1.Assembly{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      tc.resource.name,
					Namespace: namespace,
					UserId:    userAccount,
					OwnerReferences: []metav1.OwnerReference{
						{
							Kind:       "AssemblyFactory",
							Name:       tc.resource.name,
							UID:        "asf1001",
							APIVersion: tc.resource.api_version,
						},
					},
					ClusterName: "chennai",
				},
				Id: testassembly1,
				Spec: &corev1.AssemblySpec{
					AssemblyFactory: &corev1.AssemblyFactory{
						ObjectMeta: metav1.ObjectMeta{
							Name:            tc.resource.name,
							Namespace:       namespace,
							UID:             tc.resource.uuid,
							UserId:          userAccount,
							OwnerReferences: []metav1.OwnerReference{},
						},
						Replicas: 1,
						PlanUri:  "/v2/rioos/ubuntu",
						Secret: corev1.Secret{
							Id: "sct10001",
						},
						Resources: map[string]string{
							"cpu":          "1",
							"memory":       "1 GiB",
							"storage":      "10 GiB",
							"compute_type": "cpu",
							"storage_type": "hdd",
							"private_ipv4": "true",
						},
						Spec: &corev1.AssemblyFactorySpec{
							Plan: &corev1.Plan{
								Id:       "pln1001",
								Category: "virtualmachine",
								Version:  "16.04",
							},
							RestartPolicy: corev1.RestartPolicyAlways,
						},
						Status: &corev1.AssemblyFactoryStatus{
							// Phase:      corev1.AssemblyFactoryInitialized,
							Conditions: []corev1.AssemblyFactoryCondition{},
						},
					},
				},
				Status: &corev1.AssemblyStatus{
					Phase:      corev1.AssemblyInitialized,
					Conditions: []corev1.AssemblyCondition{},
				},
			},
		},
	}
}

func (tc *testCase) testFailNetworkList() *networkingv1.NetworkList {
	return &networkingv1.NetworkList{
		Items: []networkingv1.Network{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:            tc.resource.name,
					Namespace:       namespace,
					OwnerReferences: []metav1.OwnerReference{},
				},
				Id:          "ntw1001",
				NetworkType: "priv_ipv4",
				SubnetIP:    "192.168.0.0",
				Netmask:     "255.255.255.0",
				Gateway:     "192.168.1.1",
				// host_ip which applicable bridge for this network {"192.168.2.0":"riopri"}
				BridgeHostsMap: map[string]string{"192.168.2.0": "riopri"},
			},
		},
	}
}

func (tc *testCase) testNetworkList() *networkingv1.NetworkList {
	return &networkingv1.NetworkList{
		Items: []networkingv1.Network{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:            tc.resource.name,
					Namespace:       namespace,
					OwnerReferences: []metav1.OwnerReference{},
				},
				Id:          "ntw1001",
				NetworkType: "private_ipv4",
				SubnetIP:    "192.168.1.0/24",
				Netmask:     "255.255.255.0",
				Gateway:     "192.168.1.1",
				// host_ip which applicable bridge for this network {"192.168.2.0":"riopri"}
				BridgeHostsMap: map[string]string{"192.168.2.0": "riopri"},
			},
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:            tc.resource.name,
					Namespace:       namespace,
					OwnerReferences: []metav1.OwnerReference{},
				},
				Id:             "ntw1002",
				NetworkType:    "private_ipv4",
				SubnetIP:       "10.192.0.0/24",
				Netmask:        "255.255.255.0",
				Gateway:        "10.192.0.1",
				BridgeHostsMap: map[string]string{"10.192.0.2": "riopri"},
			},
		},
	}
}

func (tc *testCase) testDatacenterList() *dcv1.DatacenterList {
	return &dcv1.DatacenterList{
		Items: []dcv1.Datacenter{
			{
				Id:               "dc1001",
				Nodes:            []string{"nod12345"},
				Networks:         []string{"ntw1001"},
				Storage:          "stg1001",
				AdvancedSettings: map[string]string{},
				Name:             "chennai",
			},
			{
				Id:               "dc1001",
				Nodes:            []string{"nod12345"},
				Networks:         []string{"ntw1002"},
				Storage:          "stg1001",
				AdvancedSettings: map[string]string{},
				Name:             "NewYark",
			},
		},
	}
}

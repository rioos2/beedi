/* Copyright (c) 2018 Rio Advancement Inc.*/

package apis

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// admissionregistrationv1alpha1 "gitlab.com/rioos/beedi/pkg/apis/admissionregistration/v1alpha1"
	// authenticationv1 "gitlab.com/rioos/beedi/pkg/apis/authentication/v1"
	// authorizationv1 "gitlab.com/rioos/beedi/pkg/apis/authorization/v1"
	// autoscalingv1 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	// batchv2 "gitlab.com/rioos/beedi/pkg/apis/batch/v2"
	// certificatesv1beta1 "gitlab.com/rioos/beedi/pkg/apis/certificates/v1beta1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	// extensionsv1beta1 "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	networkingv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	// policyv1beta1 "gitlab.com/rioos/beedi/pkg/apis/policy/v1beta1"
	// rbacv1beta1 "gitlab.com/rioos/beedi/pkg/apis/rbac/v1beta1"
	// settingsv1alpha1 "gitlab.com/rioos/beedi/pkg/apis/settings/v1alpha1"
	// storagev1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
)

const (
	nodeId      = "nod1234567890"
	nodeName    = "testNode"
	namespace   = "test-rioos"
	userAccount = "info@rio.company"
	coreV1      = "v1"
)

func TestAssemblyJobList() *jobv1.JobList {
	testassembly1 := "asm1001"
	jobName := "test-job1"
	return &jobv1.JobList{
		Items: []jobv1.Job{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      jobName,
					Namespace: namespace,
					SelfLink:  "api/v1/" + "/jobs/" + jobName,
					OwnerReferences: []metav1.OwnerReference{
						{
							Kind:       "Assembly",
							Name:       testassembly1,
							APIVersion: coreV1,
							UID:        testassembly1,
						},
					},
				},
				Spec: &jobv1.Spec{
					Group:  jobv1.AssemblyJob,
					Action: jobv1.ActionDeploy,
					NodeID: nodeId,
				},
				Status: &jobv1.JobStatus{
					Phase: jobv1.JobPending,
				},
			},
		},
	}
}

func TestAssembly() *corev1.Assembly {
	testassembly := "asm1001"
	testassemblyName := "test-assembly"
	return &corev1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testassemblyName,
			Namespace: namespace,
			UserId:    userAccount,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:       "AssemblyFactory",
					Name:       "testAssembly-fac",
					UID:        "asf1001",
					APIVersion: coreV1,
				},
			},
			ClusterName: "chennai",
		},
		Id: testassembly,
		Spec: &corev1.AssemblySpec{
			AssemblyFactory: &corev1.AssemblyFactory{
				ObjectMeta: metav1.ObjectMeta{
					Name:            "testAssembly-fac",
					Namespace:       namespace,
					UID:             "asf1001",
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
					Plan: &corev1.PlanFactory{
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

func TestAssemblyList() *corev1.AssemblyList {
	testassembly1 := "asm1001"
	return &corev1.AssemblyList{
		Items: []corev1.Assembly{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:      "test-assembly-first",
					Namespace: namespace,
					UserId:    userAccount,
					OwnerReferences: []metav1.OwnerReference{
						{
							Kind:       "AssemblyFactory",
							Name:       "test-factory-1",
							UID:        "asf1001",
							APIVersion: coreV1,
						},
					},
					ClusterName: "chennai",
				},
				Id: testassembly1,
				Spec: &corev1.AssemblySpec{
					AssemblyFactory: &corev1.AssemblyFactory{
						ObjectMeta: metav1.ObjectMeta{
							Name:            "test-factory-1",
							Namespace:       namespace,
							UID:             "asf1001",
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
							Plan: &corev1.PlanFactory{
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

func TestFailNetworkList() *networkingv1.NetworkList {
	return &networkingv1.NetworkList{
		Items: []networkingv1.Network{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:            "network-ipv4",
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

func TestNetworkList() *networkingv1.NetworkList {
	return &networkingv1.NetworkList{
		Items: []networkingv1.Network{
			{
				ObjectMeta: metav1.ObjectMeta{
					Name:            "network-ipv4-1",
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
					Name:            "network-ipv4-2",
					Namespace:       namespace,
					OwnerReferences: []metav1.OwnerReference{},
				},
				Id:             "ntw1002",
				NetworkType:    "private_ipv4",
				SubnetIP:       "10.192.0.0/24",
				Netmask:        "255.255.255.0",
				Gateway:        "10.192.0.1",
				BridgeHostsMap: map[string]string{"10.192.0.2": "riopri2"},
			},
		},
	}
}

func TestDatacenterList() *dcv1.DatacenterList {
	return &dcv1.DatacenterList{
		Items: []dcv1.Datacenter{
			{
				Id:               "dc1001",
				Nodes:            []string{"nod12345"},
				Networks:         []string{"ntw1001"},
				Storage:          "stg1001",
				AdvancedSettings: map[string]string{},
				ObjectMeta: metav1.ObjectMeta{
					Name: "chennai",
				},
			},
			{
				Id:               "dc1001",
				Nodes:            []string{"nod12345"},
				Networks:         []string{"ntw1002"},
				Storage:          "stg1001",
				AdvancedSettings: map[string]string{},
				ObjectMeta: metav1.ObjectMeta{
					Name: "NewYark",
				},
			},
		},
	}
}

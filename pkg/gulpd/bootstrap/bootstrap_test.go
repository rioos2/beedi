// Copyright (c) 2018 Rio Advancement Inc.

package bootstrap


import (
	// "io/ioutil"
	"net/http"
	"net/http/httptest"
	"testing"
	"sync"
	"github.com/stretchr/testify/require"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"gitlab.com/rioos/beedi/cmd/rio-gulpd/app/options"
	// "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"

)

type fakeResource struct {
	uuid        string
	name        string
	api_version string
	kind        string
}

const (
	namespace   = "test-rioos"
	userAccount = "info@rio.company"
)


type testCase struct {
	sync.Mutex


	processed chan string
	// Target resource information.
	resource *fakeResource

	// Last scale time
	lastScaleTime *metav1.Time

	// override the test clients
	testClient *fake.Clientset
}


func TestConfigz(t *testing.T) {
	num:= "987654345678"
	sec:= &options.GulpdSecurityOptions{"876543wertyudfv546gdf","slachan"}
	fakeClient := &fake.Clientset{}

	s := httptest.NewServer(Handler(num,fakeClient,sec))
	defer s.Close()


	_, err := http.Get(s.URL + "/bootsrap")
	if err != nil {
		t.Fatalf("err: %v", err)
	}

}


func TestSecret(t *testing.T) {

	fakeClient := &fake.Clientset{}
	secId:= "987654345678"
	sec:= &options.GulpdSecurityOptions{"876543wertyudfv546gdf","slachan"}
	tc := &testCase{testClient: fakeClient}

	tc.testClient.AddReactor("get", "secrets", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := tc.getSecrets()
		return true, obj, nil
	})

	tc.testClient.AddReactor("get", "account", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := tc.getAccount()
		return true, obj, nil
	})

	tc.testClient.AddReactor("get", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()

		obj := tc.getAssembly()
		return true, obj, nil
	})

	boot:= NewBootstrap(fakeClient,secId,sec)
	boot.BootstrapAssembly()
	actions := tc.testClient.Actions()
	require.Len(t, actions, 5)

}

func (tc *testCase) getSecrets() *corev1.Secret {
	testsecret := "987654345678"
	return &corev1.Secret{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "secret",
			Namespace: namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:       "",
					Name:       "",
					UID:        "",
					APIVersion: "",
				},
			},
			ClusterName: "chennai",
		},
		Id: testsecret,
		Type: corev1.SecretTypeSSHAuth,
	}
}

func (tc *testCase)getAccount() *corev1.Account {
	testAccount:= "acc00123"
	testEmail:= "info@rio.company"
	return &corev1.Account{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "secret",
			Namespace: namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:       "",
					Name:       "",
					UID:        "",
					APIVersion: "",
				},
			},
			ClusterName: "chennai",
		},
		Id: testAccount,
		Email: testEmail,
		FirstName: "Rio",
		LastName: "corp",
		Token: "23456rfghj4567gbcnjd",
		ApiKeys: "4567fghjtyui",
	}
}

func (tc *testCase)getAssembly() *corev1.Assembly {
	testassembly := "asm1001"
	testassemblyName := "test-assembly"
	return &corev1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			Name:      testassemblyName,
			Namespace: namespace,
			OwnerReferences: []metav1.OwnerReference{
				{
					Kind:       "AssemblyFactory",
					Name:       "testAssembly-fac",
					UID:        "asf1001",
					APIVersion: "v1",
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

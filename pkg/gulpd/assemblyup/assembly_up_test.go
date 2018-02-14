// Copyright (c) 2018 Rio Advancement Inc.

package assemblyup


import (
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	"testing"
  "sync"
  core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
  "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
  corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
  metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
  "github.com/stretchr/testify/require"
  "github.com/stretchr/testify/assert"
  "errors"
)

const (
	namespace   = "test-rioos"
)

type testCase struct {
	sync.Mutex
	testClient *fake.Clientset
}

func TestSyncAssemblyUp(t *testing.T){
  fakeClient := &fake.Clientset{}
  id:= "asm1001"
  tc := &testCase{testClient: fakeClient}
  acc:= AssemblyUpController{aranClient:fakeClient}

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

  tc.testClient.AddReactor("update", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()
    obj := action.(core.UpdateAction).GetObject().(*corev1.Assembly)
    assert.Equal(t, corev1.AssemblyRunning, obj.Status.Phase, "the Assembly status phase should be as expected")
		return true, obj, nil
	})

  acc.syncAssemblyUp(id)
  actions := tc.testClient.Actions()
	require.Len(t, actions, 3)
}

func TestSyncAssemblyUpInvalidId(t *testing.T){
  fakeClient := &fake.Clientset{}
  id:= "asm1002"
  tc := &testCase{testClient: fakeClient}
  acc:= AssemblyUpController{aranClient:fakeClient}

	tc.testClient.AddReactor("get", "assemblys", func(action core.Action) (handled bool, ret runtime.Object, err error) {
		tc.Lock()
		defer tc.Unlock()
		obj := tc.getAssembly()
    if(obj.Id != id){
      err = errors.New("Invalid id")
      return true, nil, err
    }
		return true, obj, nil
	})

  err:= acc.syncAssemblyUp(id)
  if(err!= nil){
    return
  }
  actions := tc.testClient.Actions()
	require.Len(t, actions, 1)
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
      Account: "acc00123",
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



/*func TestAssemblyCreateSync(t *testing.T) {
	assemblyFactory := &clientv1.AssemblyFactory{
		Status: clientv1.AssemblyFactoryStatus{
			Phase: "Initializing",
		},
		Replicas: 2,
	}
	if assemblyFactory.Status.Phase == clientv1.AssemblyFactoryInitializing {

		// assembly := acc.makeAssemblyFromAssemblyFactory(assemblyFactory, key)
		assembly := clientv1.Assembly{}
		assembly.Name = assemblyFactory.Name
		// assembly.ParentId() = key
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
}*/

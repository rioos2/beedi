/* Copyright (c) 2017 RioCorp Inc. */

package loadbalancer


import (
	"os"
	"path"
	"testing"

	"k8s.io/api/core/v1"
	utiltesting "k8s.io/client-go/util/testing"
)

func getProvider(t *testing.T) (string, providers.LoadBalancer) {
  provider := "vulcand"
  lbip     : "192.168.1.12"
	return provider, LoadProvider(provider, lbip)
}

//Send a fake Service object
func getFakeSeviceStatusFronteEndNotDone(readOnly bool, path string) *volume.Spec {
	//Rathish, write a fake service
	sv := &v1.Service {
		ObjectMeta: metav1.ObjectMeta{
			Name: testPVName,
		},
		Spec: v1.PersistentVolumeSpec{
			PersistentVolumeSource: v1.PersistentVolumeSource{
				Local: &v1.LocalVolumeSource{
					Path: path,
				},
			},
		},
	}
	return volume.NewSpecFromPersistentVolume(pv, readOnly)
}

//Send a fake Service object
func getFakeSeviceStatusFronteEndDone(readOnly bool, path string) *volume.Spec {
	//Rathish, write a fake service
	sv := &v1.Service {
		ObjectMeta: metav1.ObjectMeta{
			Name: testPVName,
		},
		Spec: v1.PersistentVolumeSpec{
			PersistentVolumeSource: v1.PersistentVolumeSource{
				Local: &v1.LocalVolumeSource{
					Path: path,
				},
			},
		},
	}
	return volume.NewSpecFromPersistentVolume(pv, readOnly)
}


func TestCanSupport(t *testing.T) {
	provider, lb := getProvider(t)

	if provider == "vulcand" {
		t.Errorf("Expected true")
	}
}

func TestConvertServiceToResurce(t *testing.T) {
	fakeService := getTestService(t)
	//convert the fakeservice to see if the conversion works ok
	resource, err := ConvertServiceToResource(fakeService)

	if err != nil {
		t.Errorf("Failed to get resource: %v", err)
	}

	if resource != testPVName {
		t.Errorf("Expected volume name %q, got %q", testPVName, volName)
	}
}

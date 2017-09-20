// Copyright (c) 2017 RioCorp Inc.

package bootstrap

import (
//	"encoding/json"
	"fmt"
//	"io"
	"net/http"
	"sync"
	clientv1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
)

var (
	bootstrapGuard sync.RWMutex
)

type Bootstrap struct {

	assemblyId string

	aranClient clientset.Interface

	// Controllers that need to be synced
	//queue workqueue.RateLimitingInterface
}


func Handler(id string, aranClient clientset.Interface) http.Handler {
	boot := &Bootstrap{
		aranClient:   aranClient,
		assemblyId: id,
	}

	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
	 if err := boot.write(); err != nil {
		 http.Error(w, err.Error(), http.StatusInternalServerError)
	 }
 })
}

func (boot *Bootstrap) write() error {
	bootstrapGuard.Lock()
	defer bootstrapGuard.Unlock()

	err := boot.BootstrapAssembly()
	if err != nil {
		return fmt.Errorf("error for bootstrap assembly: %v", err)
	}
	return err
}

func (boot *Bootstrap) BootstrapAssembly() error {

	/*namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}*/
	//namespace := ""
	//assembly, err := acc.assemblyLister.Assemblys(namespace).Get(key)
	fmt.Println("--------------------bootstrap--------------------------")
	assembly, err := boot.aranClient.CoreV1().Assemblys().Get(boot.assemblyId, metav1.GetOptions{})
	if err != nil {
		return err
	}

	copy, err := api.Scheme.DeepCopy(assembly)
	if err != nil {
		return err
	}
	af := copy.(*clientv1.Assembly)

	/*secret, err := boot.aranClient.CoreV1().Secrets().Get("8683265875", metav1.GetOptions{})
	if err != nil {
		return err
	}*/


	af.Status.Phase = clientv1.AssemblyBootstrapped

	af, err = boot.aranClient.CoreV1().Assemblys().UpdateStatus(af)
	if err != nil {
		return err
	}


	return nil
}

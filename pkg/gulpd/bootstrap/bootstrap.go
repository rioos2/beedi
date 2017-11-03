// Copyright (c) 2017 RioCorp Inc.

package bootstrap

import (
	//	"encoding/json"
	"fmt"
	//	"io"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"io/ioutil"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"net/http"
	"os"
	"sync"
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
		aranClient: aranClient,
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

func (boot *Bootstrap) setStatus(status clientv1.AssemblyPhase, af *clientv1.Assembly, err error) error {
	af.Status.Phase = status
	_, serr := boot.aranClient.CoreV1().Assemblys().UpdateStatus(af)
	if serr != nil {
		return serr
	}
	return err
}

func (boot *Bootstrap) BootstrapAssembly() error {

	/*namespace, name, err := cache.SplitMetaNamespaceKey(key)
	if err != nil {
		return err
	}*/
	//assembly, err := acc.assemblyLister.Assemblys(namespace).Get(key)
	assembly, err := boot.aranClient.CoreV1().Assemblys().Get(boot.assemblyId, metav1.GetOptions{})
	if err != nil {
		return err
	}

	copy, err := api.Scheme.DeepCopy(assembly)
	if err != nil {
		return err
	}
	af := copy.(*clientv1.Assembly)

	secretId := af.Spec.ComponentCollection["secret"]

	secret, err := boot.aranClient.CoreV1().SecretWithoutNamespace().Get(secretId, metav1.GetOptions{})
	if err != nil {
		return boot.setStatus(clientv1.AssemblySecretGetFailed, af, err)
	}

	secretPubKey := secret.Data["rsa_pub"]
	if secretPubKey == "" {
		return boot.setStatus(clientv1.AssemblySecretGetFailed, af, err)
	}

	err = MakeSSHKeyPubKey("/root/.ssh/authorized_keys", secretPubKey)
	if err != nil {
		return boot.setStatus(clientv1.AssemblyUpgradeFailed, af, err)
	}

	return boot.setStatus(clientv1.AssemblyBootstrapped, af, nil)
}

// MakeSSHKeyPair make a pair of public and private keys for SSH access.
// Public key is encoded in the format for inclusion in an OpenSSH authorized_keys file.
// Private Key generated is PEM encoded
func MakeSSHKeyPubKey(pubKeyPath, key string) error {

	// generate and write pub key as PEM
	pubKeyFile, err := os.Create(pubKeyPath)
	defer pubKeyFile.Close()
	if err != nil {
		return err
	}

	return ioutil.WriteFile(pubKeyPath, []byte(key), 0644)
}

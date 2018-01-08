// Copyright (c) 2017 RioCorp Inc.

package bootstrap

import (
	//	"encoding/json"
	"fmt"
	//	"io"
	"gitlab.com/rioos/beedi/pkg/api"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"io/ioutil"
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

func (boot *Bootstrap) setStatus(status corev1.AssemblyPhase, af *corev1.Assembly, err error) error {
	af.Status.Phase = status
	af.Status.Reason = err.Error()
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
	af := copy.(*corev1.Assembly)
	secretId := af.SecretId()

	secret, err := boot.aranClient.CoreV1().SecretWithoutNamespace().Get(secretId, metav1.GetOptions{})
	if err != nil {
		return boot.setStatus(corev1.AssemblySecretGetFailed, af, err)
	}

	switch secret.SecurityType() {
	case corev1.RioOSSecurtyKryptonite:
		if err = boot.enableKryptoniteSecurity(secret, af); err != nil {
			return err
		}
	default:
		if err = boot.enableDefaultSecurity(secret, af); err != nil {
			return err
		}
	}

	return boot.setStatus(corev1.AssemblyBootstrapped, af, nil)
}

// enabling default security machanism ssh key authentication
func (boot *Bootstrap)  enableDefaultSecurity(secret *corev1.Secret, af *corev1.Assembly) error {
	secretPubKey := secret.PublicKey()
	if secretPubKey == "" {
		return boot.setStatus(corev1.AssemblySecretGetFailed, af, fmt.Errorf("secret (%s) publickey empty", secret.Id))
	}

	err := MakeSSHKeyPubKey("/root/.ssh/authorized_keys", secretPubKey)
	if err != nil {
		return boot.setStatus(corev1.AssemblyUpgradeFailed, af, err)
	}
	return nil
}

// enabling kryptonite QR code mobile application authentication
// send QR code to user through email/slack
func (boot *Bootstrap) enableKryptoniteSecurity(secret *corev1.Secret, af *corev1.Assembly) error {

	return fmt.Errorf("not yet implemented")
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

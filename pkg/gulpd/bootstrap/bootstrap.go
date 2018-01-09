// Copyright (c) 2017 RioCorp Inc.

package bootstrap

import (
	//	"encoding/json"
	"fmt"
	//	"io"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/cmd/rio-gulpd/app/options"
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

	securityOptions  *options.GulpdSecurityOptions

	// Controllers that need to be synced
	//queue workqueue.RateLimitingInterface
}

func NewBootstrap(aranClient clientset.Interface,id string, sec *options.GulpdSecurityOptions) *Bootstrap {
	return &Bootstrap{
		aranClient: aranClient,
		assemblyId: id,
		securityOptions: sec,
	}
}

func Handler(id string, aranClient clientset.Interface, sec *options.GulpdSecurityOptions) http.Handler {
	boot := NewBootstrap(aranClient, id, sec)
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
	if err != nil {
		af.Status.Reason = err.Error()
	}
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
	secretId := "888774777999728640"
	// secretId := af.SecretId()

	if secretId == "" {
		return fmt.Errorf("assembly secret id is empty")
	}

	secret, err := boot.aranClient.CoreV1().Secrets("").Get(secretId, metav1.GetOptions{})
	if err != nil {
		return boot.setStatus(corev1.AssemblySecretGetFailed, af, err)
	}

	switch secret.SecurityType() {
	case corev1.RioOSSecurtyKryptonite:
		if err = boot.enableKryptoniteSecurity(secret, af); err != nil {
			glog.Infof("error pairing system with Kryptonite application : %v",err)
			return fmt.Errorf("Error creating security bootstrap : %v", err)
		}
	default:
		if err = boot.enableKryptoniteSecurity(secret, af); err != nil {
			glog.Infof("error writing ssh publickey : %v",err)
			return fmt.Errorf("Error creating security bootstrap : %v", err)
		}
	}

	return boot.setStatus(corev1.AssemblyBootstrapped, af, nil)
}

// enabling default security machanism ssh key authentication
func (boot *Bootstrap)  enableDefaultSecurity(secret *corev1.Secret, af *corev1.Assembly) error {
	secretPubKey := secret.PublicKey()
	if secretPubKey == "" {
		glog.Infof("error empty secret publickey ")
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
	glog.V(4).Infof("pair server using kryptonite QR code")
	return boot.kryptonitePair()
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

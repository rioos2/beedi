// Copyright (c) 2018 Rio Advancement Inc.

package bootstrap

import (
	"fmt"
	"runtime"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/cmd/rio-gulpd/app/options"
	"gitlab.com/rioos/beedi/pkg/alerts"
	"gitlab.com/rioos/beedi/pkg/api"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"io/ioutil"
	"net/http"
	"os"
	"sync"
)

var (
	bootstrapGuard sync.RWMutex
)

const (
	rootAuthorizedKeys = "/root/.ssh/authorized_keys"
)

type Bootstrap struct {
	assemblyId string

	aranClient clientset.Interface

	securityOptions *options.GulpdSecurityOptions

	assembly *corev1.Assembly

	eventRecorder record.EventRecorder

	// Controllers that need to be synced
	//queue workqueue.RateLimitingInterface
}

func NewBootstrap(aranClient clientset.Interface, id string, sec *options.GulpdSecurityOptions) *Bootstrap {

	eventBroadcaster := record.NewBroadcaster()
	eventBroadcaster.StartLogging(glog.Infof)
	eventBroadcaster.StartRecordingToSink(&v1core.EventSinkImpl{Interface: v1core.New(aranClient.Core().RESTClient()).Events("")})

	return &Bootstrap{
		aranClient:      aranClient,
		assemblyId:      id,
		securityOptions: sec,
		eventRecorder:   eventBroadcaster.NewRecorder(api.Scheme, corev1.EventSource{Component: "bootstrap"}),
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

	if err := boot.BootstrapAssembly(); err != nil {
		fmt.Printf("error for bootstrap assembly: %v", err)
	}
	return nil
}
func (boot *Bootstrap) setStatusCondition(af *corev1.Assembly, cond *corev1.AssemblyCondition) error {
	if cond != nil {
		af.Status.UpdateAssemblyCondition(cond)
	}

	return boot.updateStatus(af)
}

func (boot *Bootstrap) updateStatus(af *corev1.Assembly) error {
	_, serr := boot.aranClient.CoreV1().Assemblys().UpdateStatus(af)
	if serr != nil {
		return serr
	}
	return nil
}

func (boot *Bootstrap) setStatus(status corev1.AssemblyPhase, af *corev1.Assembly, err error) error {
	af.Status.Phase = status
	if err != nil {
		af.Status.Reason = err.Error()
	}
	return boot.updateStatus(af)
}

func (boot *Bootstrap) BootstrapAssembly() error {
	assembly, err := boot.aranClient.CoreV1().Assemblys().Get(boot.assemblyId, metav1.GetOptions{})
	if err != nil {
		return err
	}

	account, err := boot.aranClient.CoreV1().Accounts().Get(assembly.GetAccount(), metav1.GetOptions{})
	if err != nil {
		return err
	}

	email := account.Email
	username := fmt.Sprintf("%s %s", account.FirstName, account.LastName)

	copy, err := api.Scheme.DeepCopy(assembly)
	if err != nil {
		return err
	}
	af := copy.(*corev1.Assembly)
	secretId := af.SecretId()
	boot.assembly = af
	if secretId == "" {
		return fmt.Errorf("assembly secret id is empty")
	}

	secret, err := boot.aranClient.CoreV1().Secrets("").Get(secretId, metav1.GetOptions{})
	if err != nil {
		err = boot.setStatusCondition(af, &corev1.AssemblyCondition{
			ConditionType: corev1.AssemblyBootstrapReady,
			Reason:        err.Error(),
			Status:        corev1.ConditionFalse,
		})
	}

	var labels = map[string]string{
		constants.VERTNAME:   assembly.Name,
		constants.CATEGORY:   assembly.ProvisionerType(),
		constants.IMAGE_NAME: assembly.GetImageNameWithExtension(),
		constants.USERMAIL:   email,
		constants.USERNAME:   username,
	}
	switch secret.Type {
	case corev1.SecurityKryptonite:
		if err = boot.enableKryptoniteSecurity(secret, af, email); err != nil {
			boot.eventRecorder.Eventf(assembly, labels, corev1.EventTypeWarning, "KyrptoniteAccessFailed", "Grant access failure to access digital cloud %s via kyrptonite", assembly.Id)
			glog.Infof("error pairing system with Kryptonite application : %v", err)
			err = fmt.Errorf("Error creating security bootstrap : %v", err)
		} else {
			boot.eventRecorder.Eventf(assembly, labels, corev1.EventTypeNormal, "KryptoniteAccessGranted", "Granted access to digital cloud %s via kyrptonite", assembly.Id)
		}

	default:
		if err = boot.enableDefaultSecurity(secret, af, email); err != nil {
			boot.eventRecorder.Eventf(assembly, labels, corev1.EventTypeWarning, "SSHAccessFailed", "Grant access failure to access  digital cloud %s via SSH", assembly.Id)
			glog.Infof("error writing ssh publickey : %v", err)
			err = fmt.Errorf("Error creating security bootstrap : %v", err)
		} else {
			boot.eventRecorder.Eventf(assembly, labels, corev1.EventTypeNormal, "SSHAccessGranted", "Granted access to digital cloud %s via SSH", assembly.Id)
		}
	}
	cond := &corev1.AssemblyCondition{
		ConditionType: corev1.AssemblyBootstrapReady,
		Status:        corev1.ConditionTrue,
	}

	if err != nil {
		cond.Reason = err.Error()
		cond.Status = corev1.ConditionFalse
	}

	return boot.setStatusCondition(af, cond)
}

// enabling default security machanism ssh key authentication
func (boot *Bootstrap) enableDefaultSecurity(secret *corev1.Secret, af *corev1.Assembly, email string) error {
	glog.Infof("enable secret publickey ")
	secretPubKey := secret.PublicKey()
	if secretPubKey == "" {
		glog.Infof("error empty secret publickey ")
		return boot.setStatusCondition(af, &corev1.AssemblyCondition{
			ConditionType: corev1.AssemblyBootstrapReady,
			Reason:        fmt.Sprintf("secret (%s) publickey empty", secret.Id),
			Status:        corev1.ConditionFalse,
		})
	}

	err := boot.makeSSHKeyPubKey(rootAuthorizedKeys, secret, email)
	if err != nil {
		return boot.setStatusCondition(af, &corev1.AssemblyCondition{
			ConditionType: corev1.AssemblyBootstrapReady,
			Reason:        err.Error(),
			Status:        corev1.ConditionFalse,
		})
	}
	return nil
}

// enabling kryptonite QR code mobile application authentication
// send QR code to user through email/slack
func (boot *Bootstrap) enableKryptoniteSecurity(secret *corev1.Secret, af *corev1.Assembly, email string) error {
	if runtime.GOOS == "windows" {
		glog.V(4).Infof("skip kryptonite QR authentication")
		return nil
	}
	glog.V(4).Infof("pair server using kryptonite QR code")
	return boot.kryptonitePair(email)
}

// MakeSSHKeyPair make a pair of public and private keys for SSH access.
// Public key is encoded in the format for inclusion in an OpenSSH authorized_keys file.
// Private Key generated is PEM encoded
func (boot *Bootstrap) makeSSHKeyPubKey(pubKeyPath string, secret *corev1.Secret, email string) error {
	secretPubKey := secret.PublicKey()
	// generate and write pub key as PEM
	pubKeyFile, err := os.Create(pubKeyPath)
	defer pubKeyFile.Close()
	if err != nil {
		glog.V(4).Infof("failed to write public key : %v", err)
		return err
	}
	err = ioutil.WriteFile(pubKeyPath, []byte(secretPubKey), 0644)
	if err != nil {
		return err
	}
	event := alerts.NewAlertEvent(boot.assemblyId, "Assembly")
	event.Email = email
	event.Metadata = map[string]string{constants.SECRET_ID: secret.Id,
		constants.INSTANCE_TYPE: boot.assembly.ProvisionerType(),
		constants.IMAGE_NAME:    boot.assembly.GetImageName(),
		constants.VERTNAME:      boot.assembly.Name}
	event.FileDescription = "private key to access server"
	if eventErr := event.TriggerFile(); eventErr == nil {
		fmt.Printf("\nEvent notify OK\n")
	}
	return nil
}

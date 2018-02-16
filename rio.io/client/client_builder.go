// Copyright (c) 2017 RioCorp Inc.

package controller

import (
	//"encoding/json"
	"fmt"
	"gitlab.com/rioos/beedi/pkg/api"
	v1authenticationapi "gitlab.com/rioos/beedi/pkg/apis/authentication/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	clientgoclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	v1authentication "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authentication/v1"
	v1core "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"
	serviceaccount "gitlab.com/rioos/beedi/pkg/serviceaccount"
	apierrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/fields"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	apiserverserviceaccount "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authentication/serviceaccount"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"time"

	"github.com/golang/glog"
)

// ControllerClientBuilder allows you to get clients and configs for controllers
type ControllerClientBuilder interface {
	Config(name string) (*restclient.Config, error)
	ConfigOrDie(name string) *restclient.Config
	Client(name string) (clientset.Interface, error)
	ClientOrDie(name string) clientset.Interface
	ClientGoClient(name string) (clientgoclientset.Interface, error)
	ClientGoClientOrDie(name string) clientgoclientset.Interface
	GetConfig() restclient.Config
}

// SimpleControllerClientBuilder returns a fixed client with different user agents
type SimpleControllerClientBuilder struct {
	// ClientConfig is a skeleton config to clone and use as the basis for each controller client
	ClientConfig *restclient.Config
}

func (b SimpleControllerClientBuilder) GetConfig() restclient.Config {
	return *b.ClientConfig
}

func (b SimpleControllerClientBuilder) Config(name string) (*restclient.Config, error) {
	clientConfig := *b.ClientConfig
	return restclient.AddUserAgent(&clientConfig, name), nil
}

func (b SimpleControllerClientBuilder) ConfigOrDie(name string) *restclient.Config {
	clientConfig, err := b.Config(name)
	if err != nil {
		glog.Fatal(err)
	}
	return clientConfig
}

func (b SimpleControllerClientBuilder) Client(name string) (clientset.Interface, error) {
	clientConfig, err := b.Config(name)
	if err != nil {
		return nil, err
	}
	return clientset.NewForConfig(clientConfig)
}

func (b SimpleControllerClientBuilder) ClientOrDie(name string) clientset.Interface {
	client, err := b.Client(name)
	if err != nil {
		glog.Fatal(err)
	}
	return client
}

func (b SimpleControllerClientBuilder) ClientGoClient(name string) (clientgoclientset.Interface, error) {
	clientConfig, err := b.Config(name)
	if err != nil {
		return nil, err
	}
	return clientgoclientset.NewForConfig(clientConfig)
}

func (b SimpleControllerClientBuilder) ClientGoClientOrDie(name string) clientgoclientset.Interface {
	client, err := b.ClientGoClient(name)
	if err != nil {
		glog.Fatal(err)
	}
	return client
}

// SAControllerClientBuilder is a ControllerClientBuilder that returns clients identifying as
// service accounts
type SAControllerClientBuilder struct {
	// ClientConfig is a skeleton config to clone and use as the basis for each controller client
	ClientConfig *restclient.Config

	// CoreClient is used to provision service accounts if needed and watch for their associated tokens
	// to construct a controller client
	CoreClient v1core.CoreV1Interface

	// AuthenticationClient is used to check API tokens to make sure they are valid before
	// building a controller client from them
	AuthenticationClient v1authentication.AuthenticationV1Interface

	// Namespace is the namespace used to host the service accounts that will back the
	// controllers.  It must be highly privileged namespace which normal users cannot inspect.
	Namespace string
}

func (b SAControllerClientBuilder) GetConfig() restclient.Config {
	return *b.ClientConfig
}

// config returns a complete clientConfig for constructing clients.  This is separate in anticipation of composition
// which means that not all clientsets are known here
func (b SAControllerClientBuilder) Config(name string) (*restclient.Config, error) {
	glog.V(1).Infof("0.sacontroller client builder ... %s", name)

	sa, err := b.getOrCreateServiceAccount(name)
	if err != nil {
		return nil, err
	}

	glog.V(1).Infof("1.sacontroller client builder ... %#v", sa)

	var clientConfig *restclient.Config

	time.Sleep(2 * time.Second)

	lw := &cache.ListWatch{
		ListFunc: func(options metav1.ListOptions) (runtime.Object, error) {
			options.FieldSelector = fields.SelectorFromSet(map[string]string{api.SecretTypeField: string(v1.SecretTypeServiceAccountToken)}).String()
			return b.CoreClient.Secrets(b.Namespace).List(options)
		},
		WatchFunc: func(options metav1.ListOptions) (watch.Interface, error) {
			options.FieldSelector = fields.SelectorFromSet(map[string]string{api.SecretTypeField: string(v1.SecretTypeServiceAccountToken)}).String()
			return b.CoreClient.Secrets(b.Namespace).Watch(options)
		},
	}

	glog.V(1).Infof("client builder lw...")
	_, err = cache.ListWatchUntil(30*time.Second, lw,
		func(event watch.Event) (bool, error) {
			glog.V(1).Infof("client builder lw waiting...")

			switch event.Type {
			case watch.Deleted:
				return false, nil
			case watch.Error:
				return false, fmt.Errorf("error watching")
			case watch.Added, watch.Modified:
				secret, ok := event.Object.(*v1.Secret)
				glog.V(1).Infof("sacontroller watch added modified ...")
				if !ok {
					return false, fmt.Errorf("unexpected object type: %T", event.Object)
				}
				glog.V(1).Infof("sacontroller serviceacccount. is aservice account ...")
				if !serviceaccount.IsServiceAccountToken(secret, sa) {
					glog.V(1).Infof("sacontroller serviceacccount. is NOT aservice account ...")
					return false, nil
				}
				glog.V(1).Infof("sacontroller serviceacccount. check account token key ...")
				if len(secret.Data[v1.ServiceAccountTokenKey]) == 0 {
					glog.V(1).Infof("sacontroller serviceacccount. NOT check account token key ...")
					return false, nil
				}
				glog.V(1).Infof("sacontroller serviceacccount. validConfig...")
				validConfig, valid, err := b.getAuthenticatedConfig(sa, string(secret.Data[v1.ServiceAccountTokenKey]))
				glog.V(1).Infof("sacontroller serviceacccount. validConfig done...")
				if err != nil {
					glog.Warningf("error validating API token for %s/%s in secret %s: %v", sa.Name, sa.Metadata["origin"], secret.Name, err)
					// continue watching for good tokens
					return false, nil
				}
				if !valid {
					glog.Warningf("secret %s contained an invalid API token for %s/%s", secret.Name, sa.Name, sa.Metadata["origin"])
					// try to delete the secret containing the invalid token
					if err := b.CoreClient.Secrets(secret.Metadata["origin"]).Delete(secret.Name, &metav1.DeleteOptions{}); err != nil && !apierrors.IsNotFound(err) {
						glog.Warningf("error deleting secret %s containing invalid API token for %s/%s: %v", secret.Name, sa.Name, sa.Metadata["origin"], err)
					}
					// continue watching for good tokens
					return false, nil
				}
				clientConfig = validConfig
				return true, nil

			default:
				//	return false, fmt.Errorf("unexpected event type: %v", event.Type)
				return false, nil
			}
		})

	glog.V(1).Infof("---- error is %#v", err)
	err = nil
	if err != nil {
		return nil, fmt.Errorf("unable to get token for service account: %v", err)
	}

	return clientConfig, nil
}

func (b SAControllerClientBuilder) getOrCreateServiceAccount(name string) (*v1.ServiceAccount, error) {
	glog.V(1).Infof("get or create service account %s %#v ", b.Namespace, name)

	sa, err := b.CoreClient.ServiceAccounts(b.Namespace).Get(name, metav1.GetOptions{})

	if err == nil && sa != nil {
		return sa, nil
	}
	if !apierrors.IsNotFound(err) {
		return nil, err
	}

	// Create the namespace if we can't verify it exists.
	// Tolerate errors, since we don't know whether this component has namespace creation permissions.
	if _, err := b.CoreClient.Namespaces().Get(b.Namespace, metav1.GetOptions{}); err != nil {
		b.CoreClient.Namespaces().Create(&v1.Namespace{ObjectMeta: metav1.ObjectMeta{Name: b.Namespace}})
	}
	// Create the service account
	//sa, err = b.CoreClient.ServiceAccounts(b.Namespace).Create(&v1.ServiceAccount{ObjectMeta: metav1.ObjectMeta{Namespace: b.Namespace, Name: name}})
	ss := &v1.ServiceAccount{
		ObjectMeta: NewObject(name),
		Secrets:    []v1.ObjectReference{},
		Metadata:   map[string]string{"origin": b.Namespace},
	}

	sa, err = b.CoreClient.ServiceAccounts(b.Namespace).Create(ss)
	if apierrors.IsAlreadyExists(err) {
		// If we're racing to init and someone else already created it, re-fetch
		return b.CoreClient.ServiceAccounts(b.Namespace).Get(name, metav1.GetOptions{})
	}
	return sa, err
}

func NewObject(name string) metav1.ObjectMeta {
	del := int64(2)
	block := true
	obj := &metav1.ObjectMeta{
		Namespace: "",
		//UserId:      "",
		ClusterName: "",
		Name:        name,
		Annotations: map[string]string{"rioos.io/serviceaccount": "job"},
		Labels:      map[string]string{"group": "development"},
		DeletionGracePeriodSeconds: &del,
	}
	// obj.Initializers = &metav1.Initializers{}
	obj.Finalizers = []string{}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion:         "v1",
			Kind:               "ServiceAccount",
			UID:                "",
			Name:               "",
			BlockOwnerDeletion: &block,
		},
	})
	return *obj
}

func (b SAControllerClientBuilder) getAuthenticatedConfig(sa *v1.ServiceAccount, token string) (*restclient.Config, bool, error) {
	glog.V(1).Infof("sacontroller serviceacccount. Username generation...")
	username := apiserverserviceaccount.MakeUsername(sa.Metadata["origin"], sa.Name)
	glog.V(1).Infof("sacontroller serviceacccount. Username-%s", username)
	clientConfig := restclient.AnonymousClientConfig(b.ClientConfig)

	clientConfig.BearerToken = token
	clientConfig.ServiceAccountName = sa.Name
	restclient.AddUserAgent(clientConfig, username)

	glog.V(1).Infof("sacontroller serviceacccount. Clientconfig...")
	// Try token review first
	tokenReview := &v1authenticationapi.TokenReview{Spec: v1authenticationapi.TokenReviewSpec{Token: token}}
	glog.V(1).Infof("sacontroller Token review..%#v", tokenReview)
	if tokenResult, err := b.AuthenticationClient.TokenReviews().Create(tokenReview); err == nil {
		glog.V(1).Infof("sacontroller Token review Result success.")
		if !tokenResult.Status.Authenticated {
			glog.Warningf("Token for %s/%s did not authenticate correctly", sa.Name, sa.Metadata["origin"])
			return nil, false, nil
		}

		glog.V(1).Infof("sacontroller Token review Result Authentication success.")

		if tokenResult.Status.User.Username != username {
			glog.Warningf("Token for %s/%s authenticated as unexpected username: %s", sa.Name, sa.Metadata["origin"], tokenResult.Status.User.Username)
			return nil, false, nil
		}

		glog.V(1).Infof("Verified credential for %s/%s", sa.Name, sa.Metadata["origin"])
		glog.V(1).Infof("Verified client config %#v", clientConfig)
		return clientConfig, true, nil
	}

	// If we couldn't run the token review, the API might be disabled or we might not have permission.
	// Try to make a request to /apis with the token. If we get a 401 we should consider the token invalid.
	clientConfigCopy := *clientConfig
	clientConfigCopy.NegotiatedSerializer = api.Codecs
	client, err := restclient.UnversionedRESTClientFor(&clientConfigCopy)
	if err != nil {
		return nil, false, err
	}
	err = client.Get().AbsPath("/api").Do().Error()
	if apierrors.IsUnauthorized(err) {
		glog.Warningf("Token for %s/%s did not authenticate correctly: %v", sa.Name, sa.Metadata["origin"], err)
		return nil, false, nil
	}

	return clientConfig, true, nil
}

func (b SAControllerClientBuilder) ConfigOrDie(name string) *restclient.Config {
	clientConfig, err := b.Config(name)
	if err != nil {
		glog.Fatal(err)
	}
	return clientConfig
}

func (b SAControllerClientBuilder) Client(name string) (clientset.Interface, error) {
	glog.V(1).Infof("---- SAcontroller client")
	clientConfig, err := b.Config(name)
	if err != nil {
		return nil, err
	}
	return clientset.NewForConfig(clientConfig)
}

func (b SAControllerClientBuilder) ClientOrDie(name string) clientset.Interface {
	client, err := b.Client(name)
	glog.V(1).Infof("-------- SAcontroller client: %s", name)
	if err != nil {
		glog.Fatal(err)
	}
	return client
}

func (b SAControllerClientBuilder) ClientGoClient(name string) (clientgoclientset.Interface, error) {
	clientConfig, err := b.Config(name)
	if err != nil {
		return nil, err
	}
	return clientgoclientset.NewForConfig(clientConfig)
}

func (b SAControllerClientBuilder) ClientGoClientOrDie(name string) clientgoclientset.Interface {
	client, err := b.ClientGoClient(name)
	if err != nil {
		glog.Fatal(err)
	}
	return client
}

// UserAccountClientBuilder is a ControllerClientBuilder that returns clients identifying as
// user accounts
type UserAccountClientBuilder struct {
	// ClientConfig is a skeleton config to clone and use as the basis for each controller client
	ClientConfig *restclient.Config

	// CoreClient is used to provision service accounts if needed and watch for their associated tokens
	// to construct a controller client
	CoreClient v1core.CoreV1Interface

	// AuthenticationClient is used to check API tokens to make sure they are valid before
	// building a controller client from them
	AuthenticationClient v1authentication.AuthenticationV1Interface

	// Namespace is the namespace used to host the service accounts that will back the
	// controllers.  It must be highly privileged namespace which normal users cannot inspect.
	Namespace string
}

func (b UserAccountClientBuilder) GetConfig() restclient.Config {
	return *b.ClientConfig
}

// config returns a complete clientConfig for constructing clients.  This is separate in anticipation of composition
// which means that not all clientsets are known here
func (b UserAccountClientBuilder) Config(username string, password string) (*restclient.Config, error) {
	glog.V(1).Infof("0.useraccount client builder ... %s", username)

	sa, err := b.getUserAccount(username, password)
	if err != nil {
		return nil, err
	}

	glog.V(1).Infof("1.UserAccount client builder ... %#v", sa)

	var clientConfig *restclient.Config

	clientConfig, valid, err := b.getAuthenticatedConfig(sa)

	if !valid {
		glog.Warningf("account %s contained an invalid API token for %s", sa.Name, sa.Token)

		// continue watching for good tokens
		return clientConfig, nil
	}

	return clientConfig, nil
}

func (b UserAccountClientBuilder) getAuthenticatedConfig(sa *v1.Account) (*restclient.Config, bool, error) {

	glog.V(1).Infof("useraccount Username-%s", sa.Email)
	clientConfig := restclient.AnonymousClientConfig(b.ClientConfig)

	clientConfig.BearerToken = sa.Token
	clientConfig.UserAccountEmail = sa.Email
	restclient.AddUserAgent(clientConfig, sa.Email)

	glog.V(1).Infof("useraccount Clientconfig...")

	// If we couldn't run the token review, the API might be disabled or we might not have permission.
	// Try to make a request to /apis with the token. If we get a 401 we should consider the token invalid.
	clientConfigCopy := *clientConfig
	clientConfigCopy.NegotiatedSerializer = api.Codecs
	client, err := restclient.UnversionedRESTClientFor(&clientConfigCopy)
	if err != nil {
		return nil, false, err
	}
	err = client.Get().AbsPath("/api").Do().Error()
	if apierrors.IsUnauthorized(err) {
		glog.Warningf("Token for %s/%s did not authenticate correctly: %v", sa.Name, sa.Metadata["origin"], err)
		return nil, false, nil
	}

	return clientConfig, true, nil
}

func (b UserAccountClientBuilder) getUserAccount(username string, password string) (*v1.Account, error) {
	glog.V(1).Infof("get user account %s %#v ", b.Namespace, username)

	// Create the user account object
	ss := &v1.Account{
		Email:    username,
		Password: password,
	}

	sa, err := b.CoreClient.Accounts().Authenticate(ss)

	if err == nil && sa != nil {
		return sa, nil
	}

	if !apierrors.IsNotFound(err) {
		return nil, err
	}

	return sa, err
}

func (b UserAccountClientBuilder) ConfigOrDie(username string, password string) *restclient.Config {
	clientConfig, err := b.Config(username, password)
	if err != nil {
		glog.Fatal(err)
	}
	return clientConfig
}

func (b UserAccountClientBuilder) Client(username string, password string) (clientset.Interface, error) {
	glog.V(1).Infof("---- UserAccount client")
	clientConfig, err := b.Config(username, password)
	if err != nil {
		return nil, err
	}
	return clientset.NewForConfig(clientConfig)
}

func (b UserAccountClientBuilder) ClientOrDie(username string, password string) clientset.Interface {
	client, err := b.Client(username, password)
	glog.V(1).Infof("-------- UserAccount client: %s", username)
	if err != nil {
		glog.Fatal(err)
	}
	return client
}

func (b UserAccountClientBuilder) ClientGoClient(username string, password string) (clientgoclientset.Interface, error) {
	clientConfig, err := b.Config(username, password)
	if err != nil {
		return nil, err
	}
	return clientgoclientset.NewForConfig(clientConfig)
}

func (b UserAccountClientBuilder) ClientGoClientOrDie(username string, password string) clientgoclientset.Interface {
	client, err := b.ClientGoClient(username, password)
	if err != nil {
		glog.Fatal(err)
	}
	return client
}

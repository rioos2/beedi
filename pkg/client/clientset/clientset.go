// Copyright (c) 2018 Rio Advancement Inc.

package clientset

import (
	//"fmt"
	glog "github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/beautify"
	admissionregistrationv1alpha1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/admissionregistration/v1alpha1"
	authenticationv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authentication/v1"
	authorizationv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authorization/v1"
	autoscalingv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1"
	batchv2 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/batch/v2"
	buildv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
	certificatesv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/certificates/v1beta1"
	corev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	dc "gitlab.com/rioos/beedi/pkg/client/clientset/typed/datacenter/v1"
	extensionsv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/extensions/v1beta1"
	jobv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/job/v1"
	networkingv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/networking/v1"
	policyv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/policy/v1beta1"
	rbacv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/rbac/v1beta1"
	settingsv1alpha1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/settings/v1alpha1"
	storagev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/storage/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	discovery "gitlab.com/rioos/beedi/rio.io/client-go/discovery"
	flowcontrol "gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

type Interface interface {
	Discovery() discovery.DiscoveryInterface
	AdmissionregistrationV1alpha1() admissionregistrationv1alpha1.AdmissionregistrationV1alpha1Interface
	// Deprecated: please explicitly pick a version if possible.
	Admissionregistration() admissionregistrationv1alpha1.AdmissionregistrationV1alpha1Interface

	AuthenticationV1() authenticationv1.AuthenticationV1Interface
	// Deprecated: please explicitly pick a version if possible.
	Authentication() authenticationv1.AuthenticationV1Interface

	AuthorizationV1() authorizationv1.AuthorizationV1Interface
	// Deprecated: please explicitly pick a version if possible.
	Authorization() authorizationv1.AuthorizationV1Interface

	// Deprecated: please explicitly pick a version if possible.
	Autoscalingv1() autoscalingv1.Autoscalingv1Interface
	// Deprecated: please explicitly pick a version if possible.
	Batchv2() batchv2.Batchv2Interface
	CertificatesV1beta1() certificatesv1beta1.CertificatesV1beta1Interface
	// Deprecated: please explicitly pick a version if possible.
	Certificates() certificatesv1beta1.CertificatesV1beta1Interface
	CoreV1() corev1.CoreV1Interface
	// Deprecated: please explicitly pick a version if possible.
	Core() corev1.CoreV1Interface
	ExtensionsV1beta1() extensionsv1beta1.ExtensionsV1beta1Interface
	// Deprecated: please explicitly pick a version if possible.
	Extensions() extensionsv1beta1.ExtensionsV1beta1Interface
	NetworkingV1() networkingv1.NetworkingV1Interface
	// Deprecated: please explicitly pick a version if possible.
	Networking() networkingv1.NetworkingV1Interface
	PolicyV1beta1() policyv1beta1.PolicyV1beta1Interface
	// Deprecated: please explicitly pick a version if possible.
	Policy() policyv1beta1.PolicyV1beta1Interface
	RbacV1beta1() rbacv1beta1.RbacV1beta1Interface
	// Deprecated: please explicitly pick a version if possible.
	Rbac() rbacv1beta1.RbacV1beta1Interface
	SettingsV1alpha1() settingsv1alpha1.SettingsV1alpha1Interface
	// Deprecated: please explicitly pick a version if possible.
	Settings() settingsv1alpha1.SettingsV1alpha1Interface
	StorageV1() storagev1.StorageV1Interface
	// Deprecated: please explicitly pick a version if possible.
	Storage() storagev1.StorageV1Interface

	BuildV1() buildv1.BuildV1Interface

	JobV1() jobv1.JobV1Interface

	DatacenterV1() dc.DatacenterV1Interface
	IsNil() bool
}

// Clientset contains the clients for groups. Each group has exactly one
// version included in a Clientset.
type Clientset struct {
	*discovery.DiscoveryClient
	*admissionregistrationv1alpha1.AdmissionregistrationV1alpha1Client
	*authenticationv1.AuthenticationV1Client
	*authorizationv1.AuthorizationV1Client
	*autoscalingv1.Autoscalingv1Client
	*batchv2.Batchv2Client
	*certificatesv1beta1.CertificatesV1beta1Client
	*corev1.CoreV1Client
	*extensionsv1beta1.ExtensionsV1beta1Client
	*networkingv1.NetworkingV1Client
	*policyv1beta1.PolicyV1beta1Client
	*rbacv1beta1.RbacV1beta1Client
	*settingsv1alpha1.SettingsV1alpha1Client
	*storagev1.StorageV1Client
	*buildv1.BuildV1Client
	*jobv1.JobV1Client
	*dc.DatacenterV1Client
}

func (c *Clientset) IsNil() bool {
	return c == nil
}

// AdmissionregistrationV1alpha1 retrieves the AdmissionregistrationV1alpha1Client
func (c *Clientset) AdmissionregistrationV1alpha1() admissionregistrationv1alpha1.AdmissionregistrationV1alpha1Interface {
	if c == nil {
		return nil
	}
	return c.AdmissionregistrationV1alpha1Client
}

// Deprecated: Admissionregistration retrieves the default version of AdmissionregistrationClient.
// Please explicitly pick a version.
func (c *Clientset) Admissionregistration() admissionregistrationv1alpha1.AdmissionregistrationV1alpha1Interface {
	if c == nil {
		return nil
	}
	return c.AdmissionregistrationV1alpha1Client
}

// AuthenticationV1 retrieves the AuthenticationV1Client
func (c *Clientset) AuthenticationV1() authenticationv1.AuthenticationV1Interface {
	if c == nil {
		return nil
	}
	return c.AuthenticationV1Client
}

// Deprecated: Authentication retrieves the default version of AuthenticationClient.
// Please explicitly pick a version.
func (c *Clientset) Authentication() authenticationv1.AuthenticationV1Interface {
	if c == nil {
		return nil
	}
	return c.AuthenticationV1Client
}

// AuthorizationV1 retrieves the AuthorizationV1Client
func (c *Clientset) AuthorizationV1() authorizationv1.AuthorizationV1Interface {
	if c == nil {
		return nil
	}
	return c.AuthorizationV1Client
}

// Deprecated: Authorization retrieves the default version of AuthorizationClient.
// Please explicitly pick a version.
func (c *Clientset) Authorization() authorizationv1.AuthorizationV1Interface {
	if c == nil {
		return nil
	}
	return c.AuthorizationV1Client
}

// Autoscalingv2 retrieves the Autoscalingv2Client
func (c *Clientset) Autoscalingv1() autoscalingv1.Autoscalingv1Interface {
	if c == nil {
		return nil
	}
	return c.Autoscalingv1Client
}

// Batchv2 retrieves the Batchv2Client
func (c *Clientset) Batchv2() batchv2.Batchv2Interface {
	if c == nil {
		return nil
	}
	return c.Batchv2Client
}

// CertificatesV1beta1 retrieves the CertificatesV1beta1Client
func (c *Clientset) CertificatesV1beta1() certificatesv1beta1.CertificatesV1beta1Interface {
	if c == nil {
		return nil
	}
	return c.CertificatesV1beta1Client
}

// Deprecated: Certificates retrieves the default version of CertificatesClient.
// Please explicitly pick a version.
func (c *Clientset) Certificates() certificatesv1beta1.CertificatesV1beta1Interface {
	if c == nil {
		return nil
	}
	return c.CertificatesV1beta1Client
}

// CoreV1 retrieves the CoreV1Client
func (c *Clientset) CoreV1() corev1.CoreV1Interface {
	if c == nil {
		return nil
	}
	return c.CoreV1Client
}

// Deprecated: Core retrieves the default version of CoreClient.
// Please explicitly pick a version.
func (c *Clientset) Core() corev1.CoreV1Interface {
	if c == nil {
		return nil
	}
	return c.CoreV1Client
}

// ExtensionsV1beta1 retrieves the ExtensionsV1beta1Client
func (c *Clientset) ExtensionsV1beta1() extensionsv1beta1.ExtensionsV1beta1Interface {
	if c == nil {
		return nil
	}
	return c.ExtensionsV1beta1Client
}

// Deprecated: Extensions retrieves the default version of ExtensionsClient.
// Please explicitly pick a version.
func (c *Clientset) Extensions() extensionsv1beta1.ExtensionsV1beta1Interface {
	if c == nil {
		return nil
	}
	return c.ExtensionsV1beta1Client
}

// NetworkingV1 retrieves the NetworkingV1Client
func (c *Clientset) NetworkingV1() networkingv1.NetworkingV1Interface {
	if c == nil {
		return nil
	}
	return c.NetworkingV1Client
}

// Deprecated: Networking retrieves the default version of NetworkingClient.
// Please explicitly pick a version.
func (c *Clientset) Networking() networkingv1.NetworkingV1Interface {
	if c == nil {
		return nil
	}
	return c.NetworkingV1Client
}

// PolicyV1beta1 retrieves the PolicyV1beta1Client
func (c *Clientset) PolicyV1beta1() policyv1beta1.PolicyV1beta1Interface {
	if c == nil {
		return nil
	}
	return c.PolicyV1beta1Client
}

// Deprecated: Policy retrieves the default version of PolicyClient.
// Please explicitly pick a version.
func (c *Clientset) Policy() policyv1beta1.PolicyV1beta1Interface {
	if c == nil {
		return nil
	}
	return c.PolicyV1beta1Client
}

// RbacV1beta1 retrieves the RbacV1beta1Client
func (c *Clientset) RbacV1beta1() rbacv1beta1.RbacV1beta1Interface {
	if c == nil {
		return nil
	}
	return c.RbacV1beta1Client
}

// Deprecated: Rbac retrieves the default version of RbacClient.
// Please explicitly pick a version.
func (c *Clientset) Rbac() rbacv1beta1.RbacV1beta1Interface {
	if c == nil {
		return nil
	}
	return c.RbacV1beta1Client
}

// SettingsV1alpha1 retrieves the SettingsV1alpha1Client
func (c *Clientset) SettingsV1alpha1() settingsv1alpha1.SettingsV1alpha1Interface {
	if c == nil {
		return nil
	}
	return c.SettingsV1alpha1Client
}

// Deprecated: Settings retrieves the default version of SettingsClient.
// Please explicitly pick a version.
func (c *Clientset) Settings() settingsv1alpha1.SettingsV1alpha1Interface {
	if c == nil {
		return nil
	}
	return c.SettingsV1alpha1Client
}

// StorageV1 retrieves the StorageV1Client
func (c *Clientset) StorageV1() storagev1.StorageV1Interface {
	if c == nil {
		return nil
	}
	return c.StorageV1Client
}

// BuildV1 retrieves the BuildV1Client
func (c *Clientset) BuildV1() buildv1.BuildV1Interface {
	if c == nil {
		return nil
	}
	return c.BuildV1Client
}

// Deprecated: Storage retrieves the default version of StorageClient.
// Please explicitly pick a version.
func (c *Clientset) Storage() storagev1.StorageV1Interface {
	if c == nil {
		return nil
	}
	return c.StorageV1Client
}

// Deprecated: Datacenter retrieves the default version of DatacenterClient.
// Please explicitly pick a version.
func (c *Clientset) DatacenterV1() dc.DatacenterV1Interface {
	if c == nil {
		return nil
	}
	return c.DatacenterV1Client
}

func (c *Clientset) JobV1() jobv1.JobV1Interface {
	if c == nil {
		return nil
	}
	return c.JobV1Client
}

// Discovery retrieves the DiscoveryClient
func (c *Clientset) Discovery() discovery.DiscoveryInterface {
	if c == nil {
		return nil
	}
	return c.DiscoveryClient
}

// NewForConfig creates a new Clientset for the given config.
func NewForConfig(c *rest.Config) (*Clientset, error) {
	glog.V(1).Infof("----------------- NewForConfig %#v", c)
	if c == nil {
		msg := "Is your **rioos-controller-manager** running ? Must have a [secret] for authentication with the API server. This is generated automatically when **rioos-controller-manager** is started."
		glog.Fatal(beautify.Colorfy(msg, "red", "", "bold"))
	}
	configShallowCopy := *c
	if configShallowCopy.RateLimiter == nil && configShallowCopy.QPS > 0 {
		configShallowCopy.RateLimiter = flowcontrol.NewTokenBucketRateLimiter(configShallowCopy.QPS, configShallowCopy.Burst)
	}
	var cs Clientset
	var err error
	cs.AdmissionregistrationV1alpha1Client, err = admissionregistrationv1alpha1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.AuthenticationV1Client, err = authenticationv1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}

	cs.AuthorizationV1Client, err = authorizationv1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}

	cs.Autoscalingv1Client, err = autoscalingv1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.Batchv2Client, err = batchv2.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.CertificatesV1beta1Client, err = certificatesv1beta1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.CoreV1Client, err = corev1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.ExtensionsV1beta1Client, err = extensionsv1beta1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.NetworkingV1Client, err = networkingv1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.PolicyV1beta1Client, err = policyv1beta1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.RbacV1beta1Client, err = rbacv1beta1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.SettingsV1alpha1Client, err = settingsv1alpha1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.StorageV1Client, err = storagev1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.BuildV1Client, err = buildv1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}

	cs.DatacenterV1Client, err = dc.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.JobV1Client, err = jobv1.NewForConfig(&configShallowCopy)
	if err != nil {
		return nil, err
	}
	cs.DiscoveryClient, err = discovery.NewDiscoveryClientForConfig(&configShallowCopy)
	if err != nil {
		glog.Errorf("failed to create the DiscoveryClient: %v", err)
		return nil, err
	}
	return &cs, nil
}

// NewForConfigOrDie creates a new Clientset for the given config and
// panics if there is an error in the config.
func NewForConfigOrDie(c *rest.Config) *Clientset {
	var cs Clientset
	cs.AdmissionregistrationV1alpha1Client = admissionregistrationv1alpha1.NewForConfigOrDie(c)
	cs.AuthenticationV1Client = authenticationv1.NewForConfigOrDie(c)
	cs.AuthorizationV1Client = authorizationv1.NewForConfigOrDie(c)
	cs.Autoscalingv1Client = autoscalingv1.NewForConfigOrDie(c)
	cs.Batchv2Client = batchv2.NewForConfigOrDie(c)
	cs.CertificatesV1beta1Client = certificatesv1beta1.NewForConfigOrDie(c)
	cs.CoreV1Client = corev1.NewForConfigOrDie(c)
	cs.ExtensionsV1beta1Client = extensionsv1beta1.NewForConfigOrDie(c)
	cs.NetworkingV1Client = networkingv1.NewForConfigOrDie(c)
	cs.PolicyV1beta1Client = policyv1beta1.NewForConfigOrDie(c)
	cs.RbacV1beta1Client = rbacv1beta1.NewForConfigOrDie(c)
	cs.SettingsV1alpha1Client = settingsv1alpha1.NewForConfigOrDie(c)
	cs.StorageV1Client = storagev1.NewForConfigOrDie(c)
	cs.BuildV1Client = buildv1.NewForConfigOrDie(c)
	cs.JobV1Client = jobv1.NewForConfigOrDie(c)
	cs.DatacenterV1Client = dc.NewForConfigOrDie(c)

	cs.DiscoveryClient = discovery.NewDiscoveryClientForConfigOrDie(c)
	return &cs
}

// New creates a new Clientset for the given RESTClient.
func New(c rest.Interface) *Clientset {
	var cs Clientset
	cs.AdmissionregistrationV1alpha1Client = admissionregistrationv1alpha1.New(c)
	cs.AuthenticationV1Client = authenticationv1.New(c)
	cs.AuthorizationV1Client = authorizationv1.New(c)
	cs.Autoscalingv1Client = autoscalingv1.New(c)
	cs.Batchv2Client = batchv2.New(c)
	cs.CertificatesV1beta1Client = certificatesv1beta1.New(c)
	cs.CoreV1Client = corev1.New(c)
	cs.ExtensionsV1beta1Client = extensionsv1beta1.New(c)
	cs.NetworkingV1Client = networkingv1.New(c)
	cs.PolicyV1beta1Client = policyv1beta1.New(c)
	cs.RbacV1beta1Client = rbacv1beta1.New(c)
	cs.SettingsV1alpha1Client = settingsv1alpha1.New(c)
	cs.StorageV1Client = storagev1.New(c)
	cs.BuildV1Client = buildv1.New(c)
	cs.JobV1Client = jobv1.New(c)
	cs.DatacenterV1Client = dc.New(c)

	cs.DiscoveryClient = discovery.NewDiscoveryClient(c)
	return &cs
}

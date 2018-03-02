// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	admissionregistrationv1alpha1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/admissionregistration/v1alpha1"
	fakeadmissionregistrationv1alpha1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/admissionregistration/v1alpha1/fake"
	authenticationv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authentication/v1"
	fakeauthenticationv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authentication/v1/fake"
	authorizationv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authorization/v1"
	fakeauthorizationv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authorization/v1/fake"
	autoscalingv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1"
	fakeautoscalingv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1/fake"
	//	autoscalingv2 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1"
	//	fakeautoscalingv2 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/autoscaling/v1/fake"
	batchv2 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/batch/v2"
	fakebatchv2 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/batch/v2/fake"
	buildv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
	fakebuildv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1/fake"
	certificatesv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/certificates/v1beta1"
	fakecertificatesv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/certificates/v1beta1/fake"
	corev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	fakecorev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1/fake"
	dcv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/datacenter/v1"
	fakedcv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/datacenter/v1/fake"
	extensionsv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/extensions/v1beta1"
	fakeextensionsv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/extensions/v1beta1/fake"
	jobv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/job/v1"
	fakejobv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/job/v1/fake"
	networkingv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/networking/v1"
	fakenetworkingv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/networking/v1/fake"
	policyv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/policy/v1beta1"
	fakepolicyv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/policy/v1beta1/fake"
	rbacv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/rbac/v1beta1"
	fakerbacv1beta1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/rbac/v1beta1/fake"
	settingsv1alpha1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/settings/v1alpha1"
	fakesettingsv1alpha1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/settings/v1alpha1/fake"
	storagev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/storage/v1"
	fakestoragev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/storage/v1/fake"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/watch"
	"gitlab.com/rioos/beedi/rio.io/client-go/discovery"
	fakediscovery "gitlab.com/rioos/beedi/rio.io/client-go/discovery/fake"
	"gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

// NewSimpleClientset returns a clientset that will respond with the provided objects.
// It's backed by a very simple object tracker that processes creates, updates and deletions as-is,
// without applying any validations and/or defaults. It shouldn't be considered a replacement
// for a real clientset and is mostly useful in simple unit tests.
func NewSimpleClientset(objects ...runtime.Object) *Clientset {
	o := testing.NewObjectTracker(scheme, codecs.UniversalDecoder())
	for _, obj := range objects {
		if err := o.Add(obj); err != nil {
			panic(err)
		}
	}

	fakePtr := testing.Fake{}
	fakePtr.AddReactor("*", "*", testing.ObjectReaction(o))

	fakePtr.AddWatchReactor("*", testing.DefaultWatchReactor(watch.NewFake(), nil))

	return &Clientset{fakePtr}
}

// Clientset implements clientset.Interface. Meant to be embedded into a
// struct to get a default implementation. This makes faking out just the method
// you want to test easier.
type Clientset struct {
	testing.Fake
}

func (c *Clientset) Discovery() discovery.DiscoveryInterface {
	return &fakediscovery.FakeDiscovery{Fake: &c.Fake}
}

var _ clientset.Interface = &Clientset{}

func (c *Clientset) IsNil() bool {
	return c == nil
}

// AdmissionregistrationV1alpha1 retrieves the AdmissionregistrationV1alpha1Client
func (c *Clientset) AdmissionregistrationV1alpha1() admissionregistrationv1alpha1.AdmissionregistrationV1alpha1Interface {
	return &fakeadmissionregistrationv1alpha1.FakeAdmissionregistrationV1alpha1{Fake: &c.Fake}
}

// Admissionregistration retrieves the AdmissionregistrationV1alpha1Client
func (c *Clientset) Admissionregistration() admissionregistrationv1alpha1.AdmissionregistrationV1alpha1Interface {
	return &fakeadmissionregistrationv1alpha1.FakeAdmissionregistrationV1alpha1{Fake: &c.Fake}
}

// AuthenticationV1 retrieves the AuthenticationV1Client
func (c *Clientset) AuthenticationV1() authenticationv1.AuthenticationV1Interface {
	return &fakeauthenticationv1.FakeAuthenticationV1{Fake: &c.Fake}
}

// Authentication retrieves the AuthenticationV1Client
func (c *Clientset) Authentication() authenticationv1.AuthenticationV1Interface {
	return &fakeauthenticationv1.FakeAuthenticationV1{Fake: &c.Fake}
}

// AuthorizationV1 retrieves the AuthorizationV1Client
func (c *Clientset) AuthorizationV1() authorizationv1.AuthorizationV1Interface {
	return &fakeauthorizationv1.FakeAuthorizationV1{Fake: &c.Fake}
}

// Authorization retrieves the AuthorizationV1Client
func (c *Clientset) Authorization() authorizationv1.AuthorizationV1Interface {
	return &fakeauthorizationv1.FakeAuthorizationV1{Fake: &c.Fake}
}

// AutoscalingV1 retrieves the AutoscalingV1Client
//func (c *Clientset) AutoscalingV1() autoscalingv1.AutoscalingV1Interface {
//	return &fakeautoscalingv1.FakeAutoscalingV1{Fake: &c.Fake}
//}

// Autoscaling retrieves the AutoscalingV1Client
func (c *Clientset) Autoscalingv1() autoscalingv1.Autoscalingv1Interface {
	return &fakeautoscalingv1.FakeAutoscalingv1{Fake: &c.Fake}
}

// Autoscalingv2 retrieves the Autoscalingv2Client
//func (c *Clientset) Autoscalingv2() autoscalingv2.Autoscalingv2Interface {
//	return &fakeautoscalingv2.FakeAutoscalingv2{Fake: &c.Fake}
//}

// Batchv2 retrieves the Batchv2Client
func (c *Clientset) Batchv2() batchv2.Batchv2Interface {
	return &fakebatchv2.FakeBatchv2{Fake: &c.Fake}
}

// CertificatesV1beta1 retrieves the CertificatesV1beta1Client
func (c *Clientset) CertificatesV1beta1() certificatesv1beta1.CertificatesV1beta1Interface {
	return &fakecertificatesv1beta1.FakeCertificatesV1beta1{Fake: &c.Fake}
}

// Certificates retrieves the CertificatesV1beta1Client
func (c *Clientset) Certificates() certificatesv1beta1.CertificatesV1beta1Interface {
	return &fakecertificatesv1beta1.FakeCertificatesV1beta1{Fake: &c.Fake}
}

// CoreV1 retrieves the CoreV1Client
func (c *Clientset) CoreV1() corev1.CoreV1Interface {
	return &fakecorev1.FakeCoreV1{Fake: &c.Fake}
}

// Core retrieves the CoreV1Client
func (c *Clientset) Core() corev1.CoreV1Interface {
	return &fakecorev1.FakeCoreV1{Fake: &c.Fake}
}

// Core retrieves the CoreV1Client
func (c *Clientset) BuildV1() buildv1.BuildV1Interface {
	return &fakebuildv1.FakeBuildV1{Fake: &c.Fake}
}

// Core retrieves the CoreV1Client
func (c *Clientset) Image() buildv1.BuildV1Interface {
	return &fakebuildv1.FakeBuildV1{Fake: &c.Fake}
}

// ExtensionsV1beta1 retrieves the ExtensionsV1beta1Client
func (c *Clientset) ExtensionsV1beta1() extensionsv1beta1.ExtensionsV1beta1Interface {
	return &fakeextensionsv1beta1.FakeExtensionsV1beta1{Fake: &c.Fake}
}

// Extensions retrieves the ExtensionsV1beta1Client
func (c *Clientset) Extensions() extensionsv1beta1.ExtensionsV1beta1Interface {
	return &fakeextensionsv1beta1.FakeExtensionsV1beta1{Fake: &c.Fake}
}

// NetworkingV1 retrieves the NetworkingV1Client
func (c *Clientset) NetworkingV1() networkingv1.NetworkingV1Interface {
	return &fakenetworkingv1.FakeNetworkingV1{Fake: &c.Fake}
}

// Networking retrieves the NetworkingV1Client
func (c *Clientset) Networking() networkingv1.NetworkingV1Interface {
	return &fakenetworkingv1.FakeNetworkingV1{Fake: &c.Fake}
}

// PolicyV1beta1 retrieves the PolicyV1beta1Client
func (c *Clientset) PolicyV1beta1() policyv1beta1.PolicyV1beta1Interface {
	return &fakepolicyv1beta1.FakePolicyV1beta1{Fake: &c.Fake}
}

// Policy retrieves the PolicyV1beta1Client
func (c *Clientset) Policy() policyv1beta1.PolicyV1beta1Interface {
	return &fakepolicyv1beta1.FakePolicyV1beta1{Fake: &c.Fake}
}

// RbacV1beta1 retrieves the RbacV1beta1Client
func (c *Clientset) RbacV1beta1() rbacv1beta1.RbacV1beta1Interface {
	return &fakerbacv1beta1.FakeRbacV1beta1{Fake: &c.Fake}
}

// Rbac retrieves the RbacV1beta1Client
func (c *Clientset) Rbac() rbacv1beta1.RbacV1beta1Interface {
	return &fakerbacv1beta1.FakeRbacV1beta1{Fake: &c.Fake}
}

// SettingsV1alpha1 retrieves the SettingsV1alpha1Client
func (c *Clientset) SettingsV1alpha1() settingsv1alpha1.SettingsV1alpha1Interface {
	return &fakesettingsv1alpha1.FakeSettingsV1alpha1{Fake: &c.Fake}
}

// Settings retrieves the SettingsV1alpha1Client
func (c *Clientset) Settings() settingsv1alpha1.SettingsV1alpha1Interface {
	return &fakesettingsv1alpha1.FakeSettingsV1alpha1{Fake: &c.Fake}
}

// StorageV1 retrieves the StorageV1Client
func (c *Clientset) StorageV1() storagev1.StorageV1Interface {
	return &fakestoragev1.FakeStorageV1{Fake: &c.Fake}
}

// JobV1 retrieves the JobV1Client
func (c *Clientset) JobV1() jobv1.JobV1Interface {
	return &fakejobv1.FakeJobV1{Fake: &c.Fake}
}

// DatacenterV1 retrieves the DatacenterV1Client
func (c *Clientset) DatacenterV1() dcv1.DatacenterV1Interface {
	return &fakedcv1.FakeDatacenterV1{Fake: &c.Fake}
}

// Storage retrieves the StorageV1Client
func (c *Clientset) Storage() storagev1.StorageV1Interface {
	return &fakestoragev1.FakeStorageV1{Fake: &c.Fake}
}

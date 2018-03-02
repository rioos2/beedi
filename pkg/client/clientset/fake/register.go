// Copyright (c) 2018 Rio Advancement Inc.

package fake

import (
	admissionregistrationv1alpha1 "gitlab.com/rioos/beedi/pkg/apis/admissionregistration/v1alpha1"
	authenticationv1 "gitlab.com/rioos/beedi/pkg/apis/authentication/v1"
	authorizationv1 "gitlab.com/rioos/beedi/pkg/apis/authorization/v1"
	autoscalingv1 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	//	autoscalingv2 "gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	batchv2 "gitlab.com/rioos/beedi/pkg/apis/batch/v2"
	buildv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	certificatesv1beta1 "gitlab.com/rioos/beedi/pkg/apis/certificates/v1beta1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	dcv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	extensionsv1beta1 "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	jobv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	networkingv1 "gitlab.com/rioos/beedi/pkg/apis/networking/v1"
	policyv1beta1 "gitlab.com/rioos/beedi/pkg/apis/policy/v1beta1"
	rbacv1beta1 "gitlab.com/rioos/beedi/pkg/apis/rbac/v1beta1"
	settingsv1alpha1 "gitlab.com/rioos/beedi/pkg/apis/settings/v1alpha1"
	storagev1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	v1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	runtime "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	schema "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	serializer "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/serializer"
)

var scheme = runtime.NewScheme()
var codecs = serializer.NewCodecFactory(scheme)
var parameterCodec = runtime.NewParameterCodec(scheme)

func init() {
	v1.AddToGroupVersion(scheme, schema.GroupVersion{Version: "v1"})
	AddToScheme(scheme)
}

// AddToScheme adds all types of this clientset into the given scheme. This allows composition
// of clientsets, like in:
//
//   import (
//     "gitlab.com/rioos/beedi/pkg/client/clientset"
//     clientsetscheme "gitlab.com/rioos/beedi/rio.io/client-go/riorentes/scheme"
//     aggregatorclientsetscheme "gitlab.com/rioos/beedi/rio.io/rio-aggregator/pkg/client/clientset_generated/clientset/scheme"
//   )
//
//   kclientset, _ := rioos.NewForConfig(c)
//   aggregatorclientsetscheme.AddToScheme(clientsetscheme.Scheme)
//
// After this, RawExtensions in Rioos types will serialize rio-aggregator types
// correctly.
func AddToScheme(scheme *runtime.Scheme) {
	admissionregistrationv1alpha1.AddToScheme(scheme)
	authenticationv1.AddToScheme(scheme)
	authorizationv1.AddToScheme(scheme)
	autoscalingv1.AddToScheme(scheme)
	//	autoscalingv2.AddToScheme(scheme)
	batchv2.AddToScheme(scheme)
	certificatesv1beta1.AddToScheme(scheme)
	corev1.AddToScheme(scheme)
	extensionsv1beta1.AddToScheme(scheme)
	networkingv1.AddToScheme(scheme)
	policyv1beta1.AddToScheme(scheme)
	rbacv1beta1.AddToScheme(scheme)
	settingsv1alpha1.AddToScheme(scheme)
	storagev1.AddToScheme(scheme)
	jobv1.AddToScheme(scheme)
	dcv1.AddToScheme(scheme)
	buildv1.AddToScheme(scheme)
}

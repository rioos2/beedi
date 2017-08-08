// Copyright (c) 2017 RioCorp Inc.

package fake

import (
	coreinternalversion "gitlab.com/rioos/beedi/pkg/api"
	admissionregistrationinternalversion "gitlab.com/rioos/beedi/pkg/apis/admissionregistration"
	appsinternalversion "gitlab.com/rioos/beedi/pkg/apis/apps"
	authenticationinternalversion "gitlab.com/rioos/beedi/pkg/apis/authentication"
	authorizationinternalversion "gitlab.com/rioos/beedi/pkg/apis/authorization"
	autoscalinginternalversion "gitlab.com/rioos/beedi/pkg/apis/autoscaling"
	batchinternalversion "gitlab.com/rioos/beedi/pkg/apis/batch"
	certificatesinternalversion "gitlab.com/rioos/beedi/pkg/apis/certificates"
	extensionsinternalversion "gitlab.com/rioos/beedi/pkg/apis/extensions"
	networkinginternalversion "gitlab.com/rioos/beedi/pkg/apis/networking"
	policyinternalversion "gitlab.com/rioos/beedi/pkg/apis/policy"
	rbacinternalversion "gitlab.com/rioos/beedi/pkg/apis/rbac"
	settingsinternalversion "gitlab.com/rioos/beedi/pkg/apis/settings"
	storageinternalversion "gitlab.com/rioos/beedi/pkg/apis/storage"
	v1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	runtime "k8s.io/apimachinery/pkg/runtime"
	schema "k8s.io/apimachinery/pkg/runtime/schema"
	serializer "k8s.io/apimachinery/pkg/runtime/serializer"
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
//     "k8s.io/client-go/kubernetes"
//     clientsetscheme "k8s.io/client-go/kuberentes/scheme"
//     aggregatorclientsetscheme "k8s.io/kube-aggregator/pkg/client/clientset_generated/clientset/scheme"
//   )
//
//   kclientset, _ := kubernetes.NewForConfig(c)
//   aggregatorclientsetscheme.AddToScheme(clientsetscheme.Scheme)
//
// After this, RawExtensions in Kubernetes types will serialize kube-aggregator types
// correctly.
func AddToScheme(scheme *runtime.Scheme) {
	admissionregistrationinternalversion.AddToScheme(scheme)
	coreinternalversion.AddToScheme(scheme)
	appsinternalversion.AddToScheme(scheme)
	authenticationinternalversion.AddToScheme(scheme)
	authorizationinternalversion.AddToScheme(scheme)
	autoscalinginternalversion.AddToScheme(scheme)
	batchinternalversion.AddToScheme(scheme)
	certificatesinternalversion.AddToScheme(scheme)
	extensionsinternalversion.AddToScheme(scheme)
	networkinginternalversion.AddToScheme(scheme)
	policyinternalversion.AddToScheme(scheme)
	rbacinternalversion.AddToScheme(scheme)
	settingsinternalversion.AddToScheme(scheme)
	storageinternalversion.AddToScheme(scheme)

}

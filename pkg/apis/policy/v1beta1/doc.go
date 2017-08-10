// Copyright (c) 2017 RioCorp Inc.

// +k8s:conversion-gen=gitlab.com/rioos/beedi/pkg/apis/policy
// +k8s:conversion-gen-external-types=../../../../vendor/k8s.io/api/policy/v1beta1
// +k8s:defaulter-gen=TypeMeta
// +k8s:defaulter-gen-input=../../../../vendor/k8s.io/api/policy/v1beta1

// Package policy is for any kind of policy object.  Suitable examples, even if
// they aren't all here, are policyv1beta1.PodDisruptionBudget, PodSecurityPolicy,
// NetworkPolicy, etc.
package v1beta1 // import "gitlab.com/rioos/beedi/pkg/apis/policy/v1beta1"

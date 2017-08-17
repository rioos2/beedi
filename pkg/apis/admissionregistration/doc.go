// Copyright (c) 2017 RioCorp Inc.

// +k8s:deepcopy-gen=package,register

// Package admissionregistration is the internal version of the API.
// AdmissionConfiguration and AdmissionPluginConfiguration are legacy static admission plugin configuration
// InitializerConfiguration and ExternalAdmissionHookConfiguration is for the
// new dynamic admission controller configuration.
// +groupName=admissionregistration.k8s.io
package admissionregistration // import "gitlab.com/rioos/beedi/pkg/apis/admissionregistration"

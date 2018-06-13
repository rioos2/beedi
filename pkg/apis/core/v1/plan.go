/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"strings"
)

const (
	RioOSImageURL = "rioos_sh_image_url"
)

type PlanCategory string

const (
	PlanDockerContainer PlanCategory = "container"
	PlanLibvirtImage    PlanCategory = "machine"
	PlanBlockchainImage PlanCategory = "blockchain_template"
)

var SupportedPlanCategory []PlanCategory = []PlanCategory{PlanDockerContainer, PlanLibvirtImage}

type Plan struct {
	Name string `json:"name"`

	Category PlanCategory `json:"category"`

	Version string `json:"version"`

	Description string `json:"description"`

	Icon string `json:"icon"`

	Characteristics map[string]string `json:"characteristics"`

	Ports []Port `json:"ports"`

	Environments map[string]Environment `json:"envs"`

	Volume map[string]StatefulVolume `json:stateful_volumes`

	Lifecycle *Lifecycle `json:"lifecycle"`

	Status *PlanStatus
}

type PlanFactory struct {
	metav1.TypeMeta `json:"type_meta"`

	metav1.ObjectMeta `json:"object_meta"`

	Id string `json:"id"`

	Plans []Plan `json:"plans"`

	Metadata map[string]string `json:"metadata"`
}

type StatefulVolume struct {
	Name   string      `json:"name"`
	Volume PlanVolume  `json:"volumes"`
	Mount  VolumeMount `json:volume_mounts`
}

type PlanVolume struct {
	HostPath string `json:"host_path"`
}

type PlanFactoryList struct {
	metav1.TypeMeta `json:"type_meta,inline"`

	metav1.ListMeta `json:"metadata,omitempty"`

	Items []PlanFactory `json:"items"`
}

type PlanPhase string

const (
	PlanSyncPending PlanPhase = "SyncPending"

	PlanSyncInitializing PlanPhase = "SyncInitializing"

	PlanSyncInProgress PlanPhase = "SyncInProgress"

	PlanJobInitialized PlanPhase = "JobInitialized"

	PlanReady PlanPhase = "Ready"
)

type PlanConditionType string

const (
	PlanDownloadFinish PlanConditionType = "DownloadComplete"

	PlanRegistryPush PlanConditionType = "RegistryPush"

	PlanImageReady PlanConditionType = "Ready"
)

type PlanStatus struct {
	Phase      PlanPhase       `json:"phase"`
	Message    string          `json:"message"`
	Reason     string          `json:"reason"`
	Conditions []PlanCondition `json:"conditions"`
}

type PlanCondition struct {
	Type PlanConditionType `json:"condition_type"`

	Status ConditionStatus `json:"status"`
	// +optional
	LastProbeTime string `json:"last_probe_time"`
	// +optional
	LastTransitionTime string `json:"last_transition_time"`
	// +optional
	LastUpdateTime string `json:"last_update_time"`
	// +optional
	Reason string `json:"reason"`
	// +optional
	Message string `json:"message"`
}

type Port struct {
	// Number of port to expose on the host.
	// If specified, this must be a valid port number, 0 < x < 65536.
	// If HostNetwork is specified, this must match ContainerPort.
	// Most containers do not need this.
	// +optional
	// int32
	HostPort int32 `json:"host_port,omitempty" protobuf:"varint,2,opt,name=hostPort"`
	// Number of port to expose on the pod's IP address.
	// This must be a valid port number, 0 < x < 65536.
	ContainerPort int32 `json:"container_port" protobuf:"varint,3,opt,name=containerPort"`
	// Protocol for port. Must be UDP or TCP.
	// Defaults to "TCP".
	// +optional
	Protocol Protocol `json:"protocol,omitempty" protobuf:"bytes,4,opt,name=protocol,casttype=Protocol"`
	// What host IP to bind the external port to.
	// +optional
	HostIP string `json:"host_ip,omitempty" protobuf:"bytes,5,opt,name=hostIP"`
}

func (p *PlanFactory) Match(key string) string {
	for _, plan := range p.Plans {
		if len(plan.Characteristics[key]) > 0 {
			return plan.Characteristics[key]
		}
	}
	return ""
}

func (pf *PlanFactory) ImageNameWithExtension() (result string) {
	result = pf.ImageName()
	if extension := pf.ImageExtension(); extension != "" {
		result = result + "." + extension
	}
	return
}

func (pf *PlanFactory) ImageName() (result string) {
	var image, version string
	if pf.Name != "" {
		image = pf.Name
	}

	if image == "" {
		return
	}
	result = image
	if version = pf.version(); version != "" {
		result = image + pf.imageTagConjunction() + version
	}

	return
}

func (pf *PlanFactory) DownloadUrl() string {
	return pf.Match(RioOSImageURL)
}

func (pf *PlanFactory) version() string {
	var version string
	for _, plan := range pf.Plans {
		version = plan.Version
	}
	return version
}

func (pf *PlanFactory) GetCategory() PlanCategory {
	var category PlanCategory
	for _, plan := range pf.Plans {
		category = plan.Category
	}
	return category
}

func (pf *PlanFactory) ImageExtension() string {
	extn := pf.Match(RioOSImageExtension)
	if len(extn) > 0 {
		return extn
	}
	return "img"
}

func (pf *PlanFactory) MarketImageExtension() string {
	extn := pf.Match(RioOSMarketImageExtension)
	if len(extn) > 0 {
		return extn
	}
	return "tar.gz"

}

func (pf *PlanFactory) imageTagConjunction() string {
	switch {
	case pf.isContainer():
		return ":"
	case pf.isMachine():
		return "_"
	case pf.isBlockChain():
		return "."
	}
	return "_"
}

func (pf *PlanFactory) isContainer() bool {
	for _, plan := range pf.Plans {
		if strings.Contains(string(plan.Category), "container") {
			return true
		}
	}
	return false
}

func (pf *PlanFactory) isMachine() bool {
	for _, plan := range pf.Plans {
		if strings.Contains(string(plan.Category), "machine") {
			return true
		}
	}
	return false
}

func (pf *PlanFactory) isBlockChain() bool {
	for _, plan := range pf.Plans {
		if strings.Contains(string(plan.Category), "blockchain") {
			return true
		}
	}
	return false
}

func (pf *PlanFactory) isTemplate() bool {
	for _, plan := range pf.Plans {
		if strings.Contains(string(plan.Category), "template") {
			return true
		}
	}
	return false
}

func (pf *PlanFactory) IsPhaseTrue(phase PlanPhase) (result bool) {
	for _, plan := range pf.Plans {
		if plan.Status == nil {
			return
		}
		result = (plan.Status.Phase == phase)
	}
	return
}

func (pf *PlanFactory) IsConditionTrue(scondtype PlanConditionType) (result bool) {
	for _, plan := range pf.Plans {
		if plan.Status == nil {
			return
		}
		for _, c := range plan.Status.Conditions {
			if c.Type == scondtype && c.Status == ConditionTrue {
				result = true
				return
			}
		}
	}
	return
}

func (pf *PlanFactory) diskDriver() (result string) {
	for _, plan := range pf.Plans {
		if plan.Characteristics == nil {
			return
		}
		result = plan.Characteristics[RioosDistroDiskDriver]
	}
	return
}

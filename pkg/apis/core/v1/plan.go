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
	// Name string `json:"name"`
	metav1.ObjectMeta `json:"object_meta"`

	Category PlanCategory `json:"category"`

	Version string `json:"version"`

	Description string `json:"description"`

	Icon string `json:"icon"`

	Characteristics map[string]string `json:"characteristics"`

	Ports []Port `json:"ports"`

	Environments map[string]Environment `json:"envs"`

	Volumes []StatefulVolumes `json:stateful_volumes`

	Lifecycle *Lifecycle `json:"lifecycle"`

	Status *PlanStatus

	Metadata map[string]string `json:"metadata"`
}

type PlanFactory struct {
	metav1.TypeMeta `json:"type_meta"`

	metav1.ObjectMeta `json:"object_meta"`

	Id string `json:"id"`

	Category PlanCategory `json:"category"`

	Version string `json:"version"`

	Description string `json:"description"`

	Icon string `json:"icon"`

	Plans []Plan `json:"plans"`

	Metadata map[string]string `json:"metadata"`

	Status *PlanStatus
}

type StatefulVolumes struct {
	Name              string            `json:"name"`
	Volume            PlanVolume        `json:"volumes"`
	Mount             VolumeMount       `json:volume_mounts`
	VolumeSettingsMap VolumeSettingsMap `json:settingsmap`
}

type VolumeSettingsMap struct {
	Uri         string   `json:"uri"`
	Uid         string   `json:"uid"`
	RioosBinder []string `json:"rioos_binder"`
	MapType     string   `json:"map_type"`
}

type Environment struct {
	Required string `json:"required"`
	Value    string `json:"value"`
	Editable string `json:"editable"`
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

func (pf *PlanFactory) Match(key, name string) string {
	plan := pf.getPlan(name)
	if plan.Name == name {
		if len(plan.Characteristics[key]) > 0 {
			return plan.Characteristics[key]
		}
	}
	return ""
}

func (pf *PlanFactory) ImageNameWithExtension(name string) (result string) {
	result = pf.ImageName(name)
	if extension := pf.ImageExtension(name); extension != "" {
		result = result + "." + extension
	}
	return
}

func (pf *PlanFactory) ImageName(name string) (result string) {
	var image, version string
	if name == "" {
		image = pf.Name
	} else {
		image = name
	}
	result = image
	if version = pf.version(name); version != "" {
		result = image + pf.imageTagConjunction(name) + version
	}
	return
}

func (pf *PlanFactory) version(name string) string {
	if name == "" {
		return pf.Version
	}
	return pf.getPlan(name).version()
}

func (p Plan) version() string {
	return p.Version
}

func (pf *PlanFactory) getPlan(name string) Plan {
	for _, plan := range pf.Plans {
		if name == plan.Name {
			return plan
		}
	}
	return Plan{}
}

func (pf *PlanFactory) DownloadUrl(name string) string {
	return pf.Match(RioOSImageURL, name)
}

func (status *PlanStatus) GetPlanCondition(conditionType PlanConditionType) (int, *PlanCondition) {
	if status == nil {
		return -1, nil
	}
	for i := range status.Conditions {
		if status.Conditions[i].Type == conditionType {
			return i, &status.Conditions[i]
		}
	}
	return -1, nil
}

func (status *PlanStatus) updateCondition(condition *PlanCondition) bool {
	condition.LastTransitionTime = metav1.Now().String()
	// Try to find this plan condition.
	conditionIndex, oldCondition := status.GetPlanCondition(condition.Type)

	if oldCondition == nil {
		// We are adding new plan condition.
		status.Conditions = append(status.Conditions, *condition)
		return true
	}
	// We are updating an existing condition, so we need to check if it has changed.
	if condition.Status == oldCondition.Status {
		condition.LastTransitionTime = oldCondition.LastTransitionTime
	}

	isEqual := condition.Status == oldCondition.Status &&
		condition.Reason == oldCondition.Reason &&
		condition.Message == oldCondition.Message &&
		condition.LastProbeTime == oldCondition.LastProbeTime &&
		condition.LastTransitionTime == oldCondition.LastTransitionTime

	status.Conditions[conditionIndex] = *condition
	// Return true if one of the fields have changed.
	return !isEqual
}

func (pf *PlanFactory) UpdateStatus(name string, status *PlanStatus, cond *PlanCondition) {
	if cond != nil {
		status.updateCondition(cond)
	}
	if len(name) <= 0 {
		pf.Status = status
		return
	}
	plans := []Plan{}
	plan := pf.getPlan(name)
	if name == plan.Name {
		plan.Status = status
		plans = append(plans, plan)
	}
	pf.Plans = plans
	return
}

func (pf *PlanFactory) MarketImageExtension(name string) string {
	if name != "" {
		extn := pf.Match(RioOSMarketImageExtension, name)
		if len(extn) > 0 {
			return extn
		}
	}
	return "tar.gz"
}

func (pf *PlanFactory) GetCategory(name string) PlanCategory {
	var category PlanCategory
	if name == "" {
		return pf.Category
	}
	plan := pf.getPlan(name)
	if plan.Name == name {
		category = plan.Category
	}
	return category
}

func (pf *PlanFactory) ImageExtension(name string) string {
	extn := pf.Match(RioOSImageExtension, name)
	if len(extn) > 0 {
		return extn
	}
	return "img"
}

func (pf *PlanFactory) imageTagConjunction(name string) string {
	switch {
	case pf.isContainer(name):
		return ":"
	case pf.isMachine(name):
		return "_"
	case pf.isBlockChain(name):
		return "."
	}
	return "_"
}

func (pf *PlanFactory) checkCategory(name, category string) bool {
	plan := pf.getPlan(name)
	if name == plan.Name {
		return strings.Contains(string(plan.Category), category)
	}
	return false
}

func (pf *PlanFactory) isContainer(name string) bool {
	if name == "" {
		return strings.Contains(string(pf.Category), "container")
	}
	return pf.checkCategory(name, "container")
}

func (pf *PlanFactory) isMachine(name string) bool {
	if name == "" {
		return strings.Contains(string(pf.Category), "machine")
	}
	return pf.checkCategory(name, "machine")
}

func (pf *PlanFactory) isBlockChain(name string) bool {
	if name == "" {
		return strings.Contains(string(pf.Category), "blockchain")
	}
	return pf.checkCategory(name, "blockchain")
}

func (pf *PlanFactory) isTemplate(name string) bool {
	if name == "" {
		return strings.Contains(string(pf.Category), "template")
	}
	return pf.checkCategory(name, "template")
}

func (pf *PlanFactory) IsPhaseTrue(phase PlanPhase, name string) (result bool) {
	if name == "" {
		result = (pf.Status.Phase == phase)
		return
	}
	plan := pf.getPlan(name)
	if plan.Status == nil {
		return
	}
	result = (plan.Status.Phase == phase)
	return
}

func (pf *PlanFactory) IsConditionTrue(scondtype PlanConditionType, name string) (result bool) {
	if pf.Status == nil {
		return
	}
	if name == "" {
		for _, c := range pf.Status.Conditions {
			if c.Type == scondtype && c.Status == ConditionTrue {
				result = true
				return
			}
		}
	}
	plan := pf.getPlan(name)
	for _, c := range plan.Status.Conditions {
		if c.Type == scondtype && c.Status == ConditionTrue {
			result = true
			return
		}
	}
	return
}

func (pf *PlanFactory) diskDriver(name string) (result string) {
	plan := pf.getPlan(name)
	if plan.Characteristics == nil {
		return
	}
	result = plan.Characteristics[RioosDistroDiskDriver]
	return
}

func (p Plan) GetPorts() []Port {
	return p.Ports
}

func (p Plan) VolumeMountsMap() (result map[string]string) {
	for _, volume := range p.Volumes {
		result[volume.Name] = volume.Mount.MountPath
	}
	return
}

func (p Plan) EnvMap() (result map[string]string) {
	for key, env := range p.Environments {
		result[key] = env.Value
	}
	return
}

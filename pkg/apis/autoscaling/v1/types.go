// Copyright (c) 2017 RioCorp Inc.

package v1

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// CrossVersionObjectReference contains enough information to let you identify the referred resource.
type CrossVersionObjectReference struct {
	// Kind of the referent; More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds"
	Kind string `json:"kind" protobuf:"bytes,1,opt,name=kind"`
	// Name of the referent; More info: http://rioos.io/docs/user-guide/identifiers#names
	Name string `json:"name" protobuf:"bytes,2,opt,name=name"`
	// API version of the referent
	// +optional
	APIVersion string `json:"api_version,omitempty" protobuf:"bytes,3,opt,name=api_version"`
}

// HorizontalScalerSpec describes the desired functionality of the HorizontalScaler.
type HorizontalScalerSpec struct {
	// scaleTargetRef points to the target resource to scale, and is used to the assemblys for which metrics
	// should be collected, as well as to actually change the replica count.
	ScaleTargetRef string `json:"scale_target_ref"`

	// minReplicas is the lower limit for the number of replicas to which the autoscaler can scale down.
	// It defaults to 1 assembly.
	// +optional
	MinReplicas *int32 `json:"min_replicas"`

	// maxReplicas is the upper limit for the number of replicas to which the autoscaler can scale up.
	// It cannot be less that minReplicas.
	MaxReplicas int32 `json:"max_replicas"`

	// metrics contains the specifications for which to use to calculate the
	// desired replica count (the maximum replica count across all metrics will
	// be used).  The desired replica count is calculated multiplying the
	// ratio between the target value and the current value by the current
	// number of assemblys.  Ergo, metrics used must decrease as the assembly count is
	// increased, and vice-versa.  See the individual metric source types for
	// more information about how each type of metric must respond.
	// +optional
	Metrics []MetricSpec `json:"metrics,omitempty"`
}

// VerticalScalerSpec describes the desired functionality of the VerticalScaler.
type VerticalScalerSpec struct {
	//need to get from owner reference
	ScaleTargetRef string `json:"scale_target_ref"`

	MinResource VerticalScalerResource `json:"min_resource"`

	MaxResource VerticalScalerResource `json:"max_resource"`

	Metrics []MetricSpec `json:"metrics,omitempty"`
}

// MetricSourceType indicates the type of metric.
type MetricSourceType string

var (
	// ObjectMetricSourceType is a metric describing a rioos object
	// (for example, hits-per-second on an Ingress object).
	ObjectMetricSourceType MetricSourceType = "Object"

	// ResourceMetricSourceType is a resource metric known to Rioos, as
	// specified in requests and limits, describing each assembly in the current
	// scale target (e.g. CPU or memory).  Such metrics are built in to
	// Rioos, and have special scaling options on top of those available
	// to normal per-assembly metrics (the "assemblys" source).
	ResourceMetricSourceType MetricSourceType = "Resource"
)

// MetricSpec specifies how to scale based on a single metric
// (only `type` and one other matching field should be set at once).
type MetricSpec struct {
	// type is the type of metric source.  It should match one of the fields below.
	Type MetricSourceType `json:"metric_type"`

	// object refers to a metric describing a single rioos object
	// (for example, hits-per-second on an Ingress object).
	// +optional
	Object *ObjectMetricSource `json:"object,omitempty"`

	// resource refers to a resource metric (such as those specified in
	// requests and limits) known to Rioos describing each assembly in the
	// current scale target (e.g. CPU or memory). Such metrics are built in to
	// Rioos, and have special scaling options on top of those available
	// to normal per-assembly metrics using the "assemblys" source.
	// +optional
	Resource *ResourceMetricSource `json:"resource,omitempty"`
}

type MetricTimeSpec struct {
	ScaleUpBy string `json: "scale_up_by,omitempty"`

	ScaleUpWaitTime string `json: "scale_up_wait_time,omitempty"`

	ScaleDownBy string `json: "scale_down_by,omitempty"`

	ScaleDownWaitTime string `json: "scale_down_wait_time,omitempty"`
}

// ObjectMetricSource indicates how to scale on a metric describing a
// rioos object (for example, hits-per-second on an Ingress object).
type ObjectMetricSource struct {
	// target is the described Rioos object.
	Target string `json:"target"`

	// MetricName is the name of the metric in question.
	MetricName string

	// targetValue is the target value of the metric (as a quantity).
	TargetValue resource.Quantity `json:"target_value"`

	MetricTimeSpec MetricTimeSpec `json:"metric_time_spec,omitempty"`
}

// ResourceMetricSource indicates how to scale on a resource metric known to
// Rioos, as specified in requests and limits, describing each assembly in the
// current scale target (e.g. CPU or memory).  The values will be averaged
// together before being compared to the target.  Such metrics are built in to
// Rioos, and have special scaling options on top of those available to
// normal per-assembly metrics using the "assemblys" source.  Only one "target" type
// should be set.
type ResourceMetricSource struct {
	// name is the name of the resource in question.
	Name v1.ResourceName `json:"name"`

	// targetValue is the target value of the metric (as a quantity).
	MinTargetValue string `json:"min_target_value"`

	MaxTargetValue string `json:"max_target_value"`

	MetricTimeSpec MetricTimeSpec `json:"metric_time_spec,omitempty"`

	// TargetAverageValue *resource.Quantity `json:"max_target_value,omitempty" protobuf:"bytes,3,opt,name=targetAverageValue"`
	TargetAverageValue int64 `json:"TargetAverageValue"`

	TargetAverageUtilization int32 `json:"TargetAverageUtilization"`
}

// HorizontalScalerStatus describes the current status of a horizontal assembly autoscaler.
type HorizontalScalerStatus struct {

	// lastScaleTime is the last time the HorizontalScaler scaled the number of assemblys,
	// used by the autoscaler to control how often the number of assemblys is changed.
	// +optional
	// LastScaleTime string `json:"lastScaleTime,omitempty"`

	LastScaleTime string `json:"last_scale_time"`

	// currentReplicas is current number of replicas of assemblys managed by this autoscaler,
	// as last seen by the autoscaler.
	CurrentReplicas int32 `json:"current_replicas"`

	// desiredReplicas is the desired number of replicas of assemblys managed by this autoscaler,
	// as last calculated by the autoscaler.
	DesiredReplicas int32 `json:"desired_replicas"`

	// currentMetrics is the last read state of the metrics used by this autoscaler.
	//CurrentMetrics []MetricStatus `json:"currentMetrics" protobuf:"bytes,5,rep,name=currentMetrics"`

	// conditions is the set of conditions required for this autoscaler to scale its target,
	// and indicates whether or not those conditions are met.
	//Conditions []HorizontalScalerCondition `json:"conditions" protobuf:"bytes,6,rep,name=conditions"`
}

// VerticalScalerStatus describes the current status of a vertical assembly autoscaler.
type VerticalScalerStatus struct {
	LastScaleTime   string                 `json:"last_scale_time"`
	CurrentResource VerticalScalerResource `json:"current_resource"`
	// DesiredResource VerticalScalerDesiredResource `json:"desired_resource"`
	DesiredResource VerticalScalerResource `json:"desired_resource"`
}

type VerticalScalerResource struct {
	CPU int32 `json:"cpu"`
	RAM int32 `json:"ram"`
}

type VerticalScalerDesiredResource struct {
	Resource VerticalScalerResource `json:"resource"`
}

// HorizontalScalerConditionType are the valid conditions of
// a HorizontalScaler.
type HorizontalScalerConditionType string

var (
	// ScalingActive indicates that the HPA controller is able to scale if necessary:
	// it's correctly configured, can fetch the desired metrics, and isn't disabled.
	ScalingActive HorizontalScalerConditionType = "ScalingActive"
	// AbleToScale indicates a lack of transient issues which prevent scaling from occuring,
	// such as being in a backoff window, or being unable to access/update the target scale.
	AbleToScale HorizontalScalerConditionType = "AbleToScale"
	// ScalingLimited indicates that the calculated scale based on metrics would be above or
	// below the range for the HPA, and has thus been capped.
	ScalingLimited HorizontalScalerConditionType = "ScalingLimited"
)

// HorizontalScalerCondition describes the state of
// a HorizontalScaler at a certain point.
type HorizontalScalerCondition struct {
	// type describes the current condition
	Type HorizontalScalerConditionType `json:"type"`
	// status is the status of the condition (True, False, Unknown)
	Status v1.ConditionStatus `json:"status"`
	// lastTransitionTime is the last time the condition transitioned from
	// one status to another
	// +optional
	LastTransitionTime metav1.Time `json:"lastTransitionTime,omitempty"`

	LastUpdateTime string `json:"last_update_time"`
	
	// reason is the reason for the condition's last transition.
	// +optional
	Reason string `json:"reason,omitempty"`
	// message is a human-readable explanation containing details about
	// the transition
	// +optional
	Message string `json:"message,omitempty"`
}

// MetricStatus describes the last-read state of a single metric.
type MetricStatus struct {
	// type is the type of metric source.  It will match one of the fields below.
	Type MetricSourceType `json:"type"`

	// object refers to a metric describing a single rioos object
	// (for example, hits-per-second on an Ingress object).
	// +optional
	Object *ObjectMetricStatus `json:"object,omitempty"`
	// assemblys refers to a metric describing each assembly in the current scale target
	// (for example, transactions-processed-per-second).  The values will be
	// averaged together before being compared to the target value.
	// +optional
	Pods *PodsMetricStatus `json:"pods,omitempty"`
	// resource refers to a resource metric (such as those specified in
	// requests and limits) known to Rioos describing each assembly in the
	// current scale target (e.g. CPU or memory). Such metrics are built in to
	// Rioos, and have special scaling options on top of those available
	// to normal per-assembly metrics using the "assemblys" source.
	// +optional
	Resource *ResourceMetricStatus `json:"resource,omitempty"`
}

// // ObjectMetricStatus indicates the current value of a metric describing a
// // rioos object (for example, hits-per-second on an Ingress object).
// type ObjectMetricStatus struct {
// 	// target is the described Rioos object.
// 	//Target CrossVersionObjectReference `json:"target" protobuf:"bytes,1,name=target"`
//
// 	// metricName is the name of the metric in question.
// 	MetricName string `json:"metricName"`
// 	// currentValue is the current value of the metric (as a quantity).
// 	CurrentValue resource.Quantity `json:"currentValue"`
// }

type ObjectMetricStatus struct {
	// Target is the described Rioos object.
	// Target CrossVersionObjectReference

	// MetricName is the name of the metric in question.
	MetricName string `json:"metricName"`
	// CurrentValue is the current value of the metric (as a quantity).
	CurrentValue resource.Quantity `json:"currentValue"`
}

// PodsMetricStatus indicates the current value of a metric describing each assembly in
// the current scale target (for example, transactions-processed-per-second).
type PodsMetricStatus struct {
	// metricName is the name of the metric in question
	MetricName string `json:"metricName"`
	// currentAverageValue is the current value of the average of the
	// metric across all relevant assemblys (as a quantity)
	CurrentAverageValue resource.Quantity `json:"currentAverageValue"`
}

// ResourceMetricStatus indicates the current value of a resource metric known to
// Rioos, as specified in requests and limits, describing each assembly in the
// current scale target (e.g. CPU or memory).  Such metrics are built in to
// Rioos, and have special scaling options on top of those available to
// normal per-assembly metrics using the "assemblys" source.
type ResourceMetricStatus struct {
	// name is the name of the resource in question.
	Name v1.ResourceName `json:"name"`
	// currentAverageUtilization is the current value of the average of the
	// resource metric across all relevant assemblys, represented as a percentage of
	// the requested value of the resource for the assemblys.  It will only be
	// present if `targetAverageValue` was set in the corresponding metric
	// specification.
	// +optional
	CurrentAverageUtilization *int32 `json:"currentAverageUtilization,omitempty"`
	// currentAverageValue is the current value of the average of the
	// resource metric across all relevant assemblys, as a raw value (instead of as
	// a percentage of the request), similar to the "assemblys" metric source type.
	// It will always be set, regardless of the corresponding metric specification.
	CurrentAverageValue resource.Quantity `json:"currentAverageValue"`
}

// +genclient=true

// HorizontalScaler is the configuration for a horizontal assembly
// autoscaler, which automatically manages the replica count of any resource
// implementing the scale subresource based on the metrics specified.
type HorizontalScaler struct {
	metav1.TypeMeta `json:"type_meta,inline"`

	metav1.ObjectMeta `json:"object_meta"`

	Namespace string `json:"namespace,omitempty"`

	Id string `json:"id,omitempty"`

	Name string `json:"name,omitempty"`

	Description string `json:"description,omitempty"`

	Tags []string `json:"tags,omitempty"`

	ScaleType string `json:"scale_type,omitempty"`

	RepresentationSkew string `json:"representation_skew,omitempty"`

	State string `json:"state,omitempty"`

	Metadata HorizontalScalerJsonPairs `json:"metadata,omitempty"`

	// spec is the specification for the behaviour of the autoscaler.
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#spec-and-status.
	// +optional
	Spec HorizontalScalerSpec `json:"spec,omitempty"`

	CreatedAt string `json:"created_at,omitempty"`

	UpdatedAt string `json:"updated_at,omitempty"`

	// status is the current information about the autoscaler.
	// +optional
	Status HorizontalScalerStatus `json:"status,omitempty"`
}

type VerticalScaler struct {
	metav1.TypeMeta `json:"type_meta,inline"`

	metav1.ObjectMeta `json:"object_meta"`

	Namespace string `json:"namespace,omitempty"`

	Id string `json:"id,omitempty"`

	Name string `json:"name,omitempty"`

	Description string `json:"description,omitempty"`

	Tags []string `json:"tags,omitempty"`

	ScaleType string `json:"scale_type,omitempty"`

	State string `json:"state,omitempty"`

	Metadata VerticalScalerJsonPairs `json:"metadata,omitempty"`

	Spec VerticalScalerSpec `json:"spec,omitempty"`

	UserPolicy Userpolicy `json:"updatePolicy,omitempty"`

	CreatedAt string `json:"created_at,omitempty"`

	UpdatedAt string `json:"updated_at,omitempty"`

	Status VerticalScalerStatus `json:"status,omitempty"`
}

type Userpolicy struct {
	Mode string `json:"mode,omitempty"`
}

type HorizontalScalerJsonPairs []HorizontalScalerJsonPair

type HorizontalScalerJsonPair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type VerticalScalerJsonPairs []VerticalScalerJsonPair

type VerticalScalerJsonPair struct {
	Key   string `json:"key"`
	Value string `json:"value"`
}

type ScaleType string

const (
	ScaleTypeManualHS ScaleType = "MANUALHS"
	ScaleTypeAutoHS   ScaleType = "AUTOHS"
)

type RepresentationSkew string

const (
	RepresentationSkewActive   RepresentationSkew = "ACTIVE"
	RepresentationSkewInactive RepresentationSkew = "INACTIVE"
)

type HSState string

const (
	HSStateAbleToScale  HSState = "ABLETOSCALE"
	HSStateLimitReached HSState = "LIMITREACHED"
)

type VsScaleType string

const (
	ScaleTypeManualVS VsScaleType = "MANUALHS"
	ScaleTypeAutoVS   VsScaleType = "AUTOHS"
)

type VSState string

const (
	VSStateAbleToScale  VSState = "ABLETOSCALE"
	VSStateLimitReached VSState = "LIMITREACHED"
)

// HorizontalScaler is a list of horizontal assembly autoscaler objects.
type HorizontalScalerList struct {
	metav1.TypeMeta `json:"type_meta,inline"`
	// metadata is the standard list metadata.
	// +optional
	metav1.ListMeta `json:"metadata,omitempty"`

	// items is the list of horizontal assembly autoscaler objects.
	Items []HorizontalScaler `json:"items"`
}

// VerticalScaler is a list of vertical assembly autoscaler objects.
type VerticalScalerList struct {
	metav1.TypeMeta `json:"type_meta,inline"`
	// metadata is the standard list metadata.
	// +optional
	metav1.ListMeta `json:"metadata,omitempty"`

	// items is the list of vertical assembly autoscaler objects.
	Items []VerticalScaler `json:"items"`
}

type AssemblysmetricList struct {
	metav1.TypeMeta `json:"type_meta,inline"`

	metav1.ObjectMeta `json:"object_meta"`

	// Metrics []Metrics `json:"metrics"`
	Title    string `json:"title"`
	FromDate string `json:"from_date"`
	ToDate   string `json:"to_date"`
	Items    []Item `json:"items"`
}

type AssemblyMetricsInfo map[string]int64

type Item struct {
	ID     string  `json:"Id"`
	Name   string  `json:"name"`
	Values []Value `json:"values"`
}

type Value struct {
	Date  string `json:"date"`
	Value int64  `json:"value"`
}

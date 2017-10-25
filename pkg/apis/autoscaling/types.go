// Copyright (c) 2017 RioCorp Inc.

package autoscaling

import (
	"gitlab.com/rioos/beedi/pkg/api"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// Scale represents a scaling request for a resource.
type Scale struct {
	metav1.TypeMeta
	// Standard object metadata; More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata.
	// +optional
	metav1.ObjectMeta

	// defines the behavior of the scale. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#spec-and-status.
	// +optional
	Spec ScaleSpec

	// current status of the scale. More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#spec-and-status. Read-only.
	// +optional
	Status ScaleStatus
}

// ScaleSpec describes the attributes of a scale subresource.
type ScaleSpec struct {
	// desired number of instances for the scaled object.
	// +optional
	Replicas int32
}

// ScaleStatus represents the current status of a scale subresource.
type ScaleStatus struct {
	// actual number of observed instances of the scaled object.
	Replicas int32

	// label query over assemblys that should match the replicas count. This is same
	// as the label selector but in the string format to avoid introspection
	// by clients. The string will be in the same format as the query-param syntax.
	// More info: https://rioos.io/docs/concepts/overview/working-with-objects/labels/#label-selectors
	// +optional
	Selector string
}

// CrossVersionObjectReference contains enough information to let you identify the referred resource.
type CrossVersionObjectReference struct {
	// Kind of the referent; More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#types-kinds"
	Kind string
	// Name of the referent; More info: http://rioos.io/docs/user-guide/identifiers#names
	Name string
	// API version of the referent
	// +optional
	APIVersion string
}

// HorizontalScalerSpec describes the desired functionality of the HorizontalScaler.
type HorizontalScalerSpec struct {
	// ScaleTargetRef points to the target resource to scale, and is used to the assemblys for which metrics
	// should be collected, as well as to actually change the replica count.
	ScaleTargetRef string
	// MinReplicas is the lower limit for the number of replicas to which the autoscaler can scale down.
	// It defaults to 1 assembly.
	// +optional
	MinReplicas *int32
	// MaxReplicas is the upper limit for the number of replicas to which the autoscaler can scale up.
	// It cannot be less that minReplicas.
	MaxReplicas int32
	// Metrics contains the specifications for which to use to calculate the
	// desired replica count (the maximum replica count across all metrics will
	// be used).  The desired replica count is calculated multiplying the
	// ratio between the target value and the current value by the current
	// number of assemblys.  Ergo, metrics used must decrease as the assembly count is
	// increased, and vice-versa.  See the individual metric source types for
	// more information about how each type of metric must respond.
	// +optional
	Metrics []MetricSpec
}

// MetricSourceType indicates the type of metric.
type MetricSourceType string

var (
	// ObjectMetricSourceType is a metric describing a rioos object
	// (for example, hits-per-second on an Ingress object).
	ObjectMetricSourceType MetricSourceType = "Object"
	// PodsMetricSourceType is a metric describing each assembly in the current scale
	// target (for example, transactions-processed-per-second).  The values
	// will be averaged together before being compared to the target value.
	PodsMetricSourceType MetricSourceType = "Pods"
	// ResourceMetricSourceType is a resource metric known to rioos, as
	// specified in requests and limits, describing each assembly in the current
	// scale target (e.g. CPU or memory).  Such metrics are built in to
	// rioos, and have special scaling options on top of those available
	// to normal per-assembly metrics (the "assemblys" source).
	ResourceMetricSourceType MetricSourceType = "Resource"
)

// MetricSpec specifies how to scale based on a single metric
// (only `type` and one other matching field should be set at once).
type MetricSpec struct {
	// Type is the type of metric source.  It should match one of the fields below.
	Type MetricSourceType

	// Object refers to a metric describing a single rioos object
	// (for example, hits-per-second on an Ingress object).
	// +optional
	Object *ObjectMetricSource
	// Pods refers to a metric describing each assembly in the current scale target
	// (for example, transactions-processed-per-second).  The values will be
	// averaged together before being compared to the target value.
	// +optional
	Pods *PodsMetricSource
	// Resource refers to a resource metric (such as those specified in
	// requests and limits) known to rioos describing each assembly in the
	// current scale target (e.g. CPU or memory). Such metrics are built in to
	// rioos, and have special scaling options on top of those available
	// to normal per-assembly metrics using the "assemblys" source.
	// +optional
	Resource *ResourceMetricSource
}

// ObjectMetricSource indicates how to scale on a metric describing a
// rioos object (for example, hits-per-second on an Ingress object).
type ObjectMetricSource struct {
	// Target is the described rioos object.
	Target CrossVersionObjectReference

	// MetricName is the name of the metric in question.
	MetricName string
	// TargetValue is the target value of the metric (as a quantity).
	TargetValue resource.Quantity
}

// PodsMetricSource indicates how to scale on a metric describing each assembly in
// the current scale target (for example, transactions-processed-per-second).
// The values will be averaged together before being compared to the target
// value.
type PodsMetricSource struct {
	// MetricName is the name of the metric in question
	MetricName string
	// TargetAverageValue is the target value of the average of the
	// metric across all relevant assemblys (as a quantity)
	TargetAverageValue resource.Quantity
}

// ResourceMetricSource indicates how to scale on a resource metric known to
// rioos, as specified in requests and limits, describing each assembly in the
// current scale target (e.g. CPU or memory).  The values will be averaged
// together before being compared to the target.  Such metrics are built in to
// rioos, and have special scaling options on top of those available to
// normal per-assembly metrics using the "assemblys" source.  Only one "target" type
// should be set.
type ResourceMetricSource struct {
	// Name is the name of the resource in question.
	Name api.ResourceName
	// TargetAverageUtilization is the target value of the average of the
	// resource metric across all relevant assemblys, represented as a percentage of
	// the requested value of the resource for the assemblys.
	// +optional
	TargetAverageUtilization *int32
	// TargetAverageValue is the target value of the average of the
	// resource metric across all relevant assemblys, as a raw value (instead of as
	// a percentage of the request), similar to the "assemblys" metric source type.
	// +optional
	TargetAverageValue *resource.Quantity
}

// HorizontalScalerStatus describes the current status of a horizontal assembly autoscaler.
type HorizontalScalerStatus struct {
	// ObservedGeneration is the most recent generation observed by this autoscaler.
	// +optional
	ObservedGeneration *int64

	// LastScaleTime is the last time the HorizontalScaler scaled the number of assemblys,
	// used by the autoscaler to control how often the number of assemblys is changed.
	// +optional
	LastScaleTime *metav1.Time

	// CurrentReplicas is current number of replicas of assemblys managed by this autoscaler,
	// as last seen by the autoscaler.
	CurrentReplicas int32

	// DesiredReplicas is the desired number of replicas of assemblys managed by this autoscaler,
	// as last calculated by the autoscaler.
	DesiredReplicas int32

	// CurrentMetrics is the last read state of the metrics used by this autoscaler.
	CurrentMetrics []MetricStatus

	// Conditions is the set of conditions required for this autoscaler to scale its target,
	// and indicates whether or not those conditions are met.
	Conditions []HorizontalScalerCondition
}

// ConditionStatus indicates the status of a condition (true, false, or unknown).
type ConditionStatus string

// These are valid condition statuses. "ConditionTrue" means a resource is in the condition;
// "ConditionFalse" means a resource is not in the condition; "ConditionUnknown" means rioos
// can't decide if a resource is in the condition or not. In the future, we could add other
// intermediate conditions, e.g. ConditionDegraded.
const (
	ConditionTrue    ConditionStatus = "True"
	ConditionFalse   ConditionStatus = "False"
	ConditionUnknown ConditionStatus = "Unknown"
)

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
	// Type describes the current condition
	Type HorizontalScalerConditionType
	// Status is the status of the condition (True, False, Unknown)
	Status ConditionStatus
	// LastTransitionTime is the last time the condition transitioned from
	// one status to another
	// +optional
	LastTransitionTime metav1.Time
	// Reason is the reason for the condition's last transition.
	// +optional
	Reason string
	// Message is a human-readable explanation containing details about
	// the transition
	// +optional
	Message string
}

// MetricStatus describes the last-read state of a single metric.
type MetricStatus struct {
	// Type is the type of metric source.  It will match one of the fields below.
	Type MetricSourceType

	// Object refers to a metric describing a single rioos object
	// (for example, hits-per-second on an Ingress object).
	// +optional
	Object *ObjectMetricStatus
	// Pods refers to a metric describing each assembly in the current scale target
	// (for example, transactions-processed-per-second).  The values will be
	// averaged together before being compared to the target value.
	// +optional
	Pods *PodsMetricStatus
	// Resource refers to a resource metric (such as those specified in
	// requests and limits) known to rioos describing each assembly in the
	// current scale target (e.g. CPU or memory). Such metrics are built in to
	// rioos, and have special scaling options on top of those available
	// to normal per-assembly metrics using the "assemblys" source.
	// +optional
	Resource *ResourceMetricStatus
}

// ObjectMetricStatus indicates the current value of a metric describing a
// rioos object (for example, hits-per-second on an Ingress object).
type ObjectMetricStatus struct {
	// Target is the described rioos object.
	Target CrossVersionObjectReference

	// MetricName is the name of the metric in question.
	MetricName string
	// CurrentValue is the current value of the metric (as a quantity).
	CurrentValue resource.Quantity
}

// PodsMetricStatus indicates the current value of a metric describing each assembly in
// the current scale target (for example, transactions-processed-per-second).
type PodsMetricStatus struct {
	// MetricName is the name of the metric in question
	MetricName string
	// CurrentAverageValue is the current value of the average of the
	// metric across all relevant assemblys (as a quantity)
	CurrentAverageValue resource.Quantity
}

// ResourceMetricStatus indicates the current value of a resource metric known to
// rioos, as specified in requests and limits, describing each assembly in the
// current scale target (e.g. CPU or memory).  Such metrics are built in to
// rioos, and have special scaling options on top of those available to
// normal per-assembly metrics using the "assemblys" source.
type ResourceMetricStatus struct {
	// Name is the name of the resource in question.
	Name api.ResourceName
	// CurrentAverageUtilization is the current value of the average of the
	// resource metric across all relevant assemblys, represented as a percentage of
	// the requested value of the resource for the assemblys.  It will only be
	// present if `targetAverageValue` was set in the corresponding metric
	// specification.
	// +optional
	CurrentAverageUtilization *int32
	// CurrentAverageValue is the current value of the average of the
	// resource metric across all relevant assemblys, as a raw value (instead of as
	// a percentage of the request), similar to the "assemblys" metric source type.
	// It will always be set, regardless of the corresponding metric specification.
	CurrentAverageValue resource.Quantity
}

// +genclient=true

// HorizontalScaler is the configuration for a horizontal assembly
// autoscaler, which automatically manages the replica count of any resource
// implementing the scale subresource based on the metrics specified.
type HorizontalScaler struct {
	metav1.TypeMeta
	// Metadata is the standard object metadata.
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#metadata
	// +optional
	metav1.ObjectMeta

	// Spec is the specification for the behaviour of the autoscaler.
	// More info: https://git.k8s.io/community/contributors/devel/api-conventions.md#spec-and-status.
	// +optional
	Spec HorizontalScalerSpec

	// Status is the current information about the autoscaler.
	// +optional
	Status HorizontalScalerStatus
}

// HorizontalScaler is a list of horizontal assembly autoscaler objects.
type HorizontalScalerList struct {
	metav1.TypeMeta
	// Metadata is the standard list metadata.
	// +optional
	metav1.ListMeta

	// Items is the list of horizontal assembly autoscaler objects.
	Items []HorizontalScaler
}

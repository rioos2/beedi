// Copyright (c) 2017 RioCorp Inc.

package api

// Field path constants that are specific to the internal API
// representation.
const (
	NodeUnschedulableField = "spec.unschedulable"
	ObjectNameField        = "metadata.name"
	PodHostField           = "spec.nodeName"
	JobHostField           = "spec.node_id"
	AssemblyHostIPField    = "node"
	AssemblyHostField    	 = "metadata.node_id"


	PodStatusField         = "status.phase"
	SecretTypeField        = "type"

	EventReasonField                  = "reason"
	EventSourceField                  = "source"
	EventTypeField                    = "type"
	EventInvolvedKindField            = "involvedObject.kind"
	EventInvolvedNamespaceField       = "involvedObject.namespace"
	EventInvolvedNameField            = "involvedObject.name"
	EventInvolvedUIDField             = "involvedObject.uid"
	EventInvolvedAPIVersionField      = "involvedObject.api_version"
	EventInvolvedResourceVersionField = "involvedObject.resourceVersion"
	EventInvolvedFieldPathField       = "involvedObject.fieldPath"
)

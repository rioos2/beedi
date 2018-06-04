/*Copyright (c) 2018 Rio Advancement Inc.*/

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type CommonFactory struct {
	metav1.ObjectMeta `json:"object_meta"`

	Id string `json:"id"`

	Metadata map[string]string `json:"metadata"`

	Replicas int `json:"replicas"`

	Resources map[string]string `json:"resources"`

	Spec *CommonFactorySpec `json:"spec"`
}

type CommonFactorySpec struct {
	Affinity *Affinity `json:"affinity,omitempty"`
	// TODO: api-server has map of string for temporary patch rename json
	Tolerations []Toleration `json:"tolerationss,omitempty"`

	NodeSelector map[string]string `json:"nodeselector,omitempty"`
}

/*Copyright (c) 2018 Rio Advancement Inc.*/

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"strconv"
)

type CommonFactory struct {
	metav1.ObjectMeta `json:"object_meta"`
	metav1.TypeMeta   `json:"type_meta"`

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

func (af *CommonFactory) CpuShares() int {
	cpuu := af.CPU()
	if cpu, err := strconv.Atoi(cpuu); err == nil {
		return cpu
	}
	return 0
}

func (af *CommonFactory) Region() string {
	return af.ClusterName
}

func (af *CommonFactory) Storage() string {
	return af.Resources["storage"]
}

func (af *CommonFactory) Memory() string {
	return af.Resources["memory"]
}

func (af *CommonFactory) CPU() string {
	return af.Resources["cpu"]
}

func (af *CommonFactory) CpuMilliValue() int64 {
	throttle := defaultThrottle
	return int64(af.CpuShares()*(throttle/100)) * int64(1000)
}

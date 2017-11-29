// +build cgo,linux

/* Copyright (c) 2017 RioCorp Inc. */

package cadvisor

import (
	"reflect"
	"testing"

	info "github.com/google/cadvisor/info/v1"
	"github.com/google/cadvisor/metrics"
	"gitlab.com/rioos/beedi/pkg/nodelet/types"
)

func TestContainerLabels(t *testing.T) {
	container := &info.ContainerInfo{
		ContainerReference: info.ContainerReference{
			Name:    "/docker/f81ad5335d390944e454ea19ab0924037d57337c19731524ad96eb26e74b6c6d",
			Aliases: []string{"k8s_POD.639b2af2_foo-web-315473031-e40e2_foobar_a369ace2-5fa9-11e6-b10f-c81f66e5e84d_851a97fd"},
		},
		Spec: info.ContainerSpec{
			Image: "qux/foo:latest",
			Labels: map[string]string{
				"io.rioos.container.hash":                   "639b2af2",
				types.RioosContainerNameLabel:               "POD",
				"io.rioos.container.restartCount":           "0",
				"io.rioos.container.terminationMessagePath": "",
				types.RioosAssemblyNameLabel:                     "foo-web-315473031-e40e2",
				types.RioosAssemblyNamespaceLabel:                "foobar",
				"io.rioos.pod.terminationGracePeriod":       "30",
				types.RioosAssemblyUIDLabel:                      "a369ace2-5fa9-11e6-b10f-c81f66e5e84d",
			},
			Envs: map[string]string{
				"foo+env": "prod",
			},
		},
	}
	want := map[string]string{
		metrics.LabelID:    "/docker/f81ad5335d390944e454ea19ab0924037d57337c19731524ad96eb26e74b6c6d",
		metrics.LabelName:  "k8s_POD.639b2af2_foo-web-315473031-e40e2_foobar_a369ace2-5fa9-11e6-b10f-c81f66e5e84d_851a97fd",
		metrics.LabelImage: "qux/foo:latest",
		"namespace":        "foobar",
		"container_name":   "POD",
		"pod_name":         "foo-web-315473031-e40e2",
	}

	if have := containerLabels(container); !reflect.DeepEqual(want, have) {
		t.Errorf("want %v, have %v", want, have)
	}
}

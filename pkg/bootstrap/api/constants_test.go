/*
Copyright 2017 The RioOS Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package api

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/pkg/util/version"
	"strings"
	"testing"
)

func TestGetStaticPodDirectory(t *testing.T) {
	expected := "/etc/rioos/manifests"
	actual := GetStaticPodDirectory()

	if actual != expected {
		t.Errorf(
			"failed GetStaticPodDirectory:\n\texpected: %s\n\t  actual: %s",
			expected,
			actual,
		)
	}
}

func TestGetAdminRioConfigPath(t *testing.T) {
	expected := "/etc/rioos/admin.conf"
	actual := GetAdminRioConfigPath()

	if actual != expected {
		t.Errorf(
			"failed GetAdminRioConfigPath:\n\texpected: %s\n\t  actual: %s",
			expected,
			actual,
		)
	}
}

func TestGetStaticPodFilepath(t *testing.T) {
	var tests = []struct {
		componentName, manifestsDir, expected string
	}{
		{
			componentName: "rioos-apiserver",
			manifestsDir:  "/etc/rioos/manifests",
			expected:      "/etc/rioos/manifests/rioos-apiserver.yaml",
		},
		{
			componentName: "rioos-controller-manager",
			manifestsDir:  "/etc/rioos/manifests/",
			expected:      "/etc/rioos/manifests/rioos-controller-manager.yaml",
		},
		{
			componentName: "foo",
			manifestsDir:  "/etc/bar/",
			expected:      "/etc/bar/foo.yaml",
		},
	}
	for _, rt := range tests {
		actual := GetStaticPodFilepath(rt.componentName, rt.manifestsDir)
		if actual != rt.expected {
			t.Errorf(
				"failed GetStaticPodFilepath:\n\texpected: %s\n\t  actual: %s",
				rt.expected,
				actual,
			)
		}
	}
}

func TestAddSelfHostedPrefix(t *testing.T) {
	var tests = []struct {
		componentName, expected string
	}{
		{
			componentName: "rioos-apiserver",
			expected:      "self-hosted-rioos-apiserver",
		},
		{
			componentName: "rioos-controller-manager",
			expected:      "self-hosted-rioos-controller-manager",
		},
		{
			componentName: "rioos-scheduler",
			expected:      "self-hosted-rioos-scheduler",
		},
		{
			componentName: "foo",
			expected:      "self-hosted-foo",
		},
	}
	for _, rt := range tests {
		actual := AddSelfHostedPrefix(rt.componentName)
		if actual != rt.expected {
			t.Errorf(
				"failed AddSelfHostedPrefix:\n\texpected: %s\n\t  actual: %s",
				rt.expected,
				actual,
			)
		}
	}
}

func TestEtcdSupportedVersion(t *testing.T) {
	var tests = []struct {
		rioosVersion string
		expectedVersion   *version.Version
		expectedError     error
	}{
		{
			rioosVersion: "1.8.0",
			expectedVersion:   version.MustParseSemantic("3.0.17"),
			expectedError:     nil,
		},
		{
			rioosVersion: "1.80.0",
			expectedVersion:   nil,
			expectedError:     fmt.Errorf("Unsupported or unknown rioos version"),
		},
		{
			rioosVersion: "1.9.0",
			expectedVersion:   version.MustParseSemantic("3.1.10"),
			expectedError:     nil,
		},
		{
			rioosVersion: "1.10.0",
			expectedVersion:   version.MustParseSemantic("3.1.10"),
			expectedError:     nil,
		},
		{
			rioosVersion: "1.8.6",
			expectedVersion:   version.MustParseSemantic("3.0.17"),
			expectedError:     nil,
		},
	}
	for _, rt := range tests {
		actualVersion, actualError := EtcdSupportedVersion(rt.rioosVersion)
		if actualError != nil {
			if actualError.Error() != rt.expectedError.Error() {
				t.Errorf(
					"failed EtcdSupportedVersion:\n\texpected error: %v\n\t  actual error: %v",
					rt.expectedError,
					actualError,
				)
			}

		} else {
			if strings.Compare(actualVersion.String(), rt.expectedVersion.String()) != 0 {
				t.Errorf(
					"failed EtcdSupportedVersion:\n\texpected version: %s\n\t  actual version: %s",
					rt.expectedVersion.String(),
					actualVersion.String(),
				)
			}
		}
	}
}

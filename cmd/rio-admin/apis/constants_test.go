/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package apis

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/util/version"
	"strings"
	"testing"
)

func TestGetStaticPodDirectory(t *testing.T) {
	expected := "/var/lib/rioos/manifests"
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
	expected := "/var/lib/rioos/admin.conf"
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
			manifestsDir:  "/var/lib/rioos/manifests",
			expected:      "/var/lib/rioos/manifests/rioos-apiserver.yaml",
		},
		{
			componentName: "rioos-controller-manager",
			manifestsDir:  "/var/lib/rioos/manifests/",
			expected:      "/var/lib/rioos/manifests/rioos-controller-manager.yaml",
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
		rioosVersion    string
		expectedVersion *version.Version
		expectedError   error
	}{
		{
			rioosVersion:    "1.8.0",
			expectedVersion: version.MustParseSemantic("3.0.17"),
			expectedError:   nil,
		},
		{
			rioosVersion:    "1.80.0",
			expectedVersion: nil,
			expectedError:   fmt.Errorf("Unsupported or unknown rioos version"),
		},
		{
			rioosVersion:    "1.9.0",
			expectedVersion: version.MustParseSemantic("3.1.10"),
			expectedError:   nil,
		},
		{
			rioosVersion:    "1.10.0",
			expectedVersion: version.MustParseSemantic("3.1.10"),
			expectedError:   nil,
		},
		{
			rioosVersion:    "1.8.6",
			expectedVersion: version.MustParseSemantic("3.0.17"),
			expectedError:   nil,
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

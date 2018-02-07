/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package dockershim

/*
import (
	"testing"

	"github.com/stretchr/testify/assert"

	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
)

func TestSandboxNameRoundTrip(t *testing.T) {
	config := makeSandboxConfig("foo", "bar", "iamuid", 3)
	actualName := makeSandboxName(config)
	assert.Equal(t, "k8s_POD_foo_bar_iamuid_3", actualName)

	actualMetadata, err := parseSandboxName(actualName)
	assert.NoError(t, err)
	assert.Equal(t, config.Metadata, actualMetadata)
}

func TestNonParsableSandboxNames(t *testing.T) {
	// All names must start with the rioos prefix "k8s".
	_, err := parseSandboxName("owner_POD_foo_bar_iamuid_4")
	assert.Error(t, err)

	// All names must contain exactly 6 parts.
	_, err = parseSandboxName("k8s_POD_dummy_foo_bar_iamuid_4")
	assert.Error(t, err)
	_, err = parseSandboxName("k8s_foo_bar_iamuid_4")
	assert.Error(t, err)

	// Should be able to parse attempt number.
	_, err = parseSandboxName("k8s_POD_foo_bar_iamuid_notanumber")
	assert.Error(t, err)
}

func TestContainerNameRoundTrip(t *testing.T) {
	sConfig := makeSandboxConfig("foo", "bar", "iamuid", 3)
	name, attempt := "pause", uint32(5)
	config := &runtimeapi.ContainerConfig{
		Metadata: &runtimeapi.ContainerMetadata{
			Name:    name,
			Attempt: attempt,
		},
	}
	actualName := makeContainerName(sConfig, config)
	assert.Equal(t, "k8s_pause_foo_bar_iamuid_5", actualName)

	actualMetadata, err := parseContainerName(actualName)
	assert.NoError(t, err)
	assert.Equal(t, config.Metadata, actualMetadata)
}

func TestNonParsableContainerNames(t *testing.T) {
	// All names must start with the rioos prefix "k8s".
	_, err := parseContainerName("owner_frontend_foo_bar_iamuid_4")
	assert.Error(t, err)

	// All names must contain exactly 6 parts.
	_, err = parseContainerName("k8s_frontend_dummy_foo_bar_iamuid_4")
	assert.Error(t, err)
	_, err = parseContainerName("k8s_foo_bar_iamuid_4")
	assert.Error(t, err)

	// Should be able to parse attempt number.
	_, err = parseContainerName("k8s_frontend_foo_bar_iamuid_notanumber")
	assert.Error(t, err)
}

func TestParseRandomizedNames(t *testing.T) {
	// Test randomized sandbox name.
	sConfig := makeSandboxConfig("foo", "bar", "iamuid", 3)
	sActualName := randomizeName(makeSandboxName(sConfig))
	sActualMetadata, err := parseSandboxName(sActualName)
	assert.NoError(t, err)
	assert.Equal(t, sConfig.Metadata, sActualMetadata)

	// Test randomized container name.
	name, attempt := "pause", uint32(5)
	config := &runtimeapi.ContainerConfig{
		Metadata: &runtimeapi.ContainerMetadata{
			Name:    name,
			Attempt: attempt,
		},
	}
	actualName := randomizeName(makeContainerName(sConfig, config))
	actualMetadata, err := parseContainerName(actualName)
	assert.NoError(t, err)
	assert.Equal(t, config.Metadata, actualMetadata)
}
*/

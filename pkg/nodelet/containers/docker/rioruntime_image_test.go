/*Copyright (c) 2018 Rio Advancement Inc.*/

package docker

import (
	// "encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	// "github.com/stretchr/testify/require"

	// "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	// "gitlab.com/rioos/beedi/pkg/credentialprovider"
	// runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

func TestPullImage(t *testing.T) {
	_, _, fakeManager, err := createTestRuntimeManager()
	assert.NoError(t, err)

	imageRef, err := fakeManager.PullImage(riocontainer.ImageSpec{Image: "busybox"}, nil)
	assert.NoError(t, err)
	assert.Equal(t, "busybox", imageRef)

	images, err := fakeManager.ListImages()
	assert.NoError(t, err)
	assert.Equal(t, 1, len(images))
	assert.Equal(t, images[0].RepoTags, []string{"busybox"})
}

func TestListImages(t *testing.T) {
	_, fakeImageService, fakeManager, err := createTestRuntimeManager()
	assert.NoError(t, err)

	images := []string{"1111", "2222", "3333"}
	expected := sets.NewString(images...)
	fakeImageService.SetFakeImages(images)

	actualImages, err := fakeManager.ListImages()
	assert.NoError(t, err)
	actual := sets.NewString()
	for _, i := range actualImages {
		actual.Insert(i.ID)
	}

	assert.Equal(t, expected.List(), actual.List())
}

func TestGetImageRef(t *testing.T) {
	_, fakeImageService, fakeManager, err := createTestRuntimeManager()
	assert.NoError(t, err)

	image := "busybox"
	fakeImageService.SetFakeImages([]string{image})
	imageRef, err := fakeManager.GetImageRef(riocontainer.ImageSpec{Image: image})
	assert.NoError(t, err)
	assert.Equal(t, image, imageRef)
}

func TestRemoveImage(t *testing.T) {
	_, fakeImageService, fakeManager, err := createTestRuntimeManager()
	assert.NoError(t, err)

	_, err = fakeManager.PullImage(riocontainer.ImageSpec{Image: "busybox"}, nil)
	assert.NoError(t, err)
	assert.Equal(t, 1, len(fakeImageService.Images))

	err = fakeManager.RemoveImage(riocontainer.ImageSpec{Image: "busybox"})
	assert.NoError(t, err)
	assert.Equal(t, 0, len(fakeImageService.Images))
}

func TestImageStats(t *testing.T) {
	_, fakeImageService, fakeManager, err := createTestRuntimeManager()
	assert.NoError(t, err)

	const imageSize = 64
	fakeImageService.SetFakeImageSize(imageSize)
	images := []string{"1111", "2222", "3333"}
	fakeImageService.SetFakeImages(images)

	actualStats, err := fakeManager.ImageStats()
	assert.NoError(t, err)
	expectedStats := &riocontainer.ImageStats{TotalStorageBytes: imageSize * uint64(len(images))}
	assert.Equal(t, expectedStats, actualStats)
}

// func TestPullWithSecrets(t *testing.T) {
// 	// auth value is equivalent to: "username":"passed-user","password":"passed-password"
// 	dockerCfg := map[string]map[string]string{"index.docker.io/v1/": {"email": "passed-email", "auth": "cGFzc2VkLXVzZXI6cGFzc2VkLXBhc3N3b3Jk"}}
// 	dockercfgContent, err := json.Marshal(dockerCfg)
// 	if err != nil {
// 		t.Errorf("unexpected error: %v", err)
// 	}
//
// 	dockerConfigJson := map[string]map[string]map[string]string{"auths": dockerCfg}
// 	dockerConfigJsonContent, err := json.Marshal(dockerConfigJson)
// 	if err != nil {
// 		t.Errorf("unexpected error: %v", err)
// 	}
//
// 	tests := map[string]struct {
// 		imageName           string
// 		passedSecrets       []v1.Secret
// 		builtInDockerConfig credentialprovider.DockerConfig
// 		expectedAuth        *runtimeapi.AuthConfig
// 	}{
// 		"no matching secrets": {
// 			"ubuntu",
// 			[]v1.Secret{},
// 			credentialprovider.DockerConfig(map[string]credentialprovider.DockerConfigEntry{}),
// 			nil,
// 		},
// 		"default keyring secrets": {
// 			"ubuntu",
// 			[]v1.Secret{},
// 			credentialprovider.DockerConfig(map[string]credentialprovider.DockerConfigEntry{
// 				"index.docker.io/v1/": {Username: "built-in", Password: "password", Provider: nil},
// 			}),
// 			&runtimeapi.AuthConfig{Username: "built-in", Password: "password"},
// 		},
// 		"default keyring secrets unused": {
// 			"ubuntu",
// 			[]v1.Secret{},
// 			credentialprovider.DockerConfig(map[string]credentialprovider.DockerConfigEntry{
// 				"extraneous": {Username: "built-in", Password: "password", Provider: nil},
// 			}),
// 			nil,
// 		},
// 		"builtin keyring secrets, but use passed": {
// 			"ubuntu",
// 			[]v1.Secret{{Type: v1.SecretTypeDockercfg, Data: map[string]string{v1.DockerConfigKey: string(dockercfgContent)}}},
// 			credentialprovider.DockerConfig(map[string]credentialprovider.DockerConfigEntry{
// 				"index.docker.io/v1/": {Username: "built-in", Password: "password", Provider: nil},
// 			}),
// 			&runtimeapi.AuthConfig{Username: "passed-user", Password: "passed-password"},
// 		},
// 		"builtin keyring secrets, but use passed with new docker config": {
// 			"ubuntu",
// 			[]v1.Secret{{Type: v1.SecretTypeDockerConfigJson, Data: map[string]string{v1.DockerConfigJsonKey: string(dockerConfigJsonContent)}}},
// 			credentialprovider.DockerConfig(map[string]credentialprovider.DockerConfigEntry{
// 				"index.docker.io/v1/": {Username: "built-in", Password: "password", Provider: nil},
// 			}),
// 			&runtimeapi.AuthConfig{Username: "passed-user", Password: "passed-password"},
// 		},
// 	}
// 	for description, test := range tests {
// 		builtInKeyRing := &credentialprovider.BasicDockerKeyring{}
// 		builtInKeyRing.Add(test.builtInDockerConfig)
// 		_, fakeImageService, fakeManager, err := customTestRuntimeManager(builtInKeyRing)
// 		require.NoError(t, err)
//
// 		_, err = fakeManager.PullImage(riocontainer.ImageSpec{Image: test.imageName}, test.passedSecrets)
// 		require.NoError(t, err)
// 		fakeImageService.AssertImagePulledWithAuth(t, &runtimeapi.ImageSpec{Image: test.imageName}, test.expectedAuth, description)
// 	}
// }

package generator

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	// apirequest "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/endpoints/request"

	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	imageapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	// corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// TestingClient is an implementation of the GeneratorClient interface
type TestingClient struct {
	GetBuildConfigFunc      func(name string, options *metav1.GetOptions) (*buildapi.BuildConfig, error)
	UpdateBuildConfigFunc   func(buildConfig *buildapi.BuildConfig) error
	GetBuildFunc            func(name string, options *metav1.GetOptions) (*buildapi.Build, error)
	CreateBuildFunc         func(build *buildapi.Build) error
	UpdateBuildFunc         func(build *buildapi.Build) error
	GetImageStreamFunc      func(name string, options *metav1.GetOptions) (*imageapi.ImageStream, error)
	GetImageStreamImageFunc func(name string, options *metav1.GetOptions) (*imageapi.ImageStreamImage, error)
	GetImageStreamTagFunc   func(name string, options *metav1.GetOptions) (*imageapi.ImageStreamTag, error)
}

// GetBuildConfig retrieves a named build config
func (c TestingClient) GetBuildConfig(name string, options *metav1.GetOptions) (*buildapi.BuildConfig, error) {
	return c.GetBuildConfigFunc(name, options)
}

// UpdateBuildConfig updates a named build config
func (c TestingClient) UpdateBuildConfig(buildConfig *buildapi.BuildConfig) error {
	return c.UpdateBuildConfigFunc(buildConfig)
}

// GetBuild retrieves a build
func (c TestingClient) GetBuild(name string, options *metav1.GetOptions) (*buildapi.Build, error) {
	return c.GetBuildFunc(name, options)
}

// CreateBuild creates a new build
func (c TestingClient) CreateBuild(build *buildapi.Build) error {
	return c.CreateBuildFunc(build)
}

// UpdateBuild updates a build
func (c TestingClient) UpdateBuild(build *buildapi.Build) error {
	return c.UpdateBuildFunc(build)
}

// GetImageStream retrieves a named image stream
func (c TestingClient) GetImageStream(name string, options *metav1.GetOptions) (*imageapi.ImageStream, error) {
	return c.GetImageStreamFunc(name, options)
}

// GetImageStreamImage retrieves an image stream image
func (c TestingClient) GetImageStreamImage(name string, options *metav1.GetOptions) (*imageapi.ImageStreamImage, error) {
	return c.GetImageStreamImageFunc(name, options)
}

// GetImageStreamTag retrieves and image stream tag
func (c TestingClient) GetImageStreamTag(name string, options *metav1.GetOptions) (*imageapi.ImageStreamTag, error) {
	return c.GetImageStreamTagFunc(name, options)
}

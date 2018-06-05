/* Copyright (c) 2018 Rio Advancement Inc. */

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
	GetBuildConfigFunc         func(name string, options *metav1.GetOptions) (*buildapi.BuildConfig, error)
	UpdateBuildConfigFunc      func(buildConfig *buildapi.BuildConfig) error
	GetBuildFunc               func(name string, options *metav1.GetOptions) (*buildapi.Build, error)
	CreateBuildFunc            func(build *buildapi.Build) error
	UpdateBuildFunc            func(build *buildapi.Build) error
	GetImageReferenceFunc      func(name string, options *metav1.GetOptions) (*imageapi.ImageReference, error)
	GetImageReferenceImageFunc func(name string, options *metav1.GetOptions) (*imageapi.ImageReferenceImage, error)
	GetImageMarkFunc           func(name string, options *metav1.GetOptions) (*imageapi.ImageMark, error)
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

// GetImageReference retrieves a named image stream
func (c TestingClient) GetImageReference(name string, options *metav1.GetOptions) (*imageapi.ImageReference, error) {
	return c.GetImageReferenceFunc(name, options)
}

// GetImageReferenceImage retrieves an image stream image
func (c TestingClient) GetImageReferenceImage(name string, options *metav1.GetOptions) (*imageapi.ImageReferenceImage, error) {
	return c.GetImageReferenceImageFunc(name, options)
}

// GetImageMark retrieves and image stream tag
func (c TestingClient) GetImageMark(name string, options *metav1.GetOptions) (*imageapi.ImageMark, error) {
	return c.GetImageMarkFunc(name, options)
}

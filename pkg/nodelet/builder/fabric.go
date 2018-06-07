package builder

import (
	buildapiv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	buildclientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
)

type MulitiBuilderInterface interface {
	Build() error
}

// FabricBuilder performs an STI build given the build object
type FabricBuilder struct {
	build         *buildapiv1.Build
	client        buildclientv1.BuildInterface
	multibuilders []MulitiBuilderInterface
}

// NewS2IBuilder creates a new STIBuilder instance
func NewFabricBuilder(buildsClient buildclientv1.BuildInterface, build *buildapiv1.Build, multibuilders []MulitiBuilderInterface) *FabricBuilder {
	// delegate to internal implementation passing default implementation of builderFactory and validator
	return newFabricBuilder(buildsClient, build, multibuilders)
}

// newS2IBuilder is the internal factory function to create STIBuilder based on parameters. Used for testing.
func newFabricBuilder(buildsClient buildclientv1.BuildInterface, build *buildapiv1.Build, multibuilders []MulitiBuilderInterface) *FabricBuilder {
	// just create instance
	return &FabricBuilder{
		build:         build,
		client:        buildsClient,
		multibuilders: multibuilders,
	}
}

// Build executes S2I build based on configured builder, S2I builder factory
// and S2I config validator
func (s *FabricBuilder) Build() error {
	glog.V(4).Infof("Source build initializing %s ...", s.build.Name)
	for _, build := range s.multibuilders {
		err := build.Build()
		if err != nil {
			return err
		}
	}
	return nil
}

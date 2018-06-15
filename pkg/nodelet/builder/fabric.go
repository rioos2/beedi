package builder

import (
	buildapiv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	rioclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	buildclientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
)

type MulitiBuilderInterface interface {
	Build(build *buildapiv1.Build) error
}

// FabricBuilder performs an STI build given the build object
type FabricBuilder struct {
	aranClient    rioclientset.Interface
	client        buildclientv1.BuildInterface
	multibuilders []MulitiBuilderInterface
}

// NewFabricBuilder creates a new STIBuilder instance
func NewFabricBuilder(aranClient rioclientset.Interface, buildsClient buildclientv1.BuildInterface, multibuilders []MulitiBuilderInterface) *FabricBuilder {
	// delegate to internal implementation passing default implementation of builderFactory and validator
	return &FabricBuilder{
		aranClient:    aranClient,
		client:        buildsClient,
		multibuilders: multibuilders,
	}
}

// Build executes S2I build based on configured builder, S2I builder factory
// and S2I config validator
func (s *FabricBuilder) Build(build *buildapiv1.Build) error {
	glog.V(4).Infof("Source build initializing %s ...", build.Name)
	for _, builder := range s.multibuilders {
		err := builder.Build(build)
		if err != nil {
			return err
		}
	}
	return nil
}

package build

import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"

	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
)

// buildAssemblyCreationStrategy is used by the build controller to
// create a build assembly based on a build strategy
type buildAssemblyCreationStrategy interface {
	CreateBuildAssembly(build *buildapi.Build) (*v1.Assembly, error)
}

type typeBasedFactoryStrategy struct {
	dockerBuildStrategy buildAssemblyCreationStrategy
	sourceBuildStrategy buildAssemblyCreationStrategy
	customBuildStrategy buildAssemblyCreationStrategy
}

func (f *typeBasedFactoryStrategy) CreateBuildAssembly(build *buildapi.Build) (*v1.Assembly, error) {
	var assembly *v1.Assembly
	var err error
	switch {
	case build.Spec.Strategy.DockerStrategy != nil:
		assembly, err = f.dockerBuildStrategy.CreateBuildAssembly(build)
	case build.Spec.Strategy.SourceStrategy != nil:
		assembly, err = f.sourceBuildStrategy.CreateBuildAssembly(build)
	case build.Spec.Strategy.CustomStrategy != nil:
		assembly, err = f.customBuildStrategy.CreateBuildAssembly(build)
	case build.Spec.Strategy.JenkinsPipelineStrategy != nil:
		return nil, fmt.Errorf("creating a build assembly for Build %s/%s with the JenkinsPipeline strategy is not supported", build.Namespace, build.Name)
	default:
		return nil, fmt.Errorf("no supported build strategy defined for Build %s/%s", build.Namespace, build.Name)
	}

	if assembly != nil {
		if assembly.Annotations == nil {
			assembly.Annotations = map[string]string{}
		}
		assembly.Annotations[buildapi.BuildAnnotation] = build.Name
	}
	return assembly, err
}

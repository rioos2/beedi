package build

import (
	"fmt"
	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"

	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
)

type testAssemblyCreationStrategy struct {
	assembly *v1.Assembly
	err      error
}

func (s *testAssemblyCreationStrategy) CreateBuildAssembly(b *buildapi.Build) (*v1.Assembly, error) {
	return s.assembly, s.err
}

func TestStrategyCreateBuildAssembly(t *testing.T) {
	dockerBuildAssembly := &v1.Assembly{}
	sourceBuildAssembly := &v1.Assembly{}
	customBuildAssembly := &v1.Assembly{}

	dockerBuild := &buildapi.Build{}
	dockerBuild.Spec.Strategy.DockerStrategy = &buildapi.DockerBuildStrategy{}

	sourceBuild := &buildapi.Build{}
	sourceBuild.Spec.Strategy.SourceStrategy = &buildapi.SourceBuildStrategy{}

	customBuild := &buildapi.Build{}
	customBuild.Spec.Strategy.CustomStrategy = &buildapi.CustomBuildStrategy{}

	pipelineBuild := &buildapi.Build{}
	pipelineBuild.Spec.Strategy.JenkinsPipelineStrategy = &buildapi.JenkinsPipelineBuildStrategy{}

	strategy := &typeBasedFactoryStrategy{
		dockerBuildStrategy: &testAssemblyCreationStrategy{assembly: dockerBuildAssembly},
		sourceBuildStrategy: &testAssemblyCreationStrategy{assembly: sourceBuildAssembly},
		customBuildStrategy: &testAssemblyCreationStrategy{assembly: customBuildAssembly},
	}
	strategyErr := fmt.Errorf("error")
	errorStrategy := &typeBasedFactoryStrategy{
		dockerBuildStrategy: &testAssemblyCreationStrategy{err: strategyErr},
		sourceBuildStrategy: &testAssemblyCreationStrategy{err: strategyErr},
		customBuildStrategy: &testAssemblyCreationStrategy{err: strategyErr},
	}

	tests := []struct {
		strategy         buildAssemblyCreationStrategy
		build            *buildapi.Build
		expectedAssembly *v1.Assembly
		expectError      bool
	}{
		{
			strategy:         strategy,
			build:            dockerBuild,
			expectedAssembly: dockerBuildAssembly,
		},
		{
			strategy:         strategy,
			build:            sourceBuild,
			expectedAssembly: sourceBuildAssembly,
		},
		{
			strategy:         strategy,
			build:            customBuild,
			expectedAssembly: customBuildAssembly,
		},
		{
			strategy:    strategy,
			build:       pipelineBuild,
			expectError: true,
		},
		{
			strategy:    strategy,
			build:       &buildapi.Build{},
			expectError: true,
		},
		{
			strategy:    errorStrategy,
			build:       dockerBuild,
			expectError: true,
		},
		{
			strategy:    errorStrategy,
			build:       sourceBuild,
			expectError: true,
		},
		{
			strategy:    errorStrategy,
			build:       customBuild,
			expectError: true,
		},
	}

	for _, test := range tests {
		assembly, err := test.strategy.CreateBuildAssembly(test.build)
		if test.expectError {
			if err == nil {
				t.Errorf("Expected error but did not get one")
			}
			continue
		}
		if err != nil {
			t.Fatalf("unexpected error %v", err)
		}
		if assembly != test.expectedAssembly {
			t.Errorf("did not get expected assembly with build %#v", test.build)
		}
	}
}

package builder

//
// import (
// 	"errors"
// 	"fmt"
// 	buildapiv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
// 	"gitlab.com/rioos/beedi/pkg/client/clientset"
// 	buildclientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
// 	s2iapi "gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/api"
// 	"os"
// )
//
// type ChainCoreBuilder interface {
// 	Install() error
// }
//
// // S2IBuilder performs an STI build given the build object
// type SmartContract struct {
// 	builder      builderFactory
// 	validator    validator
// 	dockerClient DockerClient
// 	dockerSocket string
// 	build        *buildapiv1.Build
// 	client       buildclientv1.BuildInterface
// 	cgLimits     *s2iapi.CGroupLimits
// 	builder      map[string]ChainCoreBuilder
// 	aranClient   clientset.Interface
// }
//
// // NewS2IBuilder creates a new newSmartContract instance
// func NewSmartContract(dockerClient DockerClient, dockerSocket string, buildsClient buildclientv1.BuildInterface, build *buildapiv1.Build,
// 	cgLimits *s2iapi.CGroupLimits, builder map[string]ChainCoreBuilder, aranClient clientset.Interface) *SmartContract {
// 	// delegate to internal implementation passing default implementation of builderFactory and validator
// 	return newSmartContract(dockerClient, dockerSocket, buildsClient, build, runtimeBuilderFactory{}, runtimeConfigValidator{}, cgLimits, builder)
// }
//
// // newSmartContract is the internal factory function to create newSmartContract based on parameters. Used for testing.
// func newSmartContract(dockerClient DockerClient, dockerSocket string, buildsClient buildclientv1.BuildInterface, build *buildapiv1.Build,
// 	builder builderFactory, validator validator, cgLimits *s2iapi.CGroupLimits, builder map[string]ChainCoreBuilder, aranClient clientset.Interface) *SmartContract {
// 	// just create instance
// 	return &SmartContract{
// 		builder:      builder,
// 		validator:    validator,
// 		dockerClient: dockerClient,
// 		dockerSocket: dockerSocket,
// 		build:        build,
// 		client:       buildsClient,
// 		cgLimits:     cgLimits,
// 		builder:      builder,
// 		aranClient:   aranClient,
// 	}
// }
//
// // Build executes SmartContract build based on configured builder, SmartContract builder factory
// // and SmartContract config validator
// func (s *SmartContract) Build() error {
// 	for _, i := range s.builder {
// 		err := i.Install()
// 		if err != nil {
// 			return err
// 		}
// 	}
// }

package blockchain

//
// import (
// 	"errors"
// 	"fmt"
// 	"gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
// 	buildapiv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
// 	rioclientset "gitlab.com/rioos/beedi/pkg/client/clientset"
//
// 	"gitlab.com/rioos/beedi/pkg/bucket"
// 	buildclientv1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/build/v1"
// 	s2iapi "gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/api"
// 	"os"
// )
//
// // S2IBuilder performs an STI build given the build object
// type ChainCodeBuilder struct {
// 	build      *buildapiv1.Build
// 	client     buildclientv1.BuildInterface
// 	aranClient rioclientset.Interface
// }
//
// // NewS2IBuilder creates a new newSmartContract instance
// func NewChainCodeBuilder(buildsClient buildclientv1.BuildInterface, build *buildapiv1.Build, aranClient rioclientset.Interface) *ChainCodeBuilder {
// 	// delegate to internal implementation passing default implementation of builderFactory and validator
// 	return newSmartContract(buildsClient, build, aranClient)
// }
//
// // newSmartContract is the internal factory function to create newSmartContract based on parameters. Used for testing.
// func newChainCodeBuilder(buildsClient buildclientv1.BuildInterface, build *buildapiv1.Build, aranClient rioclientset.Interface) *ChainCodeBuilder {
// 	// just create instance
// 	return &ChainCodeBuilder{
// 		build:      build,
// 		client:     buildsClient,
// 		aranClient: aranClient,
// 	}
// }
//
// // Build executes SmartContract build based on configured builder, SmartContract builder factory
// // and SmartContract config validator
// func (cb *ChainCodeBuilder) Build() error {
//
// 	af := cb.aranClient.CoreV1().AssemblyFactorys().Get(cb.build.Id)
//
// 	bucket := bucketManager{c.aranClient, ""}
//
// 	loc := bucket.DownloadOption{}
//
// 	bucket.Download(loc)
//
// 	// Definition of the Fabric SDK properties
// 	fSetup := FabricSetup{
// 		// Channel parameters
// 		ChannelID:     "chainhero",
// 		ChannelConfig: bucket,
//
// 		// Chaincode parameters
// 		ChainCodeID:     "heroes-service",
// 		ChaincodeGoPath: os.Getenv("GOPATH"),
// 		ChaincodePath:   "github.com/chainHero/heroes-service/chaincode/",
// 		OrgAdmin:        "Admin",
// 		OrgName:         "Org1",
// 		ConfigFile:      "config.yaml",
//
// 		// User parameters
// 		UserName: "User1",
// 	}
//
// 	// Initialization of the Fabric SDK from the previously set properties
// 	err := fSetup.Initialize()
// 	if err != nil {
// 		fmt.Printf("Unable to initialize the Fabric SDK: %v\n", err)
// 	}
//
// 	// Install and instantiate the chaincode
// 	err = fSetup.InstallAndInstantiateCC()
// 	if err != nil {
// 		fmt.Printf("Unable to install and instantiate the chaincode: %v\n", err)
// 	}
//
// }

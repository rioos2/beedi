/*
Copyright (c) 2018 Rio Advancement Inc.
*/
package blockchain

import (
	"fmt"
	buildapiv1 "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/bucket"
	buildutil "gitlab.com/rioos/beedi/pkg/build/util"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"

	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/builder/blockchain/fabric"
)

type ChainCodeBuilder interface {
	Install(sourceDir string, sf *corev1.StacksFactory) error
}

type SmartContract struct {
	bucketManager bucket.Manager
	aranClient    clientset.Interface
	builders      map[string]ChainCodeBuilder
}

// NewS2IBuilder creates a new newSmartContract instance
func NewSmartContract(
	aranClient clientset.Interface,
	bucketManager bucket.Manager) *SmartContract {

	builders := map[string]ChainCodeBuilder{
		corev1.RioOSFabric: fabric.NewFabricChaincodeBuilder(aranClient, bucketManager),
	}

	return &SmartContract{
		bucketManager: bucketManager,
		aranClient:    aranClient,
		builders:      builders,
	}
}

// Build executes SmartContract build based on configured builder, SmartContract builder factory
// and SmartContract config validator
func (s *SmartContract) Build(build *buildapiv1.Build) error {

	srcDir := buildutil.GetBuildSourcePath(build.Name)

	af_id := build.OwnerID(corev1.KindAssemblyFactory)
	af, err := s.aranClient.CoreV1().AssemblyFactorys().Get(af_id, metav1.GetOptions{})
	if err != nil {
		return err
	}

	sf_id := af.Metadata[corev1.RioOSBlockChainNetworkId]

	sf, err := s.aranClient.CoreV1().StacksFactorys().Get(sf_id, metav1.GetOptions{})
	if err != nil {
		return err
	}
	mgr, err := s.getManager(corev1.RioOSFabric)
	if err != nil {
		return err
	}
	return mgr.Install(srcDir, sf)
}

func (s *SmartContract) getManager(key string) (ChainCodeBuilder, error) {
	if mgr, ok := s.builders[key]; ok {
		return mgr, nil
	}
	return nil, fmt.Errorf("Failed to get builder (%s) not initialized", key)
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package hyperledger

import (
	"fmt"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	bucketv1 "gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	v1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/blockchain/api"
	genesisconfig "gitlab.com/rioos/beedi/pkg/blockchain/network/config/hyperledger/configtxgen/localconfig"
	"gitlab.com/rioos/beedi/pkg/bucket"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	coreinformers "gitlab.com/rioos/beedi/pkg/client/informers/core/v1"
	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/tar"
	"gitlab.com/rioos/beedi/rio.io/source-to-image/pkg/util/fs"
	"path"
)

type GenTool interface {
	Generate(interface{}, string) error
	GetName() string
}

var (
	tools            map[string]GenTool
	defaultUserCount int = 1
)

// HyperledgerGenerator is the API client used by the generator
type HyperledgerGenerator struct {
	aranClient clientset.Interface
	// factorLister can list/get blockchainfactorys from the shared informer's store
	factorLister corelisters.StacksFactoryLister
	// assemblyFactorLister can list/get assemblyfactorys from the shared informer's store
	assemblyFactoryLister corelisters.AssemblyFactoryLister
	// assemblyLister can list/get assembly sets from the shared informer's store
	assemblyLister corelisters.AssemblyLister
	// serviceLister can list/get sevices from the shared informer's store
	serviceLister corelisters.ServiceLister

	defaultTempGeneratorDir string

	bucketManager bucket.Manager
}

// NewHyperledgerGenerator creates a new NewHyperledgerGenerator.
func NewHyperledgerGenerator(
	factoryInformer coreinformers.StacksFactoryInformer,
	assemblyFactoryInformer coreinformers.AssemblyFactoryInformer,
	assemblyInformer coreinformers.AssemblyInformer,
	serviceInformer coreinformers.ServiceInformer,
	client clientset.Interface,
	tempDir string) *HyperledgerGenerator {
	return &HyperledgerGenerator{
		aranClient:              client,
		factorLister:            factoryInformer.Lister(),
		assemblyFactoryLister:   assemblyFactoryInformer.Lister(),
		assemblyLister:          assemblyInformer.Lister(),
		serviceLister:           serviceInformer.Lister(),
		defaultTempGeneratorDir: tempDir,
		bucketManager:           bucket.NewManager(client, tempDir),
	}
}

func (h *HyperledgerGenerator) Generate(sf *v1.StacksFactory, path string) (string, error) {
	tool, ok := tools[v1.RioOSFabricConfigTx]
	if !ok {
		return "", fmt.Errorf("Crypto gen tool not initialized yet")
	}
	cryptoConfig, err := h.hyperledgerConfig(sf)
	if err != nil {
		return "", fmt.Errorf("Failed to generate crypto config err: %v", err)
	}

	if err := tool.Generate(cryptoConfig, path); err != nil {
		return "", fmt.Errorf("Failed to generate crypto config err: %v", err)
	}

	txConfig, err := h.hyperledgerConfigTx(sf, path, cryptoConfig)
	if err != nil {
		return "", fmt.Errorf("Failed to generate configtx err: %v", err)
	}
	tool, ok = tools[v1.RioOSFabricConfigTx]
	if !ok {
		return "", fmt.Errorf("Crypto gen tool not initialized yet")
	}

	if err := tool.Generate(txConfig, path); err != nil {
		return "", fmt.Errorf("Failed to generate configtx err: %v", err)
	}
	t := tar.New(fs.NewFileSystem())
	fileName, err := t.CreateTarFile("", path)
	if err != nil {
		return fileName, err
	}
	glog.Infof("Generated configarations compressed to (%s)", fileName)
	return fileName, nil
}

func (h *HyperledgerGenerator) hyperledgerConfig(sf *v1.StacksFactory) (*api.CryptoConfig, error) {
	allFactorys, err := h.assemblyFactoryLister.AssemblyFactorys(sf.Account).List(labels.Everything())
	allAssemblys, err := h.assemblyLister.Assemblys(sf.Account).List(labels.Everything())
	if err != nil {
		return nil, err
	}

	// Ignore inactive assemblys.
	var peers []*v1.Assembly
	for _, af := range allFactorys {
		for _, assembly := range allAssemblys {
			if assembly.OwnerID(apihelpers.GetKind(v1.AssemblyFactory{})) == af.Id {
				if _, ok := assembly.Metadata[v1.RioOSFabricPeers]; ok {
					peers = append(peers, assembly)
				}
			}
		}
	}
	orgName := sf.Metadata[v1.RioOSFabricOrgName]
	ordererName := sf.Metadata[v1.RioOSFabricOrdererName]
	ordererOrgDomain := sf.Metadata[v1.RioOSFabricOrdererOrgDomainName]
	peerOrgDomain := sf.Metadata[v1.RioOSFabricPeerOrgDomainName]

	var peerOrgs []api.OrgSpec
	var orderOrgs []api.OrgSpec

	orderOrgs = append(orderOrgs, api.OrgSpec{
		Name:   ordererName,
		Domain: ordererOrgDomain,
		Specs:  []api.NodeSpec{{Hostname: strings.ToLower(ordererName)}},
		Users:  api.UsersSpec{defaultUserCount},
	})

	peerOrgs = append(peerOrgs, api.OrgSpec{
		Name:     orgName,
		Domain:   peerOrgDomain,
		Template: api.NodeTemplate{Count: len(peers)},
		Users:    api.UsersSpec{defaultUserCount},
	})

	config := &api.CryptoConfig{
		OrdererOrgs: orderOrgs,
		PeerOrgs:    peerOrgs,
	}

	return config, nil
}

func (h *HyperledgerGenerator) hyperledgerConfigTx(sf *v1.StacksFactory, path string, cryptConfig *api.CryptoConfig) (*api.ConfigtxOpt, error) {
	config := api.DefaultConfigTxOpt()
	allFactorys, err := h.assemblyFactoryLister.AssemblyFactorys(sf.Account).List(labels.Everything())
	allAssemblys, err := h.assemblyLister.Assemblys(sf.Account).List(labels.Everything())
	if err != nil {
		return nil, err
	}

	// Ignore inactive assemblys.
	var peers []*v1.Assembly
	for _, af := range allFactorys {
		for _, assembly := range allAssemblys {
			if assembly.OwnerID(apihelpers.GetKind(v1.AssemblyFactory{})) == af.Id {
				if _, ok := assembly.Metadata[v1.RioOSFabricPeers]; ok {
					peers = append(peers, assembly)
				}
			}
		}
	}
	orgs := make([]*genesisconfig.Organization, 0)
	// TODO: update profile orgs
	// profileOrgs := make([]*genesisconfig.Organization, 0)
	for _, peer := range cryptConfig.PeerOrgs {
		org := &genesisconfig.Organization{
			Name:           peer.Name,
			ID:             fmt.Sprintf("%sMSP", peer.Name),
			AdminPrincipal: genesisconfig.MemberRoleAdminPrincipal,
			AnchorPeers:    []*genesisconfig.AnchorPeer{},
		}
		org.MSPDir = fmt.Sprintf("%s/crypto-config/peerOrganizations/%s/msp", path, peer.Domain)
		for _, peer := range peers {
			org.AnchorPeers = append(org.AnchorPeers, &genesisconfig.AnchorPeer{
				Host: peer.Name,
				Port: 7051,
			})
		}

		orgs = append(orgs, org)
	}

	for _, orderer := range cryptConfig.OrdererOrgs {
		org := &genesisconfig.Organization{
			Name:           orderer.Name,
			ID:             fmt.Sprintf("%sMSP", orderer.Name),
			AdminPrincipal: genesisconfig.MemberRoleAdminPrincipal,
		}
		org.MSPDir = fmt.Sprintf("%s/crypto-config/ordererOrganizations/%s/msp", path, orderer.Domain)
		orgs = append(orgs, org)
	}
	config.ConfigTx.Organizations = orgs
	return config, nil
}

func (h *HyperledgerGenerator) PreOperation(sf *v1.StacksFactory, output string) error {
	bucket := &bucketv1.Bucket{}
	bucket.Name = bucketv1.RioOSDefaultBucket
	bucket.Account = sf.Account
	glog.V(4).Info("Start PreOperation create bucket (%s) on remote storage", bucketv1.RioOSDefaultBucket)
	buckets, err := h.aranClient.BucketV1().Buckets().ListByAccount(sf.Account, metav1.ListOptions{})
	if err != nil {
		return fmt.Errorf("Failed to get bucket information err:(%v)", err)
	}
	if buckets == nil {
		bucket, err = h.aranClient.BucketV1().Buckets().Create(bucket)
		if err != nil {
			return err
		}
	}
	for _, bucket := range buckets.Items {
		if bucket.Name == bucketv1.RioOSDefaultBucket {
			glog.V(4).Info("Bucket exist with name %s", bucketv1.RioOSDefaultBucket)
		}
	}
	glog.V(4).Info(" %s bucket successfully created", bucket.Name)
	return nil
}

func (h *HyperledgerGenerator) PostOperation(sf *v1.StacksFactory, output string) error {
	glog.Errorf("Start PostOperation upload file (%s) to remote storage")

	bucketName := sf.Metadata[v1.RioOSUserBucketName]
	if len(bucketName) <= 0 {
		return fmt.Errorf("Upload bucket name is empty, check whether user bucket is created or not ?")
	}

	err := h.bucketManager.Upload(bucketv1.UploadOption{
		Account:       sf.Account,
		BucketName:    bucketName,
		FileName:      fmt.Sprintf("%s.%s", sf.Name, v1.DefaultCompressorExtension),
		LocalFilePath: output})

	buckets, err := h.aranClient.BucketV1().Buckets().ListByAccount(sf.Account, metav1.ListOptions{})
	if err != nil {
		return err
	}
	for _, bucket := range buckets.Items {
		if bucket.Name == bucketv1.RioOSDefaultBucket {
			settingMap := &v1.SettingMap{
				ObjectMeta: apihelpers.FormObjectMeta(bucket, bucket.Id, apihelpers.ConcatRandonString(bucket.Name, 3)),
				TypeMeta:   apihelpers.TypeMeta(v1.SettingMap{}),
				Data: map[string]string{
					v1.RioOSSettingMapType: v1.RioOSAPIserverStorage,
				},
				Metadata: map[string]string{
					v1.RioOSUserBucketName:        bucketName,
					v1.RioOSBucketFileNameWithExt: path.Base(output),
				},
			}
			settingmap, err := h.aranClient.CoreV1().SettingMaps(sf.Account).Create(settingMap)
			if err != nil {
				return err
			}
			glog.V(4).Info("Setting map %s successfully created", settingmap.Name)
			volData := createVolumeData(settingmap)
			vol, err := h.aranClient.CoreV1().Volumes().Create(volData)
			if err != nil {
				return err
			}
			glog.V(4).Info("Volume %s created successfully", vol.Name)
		}
	}
	return err
}

func createVolumeData(settingmap *v1.SettingMap) *v1.Volume {
	block := true
	volData := &v1.Volume{
		ObjectMeta: apihelpers.FormObjectMeta(settingmap, settingmap.Id, apihelpers.ConcatRandonString(settingmap.Name, 3)),
		TypeMeta:   apihelpers.TypeMeta(v1.Volume{}),
		VolumeSource: v1.VolumeSource{
			SettingMap: &v1.SettingMapVolumeSource{
				LocalObjectReference: v1.LocalObjectReference{
					Name: settingmap.Name,
				},
			},
		},
	}
	own := metav1.OwnerReference{
		APIVersion:         settingmap.APIVersion,
		Kind:               settingmap.Kind,
		UID:                settingmap.Id,
		Name:               settingmap.Name,
		BlockOwnerDeletion: &block,
	}
	volData.ObjectMeta.OwnerReferences = append(volData.ObjectMeta.OwnerReferences, own)
	volData.Status = v1.VolumeStatus{
		Phase:      v1.VolumeReady,
		Conditions: []v1.VolumeCondition{},
	}
	return volData
}

func Register(name string, mgr GenTool) {
	if _, ok := tools[name]; !ok {
		glog.Infof("Register new generator manager", name)
		tools[name] = mgr
		return
	}
	tools[name] = mgr
	glog.Infof("Update old generator manager(%s) ", name)
}

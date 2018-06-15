/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package chaincode

import (
	"fmt"
	chmgmt "github.com/hyperledger/fabric-sdk-go/pkg/client/channel"
	eventclient "github.com/hyperledger/fabric-sdk-go/pkg/client/event"
	mspclient "github.com/hyperledger/fabric-sdk-go/pkg/client/msp"
	resmgmt "github.com/hyperledger/fabric-sdk-go/pkg/client/resmgmt"
	"github.com/hyperledger/fabric-sdk-go/pkg/common/providers/msp"
	fabconfig "github.com/hyperledger/fabric-sdk-go/pkg/core/config"
	packager "github.com/hyperledger/fabric-sdk-go/pkg/fab/ccpackager/gopackager"
	"github.com/hyperledger/fabric-sdk-go/pkg/fabsdk"
	// "github.com/hyperledger/fabric/common/cauthdsl"
	"github.com/hyperledger/fabric-sdk-go/third_party/github.com/hyperledger/fabric/common/cauthdsl"
	"time"
)

// FabricSetup implementation
type FabricSetup struct {
	ConfigData      []byte
	ConfigFile      string
	OrgID           string
	ChannelID       string
	ChainCodeID     string
	initialized     bool
	ChannelConfig   string
	ChaincodeGoPath string
	ChaincodePath   string
	OrgAdmin        string
	OrgName         string
	UserName        string
	eventClient     *eventclient.Client
	chclient        *chmgmt.Client
	client          *resmgmt.Client
	sdk             *fabsdk.FabricSDK
}

// Initialize reads the configuration file and sets up the client, chain and event hub
func (setup *FabricSetup) Initialize() error {

	// Add parameters for the initialization
	if setup.initialized {
		return fmt.Errorf("sdk already initialized")
	}

	if len(setup.ConfigData) > 0 && setup.sdk == nil {
		sdk, err := fabsdk.New(fabconfig.FromRaw(setup.ConfigData, setup.ChannelConfig, fabconfig.WithEnvPrefix("")))
		if err != nil {
			return fmt.Errorf("failed to create sdk: %v", err)
		}
		setup.sdk = sdk
	}

	// Initialize the SDK with the configuration file
	if setup.sdk != nil && setup.ConfigFile != "" {
		sdk, err := fabsdk.New(fabconfig.FromFile(setup.ConfigFile))
		if err != nil {
			return fmt.Errorf("failed to create sdk: %v", err)
		}
		setup.sdk = sdk
	}

	chContext := setup.sdk.ChannelContext(setup.ChannelID, fabsdk.WithUser(setup.OrgName))
	eclient, err := eventclient.New(chContext)
	if err != nil {
		return fmt.Errorf("failed to create new channel management client: %v", err)
	}

	setup.eventClient = eclient

	cclient, err := chmgmt.New(chContext)
	if err != nil {
		return fmt.Errorf("failed to create new channel management client: %v", err)
	}
	setup.chclient = cclient
	// The resource management client is a client API for managing system resources
	// It will allow us to directly interact with the blockchain. It can be associated with the admin status

	rclient, err := resmgmt.New(setup.sdk.Context(fabsdk.WithUser(setup.OrgAdmin)))
	if err != nil {
		return fmt.Errorf("failed to create new resource management client: %v", err)
	}
	setup.client = rclient

	mspClient, err := mspclient.New(setup.sdk.Context(), mspclient.WithOrg(setup.OrgID))
	if err != nil {
		return fmt.Errorf("failed to get session for %s, %s: %s", setup.OrgName, setup.OrgAdmin, err)
	}

	adminIdentity, err := mspClient.GetSigningIdentity(setup.OrgAdmin)
	if err != nil {
		return fmt.Errorf("failed to get session for %s, %s: %s", setup.OrgName, setup.OrgAdmin, err)
	}

	adminIdentitys := []msp.SigningIdentity{adminIdentity}

	// Creation of the channel chainhero. A channel can be understood as a private network inside the main network between two or more specific network Organizations
	// The channel is defined by its : Organizations, anchor peer (A peer node that all other peers can discover and communicate with. Every Organizations have one), the shared ledger, chaincode application(s) and the ordering service node(s)
	// Each transaction on the network is executed on a channel.
	req := resmgmt.SaveChannelRequest{
		ChannelID:         setup.ChannelID,
		ChannelConfigPath: setup.ChannelConfig,
		SigningIdentities: adminIdentitys,
	}

	if _, err = setup.client.SaveChannel(req); err != nil {
		return fmt.Errorf("failed to create channel: %v", err)
	}

	// Allow orderer to process channel creation
	time.Sleep(time.Second * 5)

	// Org peers join channel
	if err = setup.client.JoinChannel(setup.ChannelID); err != nil {
		return fmt.Errorf("org peers failed to join the channel: %v", err)
	}

	fmt.Printf("Initialization Successful")
	setup.initialized = true
	return nil
}

func (setup *FabricSetup) InstallAndInstantiateCC() error {

	// Create a new go lang chaincode package and initializing it with our chaincode
	ccPkg, err := packager.NewCCPackage(setup.ChaincodePath, setup.ChaincodeGoPath)
	if err != nil {
		return fmt.Errorf("failed to create chaincode package: %v", err)
	}

	// Install our chaincode on org peers
	// The resource management client send the chaincode to all peers in its channel in order for them to store it and interact with it later
	installCCReq := resmgmt.InstallCCRequest{Name: setup.ChainCodeID, Path: setup.ChaincodePath, Version: "1.0", Package: ccPkg}
	_, err = setup.client.InstallCC(installCCReq)
	if err != nil {
		return fmt.Errorf("failed to install cc to org peers %v", err)
	}

	// Set up chaincode policy
	// The chaincode policy is required if your transactions must follow some specific rules
	// If you don't provide any policy every transaction will be endorsed, and it's probably not what you want
	// In this case, we set the rule to : Endorse the transaction if the transaction have been signed by a member from the org "org1.hf.chainhero.io"
	ccPolicy := cauthdsl.SignedByAnyMember([]string{"org1.hf.chainhero.io"})

	// Instantiate our chaincode on org peers
	// The resource management client tells to all peers in its channel to instantiate the chaincode previously installed
	_, err = setup.client.InstantiateCC(setup.ChannelID, resmgmt.InstantiateCCRequest{Name: setup.ChainCodeID, Path: setup.ChaincodePath, Version: "1.0", Args: [][]byte{[]byte("init")}, Policy: ccPolicy})
	if err != nil {
		return fmt.Errorf("failed to instantiate the chaincode: %v", err)
	}

	// // Channel client is used to query and execute transactions
	// setup.client, err = setup.sdk.NewClient(fabsdk.WithUser(setup.UserName)).Channel(setup.ChannelID)
	// if err != nil {
	// 	return fmt.Errorf("failed to create new channel client: %v", err)
	// }

	rclient, err := resmgmt.New(setup.sdk.Context(fabsdk.WithUser(setup.UserName)))
	if err != nil {
		return fmt.Errorf("failed to create new resource management client: %v", err)
	}
	setup.client = rclient

	fmt.Printf("Chaincode Installation & Instantiation Successful")
	return nil
}

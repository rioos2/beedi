/* Copyright (c) 2018 Rio Advancement Inc. */

package configtxgen

import (
	"encoding/json"
	"fmt"
	"gopkg.in/yaml.v2"
	"io/ioutil"
	"os"

	"github.com/hyperledger/fabric/bccsp/factory"
	"github.com/hyperledger/fabric/common/channelconfig"
	"github.com/hyperledger/fabric/common/flogging"
	"github.com/hyperledger/fabric/common/tools/protolator"
	cb "github.com/hyperledger/fabric/protos/common"
	pb "github.com/hyperledger/fabric/protos/peer"
	"github.com/hyperledger/fabric/protos/utils"
	"gitlab.com/rioos/beedi/pkg/blockchain/network/config/hyperledger/configtxgen/encoder"
	genesisconfig "gitlab.com/rioos/beedi/pkg/blockchain/network/config/hyperledger/configtxgen/localconfig"

	"github.com/pkg/errors"
)

var exitCode = 0

var logger = flogging.MustGetLogger("common/tools/configtxgen")

const (
	defaultComposerGenesis = "composer-genesis.block"
	defaultComposerChennel = "composer-channel.tx"
)

func init() {
	hyperledger.Register(&configtxGen{name: "rioos_sh_configtxgen"})
}

type confgitxOptions struct {
	outputBlock             string
	outputChannelCreateTx   string
	profile                 string
	channelID               string
	inspectBlock            string
	inspectChannelCreateTx  string
	outputAnchorPeersUpdate string
	asOrg                   string
	printOrg                string
}

type configtxGen struct {
	name string
}

func (c *configtxGen) GetName() string {
	c.name
}

func (c *configtxGen) Generate(obj interface{}, path string) error {
	config, ok := obj.(*api.ConfigtxOpt)
	if !ok {
		fmt.Errorf("Unsupported config struct %#v", obj)
	}
	// by default search configtx file at FABRIC_CFG_PATH
	// export FABRIC_CFG_PATH=$PWD
	os.Setenv(DefaultConfigPathEnv, path)
	// Write configtx if not present
	configFile := Prefix + ".yaml"
	// configByte, err := json.Marshal(config.ConfigTx)
	// if err != nil {
	// 	return err
	// }

	configByte, err := yaml.Marshal(config.ConfigTx)
	if err != nil {
		return err
	}
	err := ioutil.WriteFile(filepath.Join(path, configFile), configByte, 0644)
	if err != nil {
		return fmt.Errorf("Error writing file (%s) : %s", configFile, err)
	}
	// configtxgen -profile ComposerOrdererGenesis -outputBlock ./composer-genesis.block
	err = configtxgen(confgitxOptions{profile: config.ComposerOrdererGenesis, outputBlock: defaultComposerGenesis})
	if err != nil {
		return fmt.Errorf("Error writing composer-genesis (%s) : %s", configFile, err)
	}
	// configtxgen -profile ComposerChannel -outputCreateChannelTx ./composer-channel.tx -channelID composerchannel
	err = configtxgen(confgitxOptions{
		profile:     config.ComposerChannel,
		outputBlock: defaultComposerGenesis,
		channelID:   config.ChannelID,
	})
	if err != nil {
		return fmt.Errorf("Error writing composer-genesis (%s) : %s", configFile, err)
	}
	return nil
}

func doOutputBlock(config *genesisconfig.Profile, channelID string, outputBlock string) error {
	pgen := encoder.New(config)
	logger.Info("Generating genesis block")
	if config.Consortiums == nil {
		logger.Warning("Genesis block does not contain a consortiums group definition.  This block cannot be used for orderer bootstrap.")
	}
	genesisBlock := pgen.GenesisBlockForChannel(channelID)
	logger.Info("Writing genesis block")
	err := ioutil.WriteFile(outputBlock, utils.MarshalOrPanic(genesisBlock), 0644)
	if err != nil {
		return fmt.Errorf("Error writing genesis block: %s", err)
	}
	return nil
}

func doOutputChannelCreateTx(conf *genesisconfig.Profile, channelID string, outputChannelCreateTx string) error {
	logger.Info("Generating new channel configtx")

	configtx, err := encoder.MakeChannelCreationTransaction(channelID, nil, nil, conf)
	if err != nil {
		return err
	}

	logger.Info("Writing new channel tx")
	err = ioutil.WriteFile(outputChannelCreateTx, utils.MarshalOrPanic(configtx), 0644)
	if err != nil {
		return fmt.Errorf("Error writing channel create tx: %s", err)
	}
	return nil
}

func doOutputAnchorPeersUpdate(conf *genesisconfig.Profile, channelID string, outputAnchorPeersUpdate string, asOrg string) error {
	logger.Info("Generating anchor peer update")
	if asOrg == "" {
		return fmt.Errorf("Must specify an organization to update the anchor peer for")
	}

	if conf.Application == nil {
		return fmt.Errorf("Cannot update anchor peers without an application section")
	}

	var org *genesisconfig.Organization
	for _, iorg := range conf.Application.Organizations {
		if iorg.Name == asOrg {
			org = iorg
		}
	}

	if org == nil {
		return fmt.Errorf("No organization name matching: %s", asOrg)
	}

	anchorPeers := make([]*pb.AnchorPeer, len(org.AnchorPeers))
	for i, anchorPeer := range org.AnchorPeers {
		anchorPeers[i] = &pb.AnchorPeer{
			Host: anchorPeer.Host,
			Port: int32(anchorPeer.Port),
		}
	}

	configUpdate := &cb.ConfigUpdate{
		ChannelId: channelID,
		WriteSet:  cb.NewConfigGroup(),
		ReadSet:   cb.NewConfigGroup(),
	}

	// Add all the existing config to the readset
	configUpdate.ReadSet.Groups[channelconfig.ApplicationGroupKey] = cb.NewConfigGroup()
	configUpdate.ReadSet.Groups[channelconfig.ApplicationGroupKey].Version = 1
	configUpdate.ReadSet.Groups[channelconfig.ApplicationGroupKey].ModPolicy = channelconfig.AdminsPolicyKey
	configUpdate.ReadSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name] = cb.NewConfigGroup()
	configUpdate.ReadSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Values[channelconfig.MSPKey] = &cb.ConfigValue{}
	configUpdate.ReadSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Policies[channelconfig.ReadersPolicyKey] = &cb.ConfigPolicy{}
	configUpdate.ReadSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Policies[channelconfig.WritersPolicyKey] = &cb.ConfigPolicy{}
	configUpdate.ReadSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Policies[channelconfig.AdminsPolicyKey] = &cb.ConfigPolicy{}

	// Add all the existing at the same versions to the writeset
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey] = cb.NewConfigGroup()
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Version = 1
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].ModPolicy = channelconfig.AdminsPolicyKey
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name] = cb.NewConfigGroup()
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Version = 1
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].ModPolicy = channelconfig.AdminsPolicyKey
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Values[channelconfig.MSPKey] = &cb.ConfigValue{}
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Policies[channelconfig.ReadersPolicyKey] = &cb.ConfigPolicy{}
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Policies[channelconfig.WritersPolicyKey] = &cb.ConfigPolicy{}
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Policies[channelconfig.AdminsPolicyKey] = &cb.ConfigPolicy{}
	configUpdate.WriteSet.Groups[channelconfig.ApplicationGroupKey].Groups[org.Name].Values[channelconfig.AnchorPeersKey] = &cb.ConfigValue{
		Value:     utils.MarshalOrPanic(channelconfig.AnchorPeersValue(anchorPeers).Value()),
		ModPolicy: channelconfig.AdminsPolicyKey,
	}

	configUpdateEnvelope := &cb.ConfigUpdateEnvelope{
		ConfigUpdate: utils.MarshalOrPanic(configUpdate),
	}

	update := &cb.Envelope{
		Payload: utils.MarshalOrPanic(&cb.Payload{
			Header: &cb.Header{
				ChannelHeader: utils.MarshalOrPanic(&cb.ChannelHeader{
					ChannelId: channelID,
					Type:      int32(cb.HeaderType_CONFIG_UPDATE),
				}),
			},
			Data: utils.MarshalOrPanic(configUpdateEnvelope),
		}),
	}

	logger.Info("Writing anchor peer update")
	err := ioutil.WriteFile(outputAnchorPeersUpdate, utils.MarshalOrPanic(update), 0644)
	if err != nil {
		return fmt.Errorf("Error writing channel anchor peer update: %s", err)
	}
	return nil
}

func doInspectBlock(inspectBlock string) error {
	logger.Info("Inspecting block")
	data, err := ioutil.ReadFile(inspectBlock)
	if err != nil {
		return fmt.Errorf("Could not read block %s", inspectBlock)
	}

	logger.Info("Parsing genesis block")
	block, err := utils.UnmarshalBlock(data)
	if err != nil {
		return fmt.Errorf("error unmarshaling to block: %s", err)
	}
	err = protolator.DeepMarshalJSON(os.Stdout, block)
	if err != nil {
		return fmt.Errorf("malformed block contents: %s", err)
	}
	return nil
}

func doInspectChannelCreateTx(inspectChannelCreateTx string) error {
	logger.Info("Inspecting transaction")
	data, err := ioutil.ReadFile(inspectChannelCreateTx)
	if err != nil {
		return fmt.Errorf("could not read channel create tx: %s", err)
	}

	logger.Info("Parsing transaction")
	env, err := utils.UnmarshalEnvelope(data)
	if err != nil {
		return fmt.Errorf("Error unmarshaling envelope: %s", err)
	}

	err = protolator.DeepMarshalJSON(os.Stdout, env)
	if err != nil {
		return fmt.Errorf("malformed transaction contents: %s", err)
	}

	return nil
}

func doPrintOrg(t *genesisconfig.TopLevel, printOrg string) error {
	for _, org := range t.Organizations {
		if org.Name == printOrg {
			og, err := encoder.NewOrdererOrgGroup(org)
			if err != nil {
				return errors.Wrapf(err, "bad org definition for org %s", org.Name)
			}

			if err := protolator.DeepMarshalJSON(os.Stdout, &cb.DynamicConsortiumOrgGroup{ConfigGroup: og}); err != nil {
				return errors.Wrapf(err, "malformed org definition for org: %s", org.Name)
			}
			return nil
		}
	}
	return errors.Errorf("organization %s not found", printOrg)
}

func configtxgen(opts confgitxOptions) error {
	factory.InitFactories(nil)
	var profileConfig *genesisconfig.Profile
	if opts.outputBlock != "" || opts.outputChannelCreateTx != "" || opts.outputAnchorPeersUpdate != "" {
		profileConfig = genesisconfig.Load(profile)
	}

	topLevelConfig := genesisconfig.LoadTopLevel()
	//TODO: Handle Error
	if opts.outputBlock != "" {
		if err := doOutputBlock(profileConfig, opts.channelID, opts.outputBlock); err != nil {
			logger.Errorf("Error on outputBlock: %s", err)
			return err
		}
	}

	if opts.outputChannelCreateTx != "" {
		if err := doOutputChannelCreateTx(profileConfig, opts.channelID, opts.outputChannelCreateTx); err != nil {
			logger.Errorf("Error on outputChannelCreateTx: %s", err)
			return err
		}
	}

	if opts.inspectBlock != "" {
		if err := doInspectBlock(opts.inspectBlock); err != nil {
			logger.Errorf("Error on inspectBlock: %s", err)
			return err
		}
	}

	if opts.inspectChannelCreateTx != "" {
		if err := doInspectChannelCreateTx(opts.inspectChannelCreateTx); err != nil {
			logger.Errorf("Error on inspectChannelCreateTx: %s", err)
			return err
		}
	}

	if opts.outputAnchorPeersUpdate != "" {
		if err := doOutputAnchorPeersUpdate(profileConfig, opts.channelID, opts.outputAnchorPeersUpdate, opts.asOrg); err != nil {
			logger.Errorf("Error on inspectChannelCreateTx: %s", err)
			return err
		}
	}

	if opts.printOrg != "" {
		if err := doPrintOrg(topLevelConfig, opts.printOrg); err != nil {
			logger.Errorf("Error on printOrg: %s", err)
			return err
		}
	}
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package api

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	genesisconfig "gitlab.com/rioos/beedi/pkg/blockchain/network/config/hyperledger/configtxgen/localconfig"
)

func defaultConfigTxGen() *genesisconfig.TopLevel {
	return genesisconfig.DefaultTopLevel()
}
func DefaultConfigTxOpt() *ConfigtxOpt {
	return &ConfigtxOpt{
		ConfigTx:               defaultConfigTxGen(),
		ChannelID:              v1.DefaultComposerChannelID,
		ComposerOrdererGenesis: v1.DefaultComposerOrdererGenesisBlock,
		ComposerChannel:        v1.DefaultComposerChannelTx,
	}
}

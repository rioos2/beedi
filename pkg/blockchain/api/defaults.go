/* Copyright (c) 2018 Rio Advancement Inc. */

package api

import (
	genesisconfig "gitlab.com/rioos/beedi/pkg/blockchain/network/config/hyperledger/configtxgen/localconfig"
)

func defaultConfigTxGen() *genesisconfig.TopLevel {
	return genesisconfig.DefaultTopLevel()
}
func DefaultConfigTxOpt() *ConfigtxOpt {
	return &ConfigtxOpt{
		ConfigTx:               defaultConfigTxGen(),
		ChannelID:              "composerchannel",
		ComposerOrdererGenesis: "ComposerOrdererGenesis",
		ComposerChannel:        "ComposerChannel",
	}
}

// Copyright (c) 2018 Rio Advancement Inc.

package oned

import (
	"github.com/megamsys/opennebula-go/api"
	//"github.com/golang/glog"
)

func (one *Opennebula) NewCompute(cfg *Config) (err error) {
	one.client, err = one.newClient(cfg)
	return
}

func (one *Opennebula) newClient(cfg *Config) (*api.Rpc, error) {
	return nil, nil
	//	return api.NewClient(map[string]string{api.ENDPOINT: cfg.Global.AuthUrl, api.USERID: cfg.Global.Username, api.PASSWORD: cfg.Global.Password})
}

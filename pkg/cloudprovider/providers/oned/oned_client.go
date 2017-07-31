/*
Copyright 2017 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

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

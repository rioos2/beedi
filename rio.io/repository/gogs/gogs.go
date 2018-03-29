/*
Copyright 2018 The Rio Advancement Inc
*/

package gogs

import (
	"github.com/gogits/go-gogs-client"
	"github.com/golang/glog"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/rio.io/repository"
)

func init() {
	repository.Register(buildapi.GogsWebHookBuildTriggerType, gogsManager{})
}

type gogsManager struct{}

//https://github.com/gogits/go-gogs-client/wiki/Repositories-Webhooks
//http://base_url/api/v1/")
func (gogsManager) client(url, tok string) (*gogs.Client, error) {
	return gogs.NewClient(url, tok), nil
}

func (m gogsManager) CreateHook(r repository.Repository) (string, error) {
	baseUrl := r.GetURL()
	client, err := m.client(baseUrl, r.GetToken())
	if err != nil {
		return "", err
	}
	opts := gogs.CreateHookOption{
		Type:   "gogs",
		Config: map[string]string{"content_type": "json", "url": fmt.Sprintf("%s/%s", baseUrl, "hook")},
		Events: []string{"push"},
		Active: true,
	}
	hook, err := client.CreateRepoHook(r.GetUserName(), r.GetRepo(), opts)
	if err != nil {
		return "", err
	}
	glog.V(4).Infof("Hook created successfully at %v %s", hook.Created, hook.URL)
	return fmt.Sprintf("%v", hook.ID), nil
}

func (m gogsManager) RemoveHook(r repository.Repository) error {
	baseUrl := r.GetURL()
	client, err := m.client(baseUrl, r.GetToken())
	if err != nil {
		return err
	}
	return client.DeleteRepoHook(r.GetUserName(), r.GetRepo(), r.GetHookID())
}

/*
Copyright 2018 The Rio Advancement Inc
*/

package github

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httputil"
	"strconv"
	"time"

	log "github.com/golang/glog"
	"github.com/google/go-github/github"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
	"gitlab.com/rioos/beedi/rio.io/repository"
	"golang.org/x/oauth2"
)

func init() {
	repository.Register(buildapi.GitHubWebHookBuildTriggerType, githubManager{})
}

type githubManager struct{}

func (m githubManager) client(token string) *github.Client {
	return github.NewClient(oauth2.NewClient(oauth2.NoContext,
		oauth2.StaticTokenSource(
			&oauth2.Token{AccessToken: token},
		)))
}

//https://developer.github.com/v3/repos/hooks/#create-a-hook
func (m githubManager) CreateHook(r repository.Repository) (string, error) {
	client := m.client(r.GetToken())
	log.V(4).Infof("  [github] client (%s)", r.GetToken())

	t := time.Now()
	n := "web"
	a := true

	h := github.Hook{
		CreatedAt: &t,
		UpdatedAt: &t,
		Name:      &n,
		Events:    []string{"push"},
		Config: map[string]interface{}{
			"url":          r.Trigger(),
			"content_type": "json",
		},
		Active: &a,
	}

	repoName, err := r.GetShortName()
	log.V(4).Infof("  [github] creating hook(%s, %s)", r.GetUserName(), repoName)

	if err != nil {
		return "", err
	}

	hk, response, err := client.Repositories.CreateHook(context.Background(), r.GetUserName(), repoName, &h)
	m.debugResp(response.Response)

	if err != nil {
		return "", err
	}

	log.V(4).Infof("  [github] created webhook [%s,%s] successfully.", r.Gitr(), strconv.Itoa(*hk.ID))
	//We need to save the hook id.
	return strconv.Itoa(*hk.ID), nil

}

func (m githubManager) RemoveHook(r repository.Repository) error {
	//get  a single hook saved id and remove the hook.
	return nil
}

func (m githubManager) debugResp(resp *http.Response) {
	log.V(4).Infof(pp.Colorfy("--- git ---", "yellow", "", ""))
	responseDump, err := httputil.DumpResponse(resp, true)
	if err != nil {
		return
	}

	log.V(4).Infof(pp.Colorfy(fmt.Sprintf("%v", responseDump), "yellow", "", ""))
}

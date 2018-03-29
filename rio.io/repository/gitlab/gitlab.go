/*
Copyright 2018 The Rio Advancement Inc
*/

package gitlab

import (
	"github.com/plouc/go-gitlab-client"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"gitlab.com/rioos/beedi/rio.io/repository"
)

func init() {
	repository.Register(buildapi.GitLabWebHookBuildTriggerType, gitlabManager{})
}

type gitlabManager struct{}

//http://base_url/api_path/projects?private_token=token")
// TODO: MVIJ You could have gitlab  running in private,
func (gitlabManager) client(tok string) (*gogitlab.Gitlab, error) {
	url, version := "http://gitlab.com", "api_path"
	return gogitlab.NewGitlab(url, version, tok), nil
}

func (m gitlabManager) CreateHook(r repository.Repository) (string, error) {
	client, err := m.client(r.GetToken())
	if err != nil {
		return "", err
	}
	err = client.AddProjectHook(r.GetUserName(), r.Trigger(), false, false, false)
	if err != nil {
		return "", err
	}
	return "", nil

}

func (m gitlabManager) RemoveHook(r repository.Repository) error {
	/*client, err := m.client()
	if err != nil {
		return err
	}*/
	return nil
}

/*
Copyright 2018 The Rio Advancement Inc
*/
package repository

import (
	"fmt"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	"net/url"
	"strings"
)

var managers map[buildapi.BuildTriggerType]RepositoryManager

/* Repository represents a repository managed by the manager. */
type Repo struct {
	Type     string
	Source   string
	OneClick bool
	URL      string
	Hook     *Hook
}

type Hook struct {
	ID          string
	Enabled     bool
	Token       string
	UserName    string
	CartonId    string
	BoxId       string
	RioAPIToken string
}

func (r Repo) GetType() string {
	return r.Type
}

func (r Repo) GetSource() string {
	return r.Source
}

func (r Repo) Gitr() string {
	return r.URL
}

func (r Repo) IsEnabled() bool {
	return r.Hook != nil && r.Hook.Enabled
}

func (r Repo) GetHookID() string {
	return r.Hook.ID
}

func (r Repo) GetToken() string {
	return r.Hook.Token
}

func (r Repo) GetUserName() string {
	return r.Hook.UserName
}

func (r Repo) GetURL() string {
	return r.URL
}

//Check on CartonId, BoxId if it exists (r.Hook.BoxId)
func (r Repo) Trigger() string {
	u, _ := url.Parse(r.URL + "/build/upgrade/" + r.Hook.CartonId)
	q := u.Query()
	q.Set("api_token", r.Hook.RioAPIToken)
	u.RawQuery = q.Encode()
	return u.String()
}

func (r Repo) GetShortName() (string, error) {
	i := strings.LastIndex(r.Gitr(), "/")
	if i < 0 {
		return "", fmt.Errorf("unable to parse output of git")
	}
	return strings.TrimRight(r.Gitr()[i+1:], ".git"), nil
}

//This shall be under type Tosca {} and a global method
func ForImageName(fullTosca string, version string) string {
	img := fullTosca[strings.LastIndex(fullTosca, ".")+1:]
	if len(strings.TrimSpace(version)) > 1 {
		return img + "_" + version
	}
	return img
}

type Repository interface {
	IsEnabled() bool
	GetHookID() string
	GetSource() string
	GetURL() string
	GetType() string
	GetToken() string
	GetUserName() string
	Gitr() string
	Trigger() string
	GetShortName() (string, error)
}

// RepositoryManager represents a manager of application repositories.
type RepositoryManager interface {
	CreateHook(r Repository) (string, error)
	RemoveHook(r Repository) error
}

// Manager returns the current configured manager, as defined in the
// configuration file.
func Manager(managerName buildapi.BuildTriggerType) RepositoryManager {
	if _, ok := managers[managerName]; !ok {
		managerName = "nop"
	}
	return managers[managerName]
}

// Register registers a new repository manager, that can be later configured
// and used.
func Register(name buildapi.BuildTriggerType, manager RepositoryManager) {
	if managers == nil {
		managers = make(map[buildapi.BuildTriggerType]RepositoryManager)
	}
	managers[name] = manager
}

package addons

import (
	"fmt"
	log "github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/events/alerts"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
)

const (
	ADDONS_NEW    = "/addons/content"
	GETADDONS     = "/addons/"
	PROVIDER_NAME = "provider_name"
	PROVIDER_ID   = "provider_id"
)

type Addons struct {
	Id           string   `json:"id"`
	ProviderName string   `json:"provider_name"`
	ProviderId   string   `json:"provider_id"`
	AccountId    string   `json:"account_id"`
	Options      []string `json:"options"`
}

type ApiAddons struct {
	JsonClaz string   `json:"json_claz"`
	Results  []Addons `json:"results"`
}

func NewAddons(edata alerts.EventData) *Addons {
	return &Addons{
		Id:           "",
		ProviderName: edata.M[PROVIDER_NAME],
		ProviderId:   edata.M[PROVIDER_ID],
		AccountId:    edata.M[constants.ACCOUNT_ID],
		Options:      edata.D,
	}
}

func (s *Addons) Onboard(m map[string]string) error {
	log.Infof("new onboard message send : pending")
	return nil
}

func (s *Addons) Get(m map[string]string) (*Addons, error) {
	// Here skips balances fetching for the VMs which is launched on opennebula,
	// that does not have records on vertice database
	if s.AccountId == "" {
		return nil, fmt.Errorf("account_id should not be empty")
	}
	return nil, fmt.Errorf("not yet implemented")
}

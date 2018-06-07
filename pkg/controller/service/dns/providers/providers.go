/*Copyright (c) 2018 Rio Advancement Inc.*/

package providers

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns/utils"
)

type Provider interface {
	Init(endpoint, apikey, rootDomainName string) error
	GetName() string
	HealthCheck() error
	AddRecord(record utils.DnsRecord) error
	RemoveRecord(record utils.DnsRecord) error
	UpdateRecord(record utils.DnsRecord) error
	GetRecords() ([]utils.DnsRecord, error)
}

var (
	providers = make(map[string]Provider)
)

func GetProvider(name, endpoint, apikey, rootDomainName string) (Provider, error) {
	if provider, ok := providers[name]; ok {
		if err := provider.Init(endpoint, apikey, rootDomainName); err != nil {
			return nil, err
		}
		return provider, nil
	}
	return nil, fmt.Errorf("No such provider '%s'", name)
}

func RegisterProvider(name string, provider Provider) {
	if _, exists := providers[name]; exists {
		glog.Fatalf("Provider '%s' tried to register twice", name)
	}
	providers[name] = provider
}

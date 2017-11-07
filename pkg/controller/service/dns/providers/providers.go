package providers

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers/powerdns/utils"
)

type Provider interface {
	Init(endpoint string, rootDomainName string) error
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

func GetProvider(name, endpoint, rootDomainName string) (Provider, error) {
	if provider, ok := providers[name]; ok {
		if err := provider.Init(endpoint, rootDomainName); err != nil {
			return nil, err
		}
		fmt.Println("-------get provider------")
		fmt.Println(provider)
		fmt.Println("-------get provider------")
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

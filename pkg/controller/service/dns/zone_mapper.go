/* Copyright (c) 2018 Rio Advancement Inc. */

package dns

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/controller/service/dns/providers"
	"strings"
)

type ZoneAccess struct {
	name        string
	endpoint    string
	apikey      string
	nameservers []string
	properties  map[string]string
}

type ZonesMap map[string]providers.Provider

/// The interface that sends a ZonesMap which is a string to a loaded provider
/// eg: (megam.io &PDNSProvider)
/// eg: (riocorp.io &PDNSProvider)
type ZoneMapper interface {
	Mapped() (ZonesMap, error)
}

//This contains the fully qualified domain names and the access information.
type zoneMapper struct {
	domains []string
	access  *ZoneAccess
}

//Feed a map of Names from Services, you will get a ZonesMap
func NewZoneMapper(credentials *ZoneAccess, fqDomainNames map[string]string) (ZoneMapper, error) {
	zm := &zoneMapper{
		access: credentials,
	}

	zm.domains = zm.stripDomains(fqDomainNames)

	return zm, nil

}

func (zm *zoneMapper) Mapped() (ZonesMap, error) {
	zonesMapped := make(map[string]providers.Provider, 0)

	for _, domain := range zm.domains {
		if provider, _ := zm.createIfNotExists(domain); provider != nil {
			zonesMapped[domain] = provider
		}
	}

	if len(zonesMapped) <= 0 {
		return nil, fmt.Errorf("Mapping for domains [%#v] failed to find a dns provider.", zm.domains)
	}

	return zonesMapped, nil
}

func (zm *zoneMapper) stripDomains(fqDomainNames map[string]string) []string {
	domainNames := make([]string, 0)

	for _, str := range fqDomainNames {
		_, domain := splitFQDN(str)
		domainNames = append(domainNames, domain)
	}

	return domainNames
}

/// we need to stick the method that creates zones in the provider automatically.
func (zm *zoneMapper) createIfNotExists(domain string) (providers.Provider, error) {
	p, err := providers.GetProvider(zm.access.name, zm.access.endpoint, zm.access.apikey, domain)
	if err != nil {
		glog.Infof("Provider not registered %v", err)
		return nil, err
	}
	return p, nil
}

func getProviderForFQDN(str string, zmap ZonesMap) providers.Provider {
	_, domain := splitFQDN(str)
	return zmap[domain]
}

/// This is in't in the receiver. This can be used inside the package.
func splitFQDN(str string) (string, string) {
	parts := strings.SplitAfterN(str, ".", 2)
	if len(parts) < 2 {
		return "", str
	}
	return parts[0], parts[1]
}

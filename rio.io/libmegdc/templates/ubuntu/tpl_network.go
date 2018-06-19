/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
	//"gitlab.com/rioos/beedi/rio.io/libgo/cmd"
)

const (
	Bridge      = "Bridge"
	Iptype      = "Iptype"
	Size        = "Size"
	Networkmask = "Networkmask"
	Gatewayip   = "Gatewayip"
	Dns1        = "Dns1"
	Dns2        = "Dns2"
	Opennetwork = `NAME   = "open-lvm"
TYPE   = FIXED
BRIDGE = %s
AR = [ TYPE = "%s", IP = "%s", SIZE = "%s" ]
DNS = "%s %s"
GATEWAY    = "%s"
NETWORK_MASK = "%s"`
)

var ubuntucreatenetworkopennebula *UbuntuCreateNetworkOpennebula

func init() {
	ubuntucreatenetworkopennebula = &UbuntuCreateNetworkOpennebula{}
	templates.Register("UbuntuCreateNetworkOpennebula", ubuntucreatenetworkopennebula)
}

type UbuntuCreateNetworkOpennebula struct {
	bridge      string
	iptype      string
	ip          string
	size        string
	networkmask string
	gateway     string
	dns1        string
	dns2        string
}

func (tpl *UbuntuCreateNetworkOpennebula) Options(t *templates.Template) {
	if bridge, ok := t.Options[Bridge]; ok {
		tpl.bridge = bridge
	}
	if iptype, ok := t.Options[Iptype]; ok {
		tpl.iptype = iptype
	}
	if ip, ok := t.Options["Ip"]; ok {
		tpl.ip = ip
	}
	if size, ok := t.Options[Size]; ok {
		tpl.size = size
	}
	if networkmask, ok := t.Options[Networkmask]; ok {
		tpl.networkmask = networkmask
	}

	if gateway, ok := t.Options[Gatewayip]; ok {
		tpl.gateway = gateway
	}
	if dns1, ok := t.Options[Dns1]; ok {
		tpl.dns1 = dns1
	}
	if dns2, ok := t.Options[Dns2]; ok {
		tpl.dns2 = dns2
	}
}

func (tpl *UbuntuCreateNetworkOpennebula) Render(p urknall.Package) {
	p.AddTemplate("createnetworkopennebula", &UbuntuCreateNetworkOpennebulaTemplate{
		bridge:      tpl.bridge,
		iptype:      tpl.iptype,
		ip:          tpl.ip,
		size:        tpl.size,
		networkmask: tpl.networkmask,
		gateway:     tpl.gateway,
		dns1:        tpl.dns1,
		dns2:        tpl.dns2,
	})
}

func (tpl *UbuntuCreateNetworkOpennebula) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuCreateNetworkOpennebula{
		bridge:      tpl.bridge,
		iptype:      tpl.iptype,
		ip:          tpl.ip,
		size:        tpl.size,
		networkmask: tpl.networkmask,
		gateway:     tpl.gateway,
		dns1:        tpl.dns1,
		dns2:        tpl.dns2,
	}, inputs)
}

type UbuntuCreateNetworkOpennebulaTemplate struct {
	bridge      string
	iptype      string
	ip          string
	size        string
	networkmask string
	gateway     string
	dns1        string
	dns2        string
}

func (m *UbuntuCreateNetworkOpennebulaTemplate) Render(pkg urknall.Package) {

	bridge := m.bridge
	iptype := m.iptype
	ip := m.ip
	size := m.size
	networkmask := m.networkmask
	gateway := m.gateway
	dns1 := m.dns1
	dns2 := m.dns2
	pkg.AddCommands("create-network",
		WriteFile("/var/lib/open-networkconf", fmt.Sprintf(Opennetwork, bridge, iptype, ip, size, dns1, dns2, gateway, networkmask), "root", 0644),
		Shell(" onevnet create /var/lib/open-networkconf"),
	)
	pkg.AddCommands("list",
		Shell("onevnet list"),
	)
}

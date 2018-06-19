/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	BRIDGE_NAME = "Bridge"
	PHY_DEV     = "PhyDev"
)

var ubuntucreatenetwork *UbuntuCreateNetwork

func init() {
	ubuntucreatenetwork = &UbuntuCreateNetwork{}
	templates.Register("UbuntuCreateNetwork", ubuntucreatenetwork)
}

type UbuntuCreateNetwork struct {
	BridgeName string
	PhyDev     string
}

func (tpl *UbuntuCreateNetwork) Options(t *templates.Template) {
	if bg, ok := t.Options[BRIDGE_NAME]; ok {
		tpl.BridgeName = bg
	}

	if ph, ok := t.Options[PHY_DEV]; ok {
		tpl.PhyDev = ph
	}
}

func (tpl *UbuntuCreateNetwork) Render(p urknall.Package) {
	p.AddTemplate("createnetwork", &UbuntuCreateNetworkTemplate{
		BridgeName: tpl.BridgeName,
		PhyDev:     tpl.PhyDev,
	})
}

func (tpl *UbuntuCreateNetwork) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuCreateNetwork{
		BridgeName: tpl.BridgeName,
		PhyDev:     tpl.PhyDev,
	}, inputs)
}

type UbuntuCreateNetworkTemplate struct {
	BridgeName string
	PhyDev     string
}

func (m *UbuntuCreateNetworkTemplate) Render(pkg urknall.Package) {
	pkg.AddCommands("vswitch",
		InstallPackages("openvswitch-common openvswitch-switch bridge-utils"),
	)
	pkg.AddCommands("ovs-createnetwork",
		Shell("sudo echo '"+"%"+"oneadmin ALL=(root) NOPASSWD: /usr/bin/ovs-vsctl' > //etc/sudoers.d/openvswitch"),
		Shell("sudo echo '"+"%"+"oneadmin ALL=(root) NOPASSWD: /usr/bin/ovs-ofctl' >> //etc/sudoers.d/openvswitch"),
		Shell("sudo ovs-vsctl add-br "+m.BridgeName),
		Shell("sudo echo 'auto "+m.BridgeName+"' >> /etc/network/interfaces"),
		Shell("sudo ovs-vsctl add-port "+m.BridgeName+" "+m.PhyDev+""),
		UpdatePackagesOmitError(),
	)

}

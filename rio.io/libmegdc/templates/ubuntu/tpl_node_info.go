/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

var ubuntugetnodeinfo *UbuntuGetNodeInfo

func init() {
	ubuntugetnodeinfo = &UbuntuGetNodeInfo{}
	templates.Register("UbuntuGetNodeInfo", ubuntugetnodeinfo)
}

type UbuntuGetNodeInfo struct{}

func (tpl *UbuntuGetNodeInfo) Render(p urknall.Package) {
	p.AddTemplate("nodeinfos", &UbuntuGetNodeInfoTemplate{})
}

func (tpl *UbuntuGetNodeInfo) Options(t *templates.Template) {

}

func (tpl *UbuntuGetNodeInfo) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, tpl, inputs)
}

type UbuntuGetNodeInfoTemplate struct{}

func (m *UbuntuGetNodeInfoTemplate) Render(pkg urknall.Package) {
	pkg.AddCommands("resource",
		Shell("free -m"),
		Shell("lsblk"),
		Shell("lscpu | grep \"CPU(s):\" "),
	)

	pkg.AddCommands("node-infos",
		Shell("hostname"),
		Shell("lsb_release -s -d"),
		Shell("if [ -f /var/lib/dbus/machine-id ]; then machineId=$(cat /var/lib/dbus/machine-id); else machineId=$(cat /etc/machine-id); fi"),
		Shell("sudo cat /sys/devices/virtual/dmi/id/product_uuid"),
		Shell("dpkg --print-architecture"),
		Shell("uname -r"),
	)
}

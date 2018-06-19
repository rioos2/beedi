/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	VgName    = "VgName"
	PoolName  = "PoolName"
	Hostname  = "Hostname"
	Dslvmconf = `NAME = "lvmds"
DS_MAD = lvm
TM_MAD = lvm
DISK_TYPE = block
POOL_NAME = %s
BRIDGE_LIST = %s
VG_NAME = "%s"
HOST = "%s"
  `
)

var ubuntucreatedatastorelvm *UbuntuCreateDatastoreLvm

func init() {
	ubuntucreatedatastorelvm = &UbuntuCreateDatastoreLvm{}
	templates.Register("UbuntuCreateDatastoreLvm", ubuntucreatedatastorelvm)
}

type UbuntuCreateDatastoreLvm struct {
	poolname string
	vgname   string
	hostname string
}

func (tpl *UbuntuCreateDatastoreLvm) Options(t *templates.Template) {
	if poolname, ok := t.Options[PoolName]; ok {
		tpl.poolname = poolname
	}
	if vgname, ok := t.Options[VgName]; ok {
		tpl.vgname = vgname
	}
	if hostname, ok := t.Options[Hostname]; ok {
		tpl.hostname = hostname
	}
}

func (tpl *UbuntuCreateDatastoreLvm) Render(p urknall.Package) {
	p.AddTemplate("createdatastorelvm", &UbuntuCreateDatastoreLvmTemplate{
		poolname: tpl.poolname,
		vgname:   tpl.vgname,
		hostname: tpl.hostname,
	})
}

func (tpl *UbuntuCreateDatastoreLvm) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuCreateDatastoreLvm{
		poolname: tpl.poolname,
		vgname:   tpl.vgname,
		hostname: tpl.hostname,
	}, inputs)
}

type UbuntuCreateDatastoreLvmTemplate struct {
	poolname string
	vgname   string
	hostname string
}

func (m *UbuntuCreateDatastoreLvmTemplate) Render(pkg urknall.Package) {
	poolname := m.poolname
	vgname := m.vgname
	hostname := m.hostname

	pkg.AddCommands("create-datastore",
		WriteFile("/var/lib/dslvmconf", fmt.Sprintf(Dslvmconf, poolname, hostname, vgname, hostname), "root", 0644),
		Shell(" onedatastore create /var/lib/dslvmconf"),
	)
	pkg.AddCommands("list",
		Shell("onedatastore list"),
	)
}

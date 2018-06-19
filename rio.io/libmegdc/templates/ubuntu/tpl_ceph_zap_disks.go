/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	//"os"
	//"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
	//"gitlab.com/rioos/beedi/rio.io/libgo/cmd"
)

var ubuntuzapdisks *UbuntuZapDisks

func init() {
	ubuntuzapdisks = &UbuntuZapDisks{}
	templates.Register("UbuntuZapDisks", ubuntuzapdisks)
}

type UbuntuZapDisks struct {
	osds           []string
	cephuser       string
	clienthostname string
}

func (tpl *UbuntuZapDisks) Options(t *templates.Template) {
	if osds, ok := t.Maps[OSDs]; ok {
		tpl.osds = osds
	}
	if cephuser, ok := t.Options[USERNAME]; ok {
		tpl.cephuser = cephuser
	}
	if clienthostname, ok := t.Options[CLIENTHOST]; ok {
		tpl.clienthostname = clienthostname
	}
}

func (tpl *UbuntuZapDisks) Render(p urknall.Package) {
	p.AddTemplate("zap_disks", &UbuntuZapDisksTemplate{
		osds:           tpl.osds,
		cephuser:       tpl.cephuser,
		clienthostname: tpl.clienthostname,
	})
}

func (tpl *UbuntuZapDisks) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuZapDisks{
		osds:           tpl.osds,
		cephuser:       tpl.cephuser,
		clienthostname: tpl.clienthostname,
	}, inputs)
}

type UbuntuZapDisksTemplate struct {
	osds           []string
	cephuser       string
	clienthostname string
}

func (m *UbuntuZapDisksTemplate) Render(pkg urknall.Package) {
	CephUser := m.cephuser
	ClientHostName := m.clienthostname
	if m.cephuser == "root" {
		CephHome = "/root"
	} else {
		CephHome = UserHomePrefix + m.cephuser
	}
	osds := ArraytoString(ClientHostName+":", "", m.osds)

	pkg.AddCommands("clean",
		Shell("rm -rf /var/lib/urknall/add-osds.*"),
		AsUser(CephUser, Shell("cd "+CephHome+"/ceph-cluster;ceph-deploy disk zap "+osds)),
	)
}

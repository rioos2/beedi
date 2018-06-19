/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	//"os"
	//"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

var ubuntucephadminkeyring *UbuntuCephAdminKeyring

func init() {
	ubuntucephadminkeyring = &UbuntuCephAdminKeyring{}
	templates.Register("UbuntuCephAdminKeyring", ubuntucephadminkeyring)
}

type UbuntuCephAdminKeyring struct {
	cephuser       string
	clienthostname string
}

func (tpl *UbuntuCephAdminKeyring) Options(t *templates.Template) {
	if cephuser, ok := t.Options[USERNAME]; ok {
		tpl.cephuser = cephuser
	}
	if clienthostname, ok := t.Options[CLIENTHOST]; ok {
		tpl.clienthostname = clienthostname
	}
}

func (tpl *UbuntuCephAdminKeyring) Render(p urknall.Package) {
	p.AddTemplate("add-osds", &UbuntuCephAdminKeyringTemplate{
		cephuser:       tpl.cephuser,
		clienthostname: tpl.clienthostname,
	})
}

func (tpl *UbuntuCephAdminKeyring) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, tpl, inputs)
}

type UbuntuCephAdminKeyringTemplate struct {
	cephuser       string
	clienthostname string
}

func (m *UbuntuCephAdminKeyringTemplate) Render(pkg urknall.Package) {
	CephUser := m.cephuser
	CephHome := UserHomePrefix + CephUser
	ClientHostName := m.clienthostname
	if m.cephuser == "root" {
		CephHome = "/root"
	} else {
		CephHome = UserHomePrefix + m.cephuser
	}

	pkg.AddCommands("ceph-admin",
		AsUser(CephUser, Shell("cd "+CephHome+"/ceph-cluster;ceph-deploy admin "+ClientHostName)),
	)

}

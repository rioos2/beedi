/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"os"

	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

var ubuntucephremove *UbuntuCephRemove

func init() {
	ubuntucephremove = &UbuntuCephRemove{}
	templates.Register("UbuntuCephRemove", ubuntucephremove)
}

type UbuntuCephRemove struct {
	cephuser string
}

func (tpl *UbuntuCephRemove) Options(t *templates.Template) {
	if cephuser, ok := t.Options[CephUser]; ok {
		tpl.cephuser = cephuser
	}
}
func (tpl *UbuntuCephRemove) Render(p urknall.Package) {
	p.AddTemplate("ceph", &UbuntuCephRemoveTemplate{
		cephuser: tpl.cephuser,
	})
}

func (tpl *UbuntuCephRemove) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuCephRemove{
		cephuser: tpl.cephuser,
	}, inputs)
}

type UbuntuCephRemoveTemplate struct {
	cephuser string
}

func (m *UbuntuCephRemoveTemplate) Render(pkg urknall.Package) {
	host, _ := os.Hostname()

	CephUser := m.cephuser
	pkg.AddCommands("cache-clean",
		Shell("rm -r /var/lib/urknall/ceph*"),
	)
	pkg.AddCommands("purgedata",
		AsUser(CephUser, Shell("ceph-deploy purgedata "+host+"")),
	)
	pkg.AddCommands("forgetKeys",
		AsUser(CephUser, Shell("ceph-deploy forgetkeys")),
	)
	pkg.AddCommands("purge",
		AsUser(CephUser, Shell("ceph-deploy purge "+host+"")),
	)
	pkg.AddCommands("rm-sshkey",
		AsUser(CephUser, Shell("rm -r ~/.ssh")),
	)
	pkg.AddCommands("remove",
		Shell("rm -r /var/lib/ceph/"),
		Shell("rm -r "+CephUser+"/ceph-cluster"),
		Shell("apt-get -y remove ceph-deploy ceph-common ceph-mds"),
		Shell("apt-get -y purge ceph-deploy ceph-common ceph-mds"),
		Shell("apt-get -y autoremove"),
		Shell("rm -r /run/ceph"),
		Shell("rm /var/log/upstart/ceph*"),
	)

}

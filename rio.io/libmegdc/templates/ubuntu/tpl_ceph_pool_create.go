/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

var ubuntucephpoolcreate *UbuntuCephPoolCreate

func init() {
	ubuntucephpoolcreate = &UbuntuCephPoolCreate{}
	templates.Register("UbuntuCephPoolCreate", ubuntucephpoolcreate)
}

type UbuntuCephPoolCreate struct {
	poolname string
	cephuser string
}

func (tpl *UbuntuCephPoolCreate) Options(t *templates.Template) {
	if poolname, ok := t.Options[POOLNAME]; ok {
		tpl.poolname = poolname
	}
	if cephuser, ok := t.Options[USERNAME]; ok {
		tpl.cephuser = cephuser
	}
}

func (tpl *UbuntuCephPoolCreate) Render(p urknall.Package) {
	p.AddTemplate("pool-create", &UbuntuCephPoolCreateTemplate{
		poolname: tpl.poolname,
		cephuser: tpl.cephuser,
	})
}

func (tpl *UbuntuCephPoolCreate) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, tpl, inputs)
}

type UbuntuCephPoolCreateTemplate struct {
	poolname string
	cephuser string
}

func (m *UbuntuCephPoolCreateTemplate) Render(pkg urknall.Package) {
	pkg.AddCommands("ceph-pool-create",
		AsUser(m.cephuser, Shell("ceph osd pool create "+m.poolname+" 128")),
	)
}

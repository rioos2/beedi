/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
	//"gitlab.com/rioos/beedi/rio.io/libgo/cmd"
)

const (
	LvName = "LvName"
	PvName = "PvName"
)

var ubuntulvmremove *UbuntuLvmRemove

func init() {
	ubuntulvmremove = &UbuntuLvmRemove{}
	templates.Register("UbuntuLvmRemove", ubuntulvmremove)
}

type UbuntuLvmRemove struct {
	lvname []string
	vgname string
	pvname string
}

func (tpl *UbuntuLvmRemove) Options(t *templates.Template) {
	if lvname, ok := t.Maps[LvName]; ok {
		tpl.lvname = lvname
	}
	if vgname, ok := t.Options[VgName]; ok {
		tpl.vgname = vgname
	}
	if pvname, ok := t.Options[PvName]; ok {
		tpl.pvname = pvname
	}
}

func (tpl *UbuntuLvmRemove) Render(p urknall.Package) {
	p.AddTemplate("lvmremove", &UbuntuLvmRemoveTemplate{
		lvname: tpl.lvname,
		vgname: tpl.vgname,
		pvname: tpl.pvname,
	})
}

func (tpl *UbuntuLvmRemove) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuLvmRemove{
		lvname: tpl.lvname,
		vgname: tpl.vgname,
		pvname: tpl.pvname,
	}, inputs)
}

type UbuntuLvmRemoveTemplate struct {
	lvname []string
	vgname string
	pvname string
}

func (m *UbuntuLvmRemoveTemplate) Render(pkg urknall.Package) {
	lvname := ArraytoString("", "", m.lvname)
	vg := m.vgname
	pv := m.pvname
	pkg.AddCommands("lvm-remove",
		Shell("lvremove -f "+lvname),
		Shell("vgremove "+vg),
		Shell("pvremove "+pv),
	)
}

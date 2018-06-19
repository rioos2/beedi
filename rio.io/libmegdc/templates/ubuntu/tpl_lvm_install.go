/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	Hdd       = "Disks"
	DefaultVG = "one"
)

var ubuntulvminstall *UbuntuLvmInstall

func init() {
	ubuntulvminstall = &UbuntuLvmInstall{}
	templates.Register("UbuntuLvmInstall", ubuntulvminstall)
}

type UbuntuLvmInstall struct {
	disks  []string
	vgname string
}

func (tpl *UbuntuLvmInstall) Options(t *templates.Template) {
	if disks, ok := t.Maps[Hdd]; ok {
		tpl.disks = disks
	}
	if vgname, ok := t.Options[VgName]; ok {
		tpl.vgname = vgname
	}
}

func (tpl *UbuntuLvmInstall) Render(p urknall.Package) {
	p.AddTemplate("lvm", &UbuntuLvmInstallTemplate{
		disks:  tpl.disks,
		vgname: tpl.vgname,
	})
}

func (tpl *UbuntuLvmInstall) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuLvmInstall{
		disks:  tpl.disks,
		vgname: tpl.vgname,
	}, inputs)
}

type UbuntuLvmInstallTemplate struct {
	disks  []string
	vgname string
}

func (m *UbuntuLvmInstallTemplate) Render(pkg urknall.Package) {
	var vg string
	diskdir := ArraytoString("/dev/", "", m.disks)
	if m.vgname != "" {
		vg = m.vgname
	} else {
		vg = DefaultVG
	}

	pkg.AddCommands("install",
		UpdatePackagesOmitError(),
		InstallPackages("clvm lvm2 kvm"),
	)
	pkg.AddCommands("vg_create",
		Shell("pvcreate "+diskdir),
		Shell("vgcreate "+vg+" "+diskdir),
	)
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
	//"gitlab.com/rioos/beedi/rio.io/libgo/cmd"
)

const (
	Disks = "Disks"
)

var ubuntucreatevolume *UbuntuCreateVolume

func init() {
	ubuntucreatevolume = &UbuntuCreateVolume{}
	templates.Register("UbuntuCreateVolume", ubuntucreatevolume)
}

type UbuntuCreateVolume struct {
	disk string
}

func (tpl *UbuntuCreateVolume) Options(t *templates.Template) {
	if disk, ok := t.Options[Disks]; ok {
		tpl.disk = disk
	}
}

func (tpl *UbuntuCreateVolume) Render(p urknall.Package) {
	p.AddTemplate("volume", &UbuntuCreateVolumeTemplate{
		disk: tpl.disk,
	})
}

func (tpl *UbuntuCreateVolume) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuCreateVolume{
		disk: tpl.disk,
	}, inputs)
}

type UbuntuCreateVolumeTemplate struct {
	disk string
}

func (m *UbuntuCreateVolumeTemplate) Render(pkg urknall.Package) {
	disk := m.disk

	pkg.AddCommands("lvm",
		Shell("apt-get install -y lvm2"),
	)
	pkg.AddCommands("physicalvolume",
		Shell("pvcreate /dev/"+disk+""),
	)
	pkg.AddCommands("volumegroup",
		Shell("vgcreate vgpool /dev/"+disk+""),
	)
	pkg.AddCommands("logicalvolume",
		Shell("lvcreate -L 3G -n lvstuff vgpool  "),
	)
}

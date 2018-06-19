/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
	//"fmt"
)

const (
	Mount = "Mount"
)

var ubuntuformatpartitions *UbuntuFormatPartitions

func init() {

	ubuntuformatpartitions = &UbuntuFormatPartitions{}
	templates.Register("UbuntuFormatPartitions", ubuntuformatpartitions)
}

type UbuntuFormatPartitions struct {
	mount      string
	partitions string
}

func (tpl *UbuntuFormatPartitions) Options(t *templates.Template) {
	if mount, ok := t.Options[Mount]; ok {
		tpl.mount = mount
	}
	if partitions, ok := t.Options[Disks]; ok {
		tpl.partitions = partitions
	}
}

func (tpl *UbuntuFormatPartitions) Render(p urknall.Package) {
	p.AddTemplate("delete", &UbuntuFormatPartitionsTemplate{
		mount:      tpl.mount,
		partitions: tpl.partitions,
	})
}

func (tpl *UbuntuFormatPartitions) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuFormatPartitions{
		mount:      tpl.mount,
		partitions: tpl.partitions,
	}, inputs)
}

type UbuntuFormatPartitionsTemplate struct {
	mount      string
	partitions string
}

func (m *UbuntuFormatPartitionsTemplate) Render(pkg urknall.Package) {
	pkg.AddCommands("del-partition",
		Shell("umount "+m.partitions+""),
		Shell("mkfs.ext4 "+m.partitions+""),
	)
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

var ubuntucephrbdimagesize *UbuntuCephRbdImageSize

func init() {
	ubuntucephrbdimagesize = &UbuntuCephRbdImageSize{}
	templates.Register("UbuntuCephRbdImageSize", ubuntucephrbdimagesize)
}

type UbuntuCephRbdImageSize struct {
	username  string
	imagename string
}

func (tpl *UbuntuCephRbdImageSize) Render(p urknall.Package) {
	p.AddTemplate("ceph_rbd_size", &UbuntuCephRbdImageSizeTemplate{
		username:  tpl.username,
		imagename: tpl.imagename,
	})
}

func (tpl *UbuntuCephRbdImageSize) Options(t *templates.Template) {
	if username, ok := t.Options[USERNAME]; ok {
		tpl.username = username
	}
	if imagename, ok := t.Options[RBD_IMAGE_NAME]; ok {
		tpl.imagename = imagename
	}
}

func (tpl *UbuntuCephRbdImageSize) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, tpl, inputs)
}

type UbuntuCephRbdImageSizeTemplate struct {
	username  string
	imagename string
}

func (m *UbuntuCephRbdImageSizeTemplate) Render(pkg urknall.Package) {
	pkg.AddCommands("rbd_size",
		AsUser(m.username, Shell("rbd diff "+m.imagename+" | awk '{ SUM += $2 } END { print SUM/1024/1024 \" MB\" }'")),
	)
}

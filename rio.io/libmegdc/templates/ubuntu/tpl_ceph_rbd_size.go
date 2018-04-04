/*
** Copyright [2013-2016] [Megam Systems]
**
** Licensed under the Apache License, Version 2.0 (the "License");
** you may not use this file except in compliance with the License.
** You may obtain a copy of the License at
**
** http://www.apache.org/licenses/LICENSE-2.0
**
** Unless required by applicable law or agreed to in writing, software
** distributed under the License is distributed on an "AS IS" BASIS,
** WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
** See the License for the specific language governing permissions and
** limitations under the License.
 */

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

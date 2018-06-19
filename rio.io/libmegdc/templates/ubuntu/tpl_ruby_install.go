/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	ppa = `sudo apt-add-repository ppa:brightbox/ruby-ng
  `
)

var ubunturubyinstall *UbuntuRubyInstall

func init() {
	ubunturubyinstall = &UbuntuRubyInstall{}
	templates.Register("UbuntuRubyInstall", ubunturubyinstall)
}

type UbuntuRubyInstall struct {
}

func (tpl *UbuntuRubyInstall) Options(t *templates.Template) {

}

func (tpl *UbuntuRubyInstall) Render(p urknall.Package) {
	p.AddTemplate("ruby", &UbuntuRubyInstallTemplate{})
}

func (tpl *UbuntuRubyInstall) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, tpl, inputs)
}

type UbuntuRubyInstallTemplate struct {
}

func (m *UbuntuRubyInstallTemplate) Render(pkg urknall.Package) {
	pkg.AddCommands("ruby-install",
		Shell(ppa),
		InstallPackages("ruby2.3 ruby2.3-dev"),
	)
}

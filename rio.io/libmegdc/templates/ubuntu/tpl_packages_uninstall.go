/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
	"strings"
)

var ubuntucustompackagesuninstall *UbuntuCustomPackagesUnInstall

func init() {
	ubuntucustompackagesuninstall = &UbuntuCustomPackagesUnInstall{}
	templates.Register("UbuntuCustomPackagesUnInstall", ubuntucustompackagesuninstall)
}

type UbuntuCustomPackagesUnInstall struct {
	packages []string
}

func (tpl *UbuntuCustomPackagesUnInstall) Render(p urknall.Package) {
	p.AddTemplate("packageuninstall", &UbuntuCustomPackagesUnInstallTemplate{
		packages: tpl.packages,
	})
}

func (tpl *UbuntuCustomPackagesUnInstall) Options(t *templates.Template) {
	if packages, ok := t.Maps[PackagesName]; ok {
		tpl.packages = packages
	}
}

func (tpl *UbuntuCustomPackagesUnInstall) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuCustomPackagesUnInstall{
		packages: tpl.packages,
	}, inputs)
}

type UbuntuCustomPackagesUnInstallTemplate struct {
	packages []string
}

func (m *UbuntuCustomPackagesUnInstallTemplate) Render(pkg urknall.Package) {
	packages := strings.Join(m.packages, " ")
	pkg.AddCommands(fmt.Sprintf("packagesuninstall"),
		RemovePackage(packages),
	)

}

/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	Packages = "Packages"
)

var ubuntucustompackagesinstall *UbuntuCustomPackagesInstall

func init() {
	ubuntucustompackagesinstall = &UbuntuCustomPackagesInstall{}
	templates.Register("UbuntuCustomPackagesInstall", ubuntucustompackagesinstall)
}

type UbuntuCustomPackagesInstall struct {
	packages []string
}

func (tpl *UbuntuCustomPackagesInstall) Render(p urknall.Package) {
	p.AddTemplate("packageinstall", &UbuntuCustomPackagesInstallTemplate{
		packages: tpl.packages,
	})
}

func (tpl *UbuntuCustomPackagesInstall) Options(t *templates.Template) {
	if packages, ok := t.Maps[PackagesName]; ok {
		tpl.packages = packages
	}
}

func (tpl *UbuntuCustomPackagesInstall) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuCustomPackagesInstall{
		packages: tpl.packages,
	}, inputs)
}

type UbuntuCustomPackagesInstallTemplate struct {
	packages []string
}

func (m *UbuntuCustomPackagesInstallTemplate) Render(pkg urknall.Package) {
	for _, pkge := range m.packages {
		pkg.AddCommands(fmt.Sprintf("packagesinstall-%s", pkge),
			InstallPackages(pkge),
		)
	}
}

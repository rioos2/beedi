/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	PackagesName = "PackagesName"
	Actions      = "Actions"
)

var ubuntuapplicationlifecycle *UbuntuApplicationLifeCycle

func init() {
	ubuntuapplicationlifecycle = &UbuntuApplicationLifeCycle{}
	templates.Register("UbuntuApplicationLifeCycle", ubuntuapplicationlifecycle)
}

type UbuntuApplicationLifeCycle struct {
	packages []string
	actions  []string
}

func (tpl *UbuntuApplicationLifeCycle) Render(p urknall.Package) {
	p.AddTemplate("application-lifecycle", &UbuntuApplicationTemplate{
		packages: tpl.packages,
		actions:  tpl.actions,
	})
}

func (tpl *UbuntuApplicationLifeCycle) Options(t *templates.Template) {
	if packages, ok := t.Maps[PackagesName]; ok {
		tpl.packages = packages
	}
	if actions, ok := t.Maps[Actions]; ok {
		tpl.actions = actions
	}
}

func (tpl *UbuntuApplicationLifeCycle) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuApplicationLifeCycle{
		packages: tpl.packages,
		actions:  tpl.actions,
	}, inputs)
}

type UbuntuApplicationTemplate struct {
	packages []string
	actions  []string
}

func (m *UbuntuApplicationTemplate) Render(pkg urknall.Package) {
	for _, v := range m.packages {
		for _, x := range m.actions {
			pkg.AddCommands(fmt.Sprintf("application-lifecycle-%s-%s", x, v),
				Shell(fmt.Sprintf("systemctl %s %s", x, v)),
			)
		}
	}
}

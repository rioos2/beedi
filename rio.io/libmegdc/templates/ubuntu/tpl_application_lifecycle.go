/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	PackagesName = "Packages"
	Actions      = "Actions"
)

var supportedActions = []string{"stop", "start", "restart"}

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
	p.AddTemplate("application-lifecycle", &UbuntuApplicationLifeCycleTemplate{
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

type UbuntuApplicationLifeCycleTemplate struct {
	packages []string
	actions  []string
}

func (m *UbuntuApplicationLifeCycleTemplate) Render(pkg urknall.Package) {
	for _, pkge := range m.packages {
		for _, action := range m.actions {
			if slice.ContainsString(supportedActions, action) {
				pkg.AddCommands(fmt.Sprintf("application-lifecycle-%s-%s", action, pkge),
					Shell(fmt.Sprintf("systemctl %s %s", action, pkge)),
				)
			} else {
				pkg.AddCommands(fmt.Sprintf("application-lifecycle-%s-%s", action, pkge),
					Shell(fmt.Sprintf("echo \"%s\" ", "Unsupported systemd action ("+action+")")),
				)
			}
		}
	}
}

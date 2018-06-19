package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	Packages = "Packages"
	Actions  = "Actions"
)

var ubuntuapplication *UbuntuApplication

func init() {
	ubuntuapplication = &UbuntuApplication{}
	templates.Register("UbuntuApplication", ubuntuapplication)
}

type UbuntuApplication struct {
	packages []string
	actions  []string
}

func (tpl *UbuntuApplication) Render(p urknall.Package) {
	p.AddTemplate("application", &UbuntuApplicationTemplate{
		packages: tpl.packages,
		actions:  tpl.actions,
	})
}

func (tpl *UbuntuApplication) Options(t *templates.Template) {
	if packages, ok := t.Options[Packages]; ok {
		tpl.packages = packages
	}
	if actions, ok := t.Options[Actions]; ok {
		tpl.actions = actions
	}
}

func (tpl *UbuntuApplication) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuApplication{
		packages: tpl.packages,
		actions:  tpl.actions,
	}, inputs)
}

type UbuntuApplicationTemplate struct {
	packages []string
	actions  []string
}

func (m *UbuntuApplicationTemplate) Render(pkg urknall.Package) {
	for i, v := range m.packages {
		for _, x := range m.actions {
			pkg.AddCommands("packages-command"+i,
				Shell(fmt.Sprintf("systemctl %s %s", x, v)),
			)
		}
	}
}

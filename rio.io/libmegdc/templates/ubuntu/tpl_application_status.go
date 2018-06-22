package ubuntu

import (
	"fmt"
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

var ubuntuApplicationStatus *UbuntuApplicationStatus

func init() {
	ubuntuApplicationStatus = &UbuntuApplicationStatus{}
	templates.Register("UbuntuApplicationStatus", ubuntuApplicationStatus)
}

type UbuntuApplicationStatus struct {
	packages []string
}

func (tpl *UbuntuApplicationStatus) Render(p urknall.Package) {
	p.AddTemplate("application-status", &UbuntuApplicationStatusTemplate{
		packages: tpl.packages,
	})
}

func (tpl *UbuntuApplicationStatus) Options(t *templates.Template) {
	if packages, ok := t.Maps[PackagesName]; ok {
		tpl.packages = packages
	}
}

func (tpl *UbuntuApplicationStatus) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuApplicationStatusTemplate{
		packages: tpl.packages,
	}, inputs)
}

type UbuntuApplicationStatusTemplate struct {
	packages []string
}

func (m *UbuntuApplicationStatusTemplate) Render(pkg urknall.Package) {
	for _, pkge := range m.packages {
		pkg.AddCommands(fmt.Sprintf("application-status-%s", pkge),
			Or(Shell(fmt.Sprintf("systemctl status %s | grep \"Loaded\\|Active\"", pkge)), Shell(fmt.Sprintf("echo \"%s\"", pkge))),
		)
	}
}

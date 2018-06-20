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
	p.AddTemplate("application-status", &UbuntuApplicationTemplate{
		packages: tpl.packages,
	})
}

func (tpl *UbuntuApplicationStatus) Options(t *templates.Template) {
	if packages, ok := t.Maps[PackagesName]; ok {
		tpl.packages = packages
	}
}

func (tpl *UbuntuApplicationStatus) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuApplicationStatus{
		packages: tpl.packages,
	}, inputs)
}

type UbuntuApplicationTemplate struct {
	packages []string
}

func (m *UbuntuApplicationTemplate) Render(pkg urknall.Package) {
	for _, pkge := range m.packages {
		pkg.AddCommands(fmt.Sprintf("application-status-%s", pkge),
			Shell(fmt.Sprintf("systemctl status %s | grep \"Loaded\\|Active\"", pkge)),
		)
	}
}

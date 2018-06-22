package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

var ubuntuClearHistory *UbuntuClearHistory

func init() {
	ubuntuClearHistory = &UbuntuClearHistory{}
	templates.Register("UbuntuClearHistory", ubuntuClearHistory)
}

type UbuntuClearHistory struct {
	packages []string
}

func (tpl *UbuntuClearHistory) Render(p urknall.Package) {
	p.AddTemplate("application-status", &UbuntuClearHistoryTemplate{
		packages: tpl.packages,
	})
}

func (tpl *UbuntuClearHistory) Options(t *templates.Template) {
	if packages, ok := t.Maps[PackagesName]; ok {
		tpl.packages = packages
	}
}

func (tpl *UbuntuClearHistory) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, &UbuntuClearHistory{
		packages: tpl.packages,
	}, inputs)
}

type UbuntuClearHistoryTemplate struct {
	packages []string
}

func (m *UbuntuClearHistoryTemplate) Render(pkg urknall.Package) {
	pkg.AddCommands("clear-record",
		Shell("rm -rf /var/lib/urknall/*"),
	)
}

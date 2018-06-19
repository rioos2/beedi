/* Copyright (c) 2018 Rio Advancement Inc. */

package ubuntu

import (
	"gitlab.com/rioos/beedi/rio.io/libmegdc/templates"
	"gitlab.com/rioos/beedi/rio.io/urknall"
)

const (
	RioOSConfigPath    = "ConfigFile"
	RioOSConfigContent = "ConfigContent"
)

var ubuntucreateconfig *UbuntuCreateConfig

func init() {
	ubuntucreateconfig = &UbuntuCreateConfig{}
	templates.Register("UbuntuCreateConfig", ubuntucreateconfig)
}

type UbuntuCreateConfig struct {
	path    string
	content string
}

func (tpl *UbuntuCreateConfig) Render(p urknall.Package) {
	p.AddTemplate("createconfig", &UbuntuCreateConfigTemplate{
		path:    tpl.path,
		content: tpl.content,
	})
}

func (tpl *UbuntuCreateConfig) Options(t *templates.Template) {
	if path, ok := t.Options[RioOSConfigPath]; ok {
		tpl.path = path
	}
	if content, ok := t.Options[RioOSConfigContent]; ok {
		tpl.content = content
	}
}

func (tpl *UbuntuCreateConfig) Run(target urknall.Target, inputs map[string]string) error {
	return urknall.Run(target, tpl, inputs)
}

type UbuntuCreateConfigTemplate struct {
	path    string
	content string
}

func (m *UbuntuCreateConfigTemplate) Render(pkg urknall.Package) {

	path := m.path
	content := m.content

	pkg.AddCommands("create_config",
		WriteFile(path, content, "root", 0644),
	)

}

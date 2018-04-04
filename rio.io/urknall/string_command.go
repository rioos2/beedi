/* Copyright (c) 2018 Rio Advancement Inc. */
package urknall

import "gitlab.com/rioos/beedi/rio.io/urknall/utils"

type stringCommand struct {
	cmd string
}

func (sc *stringCommand) Shell() string {
	return sc.cmd
}

func (sc *stringCommand) Logging() string {
	return "[COMMAND] " + sc.cmd
}

func (sc *stringCommand) Render(i interface{}) {
	sc.cmd = utils.MustRenderTemplate(sc.cmd, i)
}

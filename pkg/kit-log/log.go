package kitlog

import (
	"github.com/go-kit/kit/log"
	"github.com/go-kit/kit/log/level"
	"github.com/prometheus/common/promlog"
)

var debug log.Logger

func init() {
	plog := new(promlog.AllowedLevel)
	plog.Set("debug")
	debug = promlog.New(*plog)
}

func Log(msg string) {
	level.Info(debug).Log("rioos", msg)
}

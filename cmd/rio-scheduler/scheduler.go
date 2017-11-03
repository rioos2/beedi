// Copyright (c) 2017 RioCorp Inc.

package main

import (
	"github.com/golang/glog"
	"github.com/spf13/pflag"
	"gitlab.com/rioos/beedi/cmd/rio-scheduler/app"
	"gitlab.com/rioos/beedi/cmd/rio-scheduler/app/options"
	"gitlab.com/rioos/beedi/pkg/beautify"
	vers "gitlab.com/rioos/beedi/pkg/version"
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/flag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/logs"
)

var (
	version string = "2.0"
	date    string
	commit  string
	pkg     string = "scheduler"
)

func main() {
	s := options.NewSchedulerServer()
	s.AddFlags(pflag.CommandLine)

	flag.InitFlags()
	logs.InitLogs()
	defer logs.FlushLogs()
	vers.Set(version, pkg, commit)
	verflag.PrintAndExitIfRequested()
	glog.Infof("%s", beautify.Logo(pkg))
	if err := app.Run(s); err != nil {
		glog.Fatalf("scheduler app failed to run: %v", err)
	}
}

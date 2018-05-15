/* Copyright (c) 2018 Rio Advancement Inc. */

package main

import (
	"fmt"
	"os"

	"github.com/golang/glog"
	"github.com/spf13/pflag"
	"gitlab.com/rioos/beedi/cmd/rio-controller-manager/app"
	"gitlab.com/rioos/beedi/cmd/rio-controller-manager/app/options"
	"gitlab.com/rioos/beedi/pkg/beautify"
	_ "gitlab.com/rioos/beedi/pkg/client/metrics/prometheus" // for client metric registration
	_ "gitlab.com/rioos/beedi/pkg/util/workqueue/prometheus" // for workqueue metric registration
	vers "gitlab.com/rioos/beedi/pkg/version"
	_ "gitlab.com/rioos/beedi/pkg/version/prometheus" // for version metric registration
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/flag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/logs"
)

var (
	date    string
	commit  string
	version string
	pkg     string = "controller"
)

func init() {
	healthz.DefaultHealthz()
}

func main() {
	s := options.NewCMServer()
	s.AddFlags(pflag.CommandLine, app.KnownControllers(), app.ControllersDisabledByDefault.List())
	flag.InitFlags()
	logs.InitLogs()
	defer logs.FlushLogs()
	vers.Set(version, pkg, commit, date)
	verflag.PrintAndExitIfRequested()
	glog.Infof("%s", beautify.Logo(pkg))

	if err := app.Run(s); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

// Copyright (c) 2018 Rio Advancement Inc.

// The controller manager is responsible for monitoring replication
// controllers, and creating corresponding pods to achieve the desired
// state.  It uses the API to listen for new controllers and to create/delete
// pods.
package main

import (
	"fmt"
	"os"

	"github.com/golang/glog"
	"github.com/spf13/pflag"
	"gitlab.com/rioos/beedi/cmd/rio-gulpd/app"
	"gitlab.com/rioos/beedi/cmd/rio-gulpd/app/options"
	"gitlab.com/rioos/beedi/pkg/beautify"
	vers "gitlab.com/rioos/beedi/pkg/version"
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/flag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/logs"
)

var (
	version string = "2.0"
	date    string
	commit  string
	pkg     string = "gulpd"
)

func init() {
	healthz.DefaultHealthz()
}

func main() {
	s := options.NewCMServer()
	s.AddFlags(pflag.CommandLine, app.KnownControllers(), app.ControllersDisabledByDefault.List())
	s.SecurityOptions.AddFlags(pflag.CommandLine)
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

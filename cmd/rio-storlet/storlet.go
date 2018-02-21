// Copyright (c) 2018 Rio Advancement Inc.

package main

import (
	"github.com/golang/glog"
	"github.com/spf13/pflag"
	"gitlab.com/rioos/beedi/cmd/rio-storlet/app"
	"gitlab.com/rioos/beedi/cmd/rio-storlet/app/options"
	"gitlab.com/rioos/beedi/pkg/beautify"
	vers "gitlab.com/rioos/beedi/pkg/version"
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/flag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/logs"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
)

var (
	version string = "2.0"
	date    string
	commit  string
	pkg     string = "storlet"
)

func main() {
	s := options.NewStorletServer()
	s.AddFlags(pflag.CommandLine)

	flag.InitFlags()
	logs.InitLogs()
	defer logs.FlushLogs()
	if len(s.APIServer) == 0 {
		s.APIServer = clientcmd.GetDefaultAPIServer()
	}

	vers.Set(version, pkg, commit, date)
	verflag.PrintAndExitIfRequested()
	glog.Infof("%s", beautify.Logo(pkg))
	if err := app.Run(s); err != nil {
		glog.Fatalf("storlet app failed to run: %v", err)
	}
}

// Copyright (c) 2017 RioCorp Inc.

package main

import (
	"k8s.io/apiserver/pkg/util/flag"
	"k8s.io/apiserver/pkg/util/logs"
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/cmd/rio-storlet/app"
	"gitlab.com/rioos/beedi/cmd/rio-storlet/app/options"
	vers "gitlab.com/rioos/beedi/pkg/version"
	"gitlab.com/rioos/beedi/pkg/beautify"
	"github.com/golang/glog"
	"github.com/spf13/pflag"
)

var (
	version string = "2.0"
	date    string
	commit  string
	pkg string = "storlet"
)

func main() {
	s := options.NewStorletServer()
	s.AddFlags(pflag.CommandLine)

	flag.InitFlags()
	logs.InitLogs()
	defer logs.FlushLogs()
	vers.Set(version, pkg, commit)
	verflag.PrintAndExitIfRequested()
  glog.Infof("%s",beautify.Logo(pkg))
	if err := app.Run(s); err != nil {
		glog.Fatalf("storlet app failed to run: %v", err)
	}
}

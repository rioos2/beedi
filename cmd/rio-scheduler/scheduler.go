// Copyright (c) 2017 RioCorp Inc.

package main

import (
	"k8s.io/apiserver/pkg/util/flag"
	"k8s.io/apiserver/pkg/util/logs"
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/cmd/rio-scheduler/app"
	"gitlab.com/rioos/beedi/cmd/rio-scheduler/app/options"

	"github.com/golang/glog"
	"github.com/spf13/pflag"
)

var (
	version string = "2.0"
	date    string
	commit  string
)

func main() {
	s := options.NewSchedulerServer()
	s.AddFlags(pflag.CommandLine)

	flag.InitFlags()
	logs.InitLogs()
	defer logs.FlushLogs()

	verflag.PrintAndExitIfRequested()

	if err := app.Run(s); err != nil {
		glog.Fatalf("scheduler app failed to run: %v", err)
	}
}

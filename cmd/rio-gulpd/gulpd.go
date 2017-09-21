// Copyright (c) 2017 RioCorp Inc.

// The controller manager is responsible for monitoring replication
// controllers, and creating corresponding pods to achieve the desired
// state.  It uses the API to listen for new controllers and to create/delete
// pods.
package main

import (
	"fmt"
	"os"

	"gitlab.com/rioos/beedi/cmd/rio-gulpd/app"
	"gitlab.com/rioos/beedi/cmd/rio-gulpd/app/options"
	vers "gitlab.com/rioos/beedi/pkg/version"
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"k8s.io/apiserver/pkg/server/healthz"
	"k8s.io/apiserver/pkg/util/flag"
	"k8s.io/apiserver/pkg/util/logs"
  "gitlab.com/rioos/beedi/pkg/beautify"
	"github.com/spf13/pflag"
	"github.com/golang/glog"

)

var (
	version string = "2.0"
	date    string
	commit  string
	pkg  string = "gulpd"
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
	vers.SetVersion(version, pkg)
	vers.SetGitCommit(commit)
	verflag.PrintAndExitIfRequested()
  glog.Infof("%s",beautify.Logo(pkg))
	if err := app.Run(s); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

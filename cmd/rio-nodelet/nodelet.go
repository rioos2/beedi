/* Copyright (c) 2017 RioCorp Inc. */

// The nodelet binary is responsible for maintaining a set of containers on a particular host VM.
// It syncs data from both configuration file(s) as well as from a quorum of etcd servers.
// It then queries Docker to see what is currently running.  It synchronizes the configuration data,
// with the running set of containers by starting or stopping Docker containers.
package main

import (
	"fmt"
	"os"

	"k8s.io/apiserver/pkg/util/flag"
	"gitlab.com/rioos/beedi/pkg/util/logs"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	_ "gitlab.com/rioos/beedi/pkg/client/metrics/prometheus" // for client metric registration
	_ "gitlab.com/rioos/beedi/pkg/version/prometheus"        // for version metric registration
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/pkg/version"
	"gitlab.com/rioos/beedi/pkg/beautify"
	"github.com/spf13/pflag"
)

var (
	vers string = "2.0"
	date    string
	commit  string
	pkg string = "nodelet"
)

func main() {
	s := options.NewNodeletServer()
	s.AddFlags(pflag.CommandLine)

	flag.InitFlags()
	logs.InitLogs()
	defer logs.FlushLogs()
	version.Set(vers, pkg,commit)
	verflag.PrintAndExitIfRequested()
  glog.Infof("%s",beautify.Logo(pkg))
	if s.ExperimentalDockershim {
		if err := app.RunDockershim(&s.NodeletConfiguration, &s.ContainerRuntimeOptions); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}

  glog.Infof("*************s.NodeletConfiguration********************",s.NodeletConfiguration)
	if err := app.Run(s, nil); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

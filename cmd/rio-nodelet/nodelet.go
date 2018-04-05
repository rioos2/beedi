/* Copyright (c) 2018 Rio Advancement Inc. */

// The nodelet binary is responsible for maintaining a set of containers on a particular host VM.
// It syncs data from both configuration file(s) as well as from a quorum of etcd servers.
// It then queries Docker to see what is currently running.  It synchronizes the configuration data,
// with the running set of containers by starting or stopping Docker containers.
package main

import (
	"fmt"
	"os"

	"github.com/golang/glog"
	"github.com/spf13/pflag"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app"
	"gitlab.com/rioos/beedi/cmd/rio-nodelet/app/options"
	"gitlab.com/rioos/beedi/pkg/beautify"
	_ "gitlab.com/rioos/beedi/pkg/client/metrics/prometheus" // for client metric registration
	_ "gitlab.com/rioos/beedi/pkg/nodemetrics"
	"gitlab.com/rioos/beedi/pkg/util/logs"
	vers "gitlab.com/rioos/beedi/pkg/version"
	_ "gitlab.com/rioos/beedi/pkg/version/prometheus" // for version metric registration
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/flag"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
)

var (
	date    string
	commit  string
	pkg     string = "nodelet"
	version string
)

func main() {
	s := options.NewNodeletServer()
	s.AddFlags(pflag.CommandLine)

	flag.InitFlags()
	logs.InitLogs()
	defer logs.FlushLogs()
	vers.Set(version, pkg, commit, date)
	verflag.PrintAndExitIfRequested()
	glog.Infof("%s", beautify.Logo(pkg))
	if len(s.APIServer) == 0 {
		s.APIServer = clientcmd.GetDefaultAPIServer()
	}

	if s.ExperimentalDockershim {
		if err := app.RunDockershim(&s.NodeletConfiguration, &s.ContainerRuntimeOptions); err != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", err)
			os.Exit(1)
		}
	}

	if err := app.Run(s); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

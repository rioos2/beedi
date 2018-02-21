// Copyright (c) 2018 Rio Advancement Inc.

// The external controller manager is responsible for running controller loops that
// are cloud provider dependent. It uses the API to listen to new events on resources.

package main

import (
	"fmt"
	"os"

	"github.com/golang/glog"
	"github.com/spf13/pflag"
	"gitlab.com/rioos/beedi/cmd/rio-executor/app"
	"gitlab.com/rioos/beedi/cmd/rio-executor/app/options"
	"gitlab.com/rioos/beedi/pkg/beautify"
	_ "gitlab.com/rioos/beedi/pkg/client/metrics/prometheus" // for client metric registration
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	_ "gitlab.com/rioos/beedi/pkg/cloudprovider/providers"
	vers "gitlab.com/rioos/beedi/pkg/version"
	_ "gitlab.com/rioos/beedi/pkg/version/prometheus" // for version metric registration
	"gitlab.com/rioos/beedi/pkg/version/verflag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/server/healthz"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/flag"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/logs"
)

var (
	version string = "2.0"
	date    string
	commit  string
	pkg     string = "executor"
)

func init() {
	healthz.DefaultHealthz()
}

func main() {
	s := options.NewCloudControllerManagerServer()
	s.AddFlags(pflag.CommandLine)
	flag.InitFlags()
	logs.InitLogs()
	defer logs.FlushLogs()
	vers.Set(version, pkg, commit, date)
	verflag.PrintAndExitIfRequested()
	glog.Infof("%s", beautify.Logo(pkg))
	if s.CloudProvider == "" {
		glog.Errorf("--cloud-provider cannot be empty")
	}

	// ** RioOS ** have to modify to support multiple cloud settings

	cloud, err := cloudprovider.InitCloudProvider(s.CloudProvider, s.CloudConfigFile)
	if err != nil {
		glog.Fatalf("Cloud provider could not be initialized: %v", err)
	}

	if err := app.Run(s, cloud); err != nil {
		fmt.Fprintf(os.Stderr, "%v\n", err)
		os.Exit(1)
	}
}

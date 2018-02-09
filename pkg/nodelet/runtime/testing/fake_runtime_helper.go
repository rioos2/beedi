/*Copyright (c) 2018 Rio Advancement Inc.*/

package testing

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	//riotypes "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// FakeRuntimeHelper implements RuntimeHelper interfaces for testing purposes.
type FakeRuntimeHelper struct {
	DNSServers           []string
	DNSSearches          []string
	HostName             string
	HostDomain           string
	AssemblyContainerDir string
	Err                  error
}

func (f *FakeRuntimeHelper) GenerateRunContainerOptions(assemblyfactory *v1.AssemblyFactory, container *v1.Container, assemblyIP string) (*riocontainer.RunContainerOptions, bool, error) {
	var opts riocontainer.RunContainerOptions
	if len(container.TerminationMessagePath) != 0 {
		opts.AssemblyContainerDir = f.AssemblyContainerDir
	}
	return &opts, false, nil
}

func (f *FakeRuntimeHelper) GetAssemblyCgroupParent(assembly *v1.Assembly) string {
	return ""
}

func (f *FakeRuntimeHelper) GetClusterDNS(assemblyfactory *v1.AssemblyFactory) ([]string, []string, bool, error) {
	return f.DNSServers, f.DNSSearches, false, f.Err
}

// This is not used by docker runtime.
func (f *FakeRuntimeHelper) GenerateAssemblyHostNameAndDomain(hostname, hostdomain string) (string, string, error) {
	return f.HostName, f.HostDomain, f.Err
}

func (f *FakeRuntimeHelper) GetAssemblyDir(assemblyUID string) string {
	return "/assemblydir/" + string(assemblyUID)
}

func (f *FakeRuntimeHelper) GetExtraSupplementalGroupsForAssembly(assembly *v1.Assembly) []int64 {
	return nil
}

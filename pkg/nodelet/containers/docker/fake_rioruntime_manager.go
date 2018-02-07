/*Copyright (c) 2018 Rio Advancement Inc.*/

package docker

import (
	"net/http"
	// "time"

	cadvisorapi "github.com/google/cadvisor/info/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/credentialprovider"
	internalapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/images"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	proberesults "gitlab.com/rioos/beedi/pkg/nodelet/container/prober/results"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	// "gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

type fakeHTTP struct {
	url string
	err error
}

func (f *fakeHTTP) Get(url string) (*http.Response, error) {
	f.url = url
	return nil, f.err
}

type fakeAssemblyGetter struct {
	assemblys map[string]*v1.Assembly
}

func newFakeAssemblyGetter() *fakeAssemblyGetter {
	return &fakeAssemblyGetter{make(map[string]*v1.Assembly)}
}

func (f *fakeAssemblyGetter) GetAssemblyByUID(uid string) (*v1.Assembly, bool) {
	assembly, found := f.assemblys[uid]
	return assembly, found
}

func NewFakeRioRuntimeManager(runtimeService internalapi.RuntimeService, imageService internalapi.ImageManagerService, machineInfo *cadvisorapi.MachineInfo, osInterface riocontainer.OSInterface, runtimeHelper riocontainer.RuntimeHelper, keyring credentialprovider.DockerKeyring) (*rioGenericRuntimeManager, error) {
	recorder := &record.FakeRecorder{}
	rioRuntimeManager := &rioGenericRuntimeManager{
		recorder:            recorder,
		cpuCFSQuota:         false,
		livenessManager:     proberesults.NewManager(),
		containerRefManager: riocontainer.NewRefManager(),
		machineInfo:         machineInfo,
		osInterface:         osInterface,
		runtimeHelper:       runtimeHelper,
		runtimeService:      runtimeService,
		imageService:        imageService,
		keyring:             keyring,
		imagePuller:         images.NewFakeImageManager(),
	}

	typedVersion, err := runtimeService.Version(rioRuntimeAPIVersion)
	if err != nil {
		return nil, err
	}

	rioRuntimeManager.containerGC = NewContainerGC(runtimeService, newFakeAssemblyGetter(), rioRuntimeManager)
	rioRuntimeManager.runtimeName = typedVersion.RuntimeName
	// rioRuntimeManager.imagePuller = images.NewImageManager(
	// 	riocontainer.FilterEventRecorder(recorder),
	// 	rioRuntimeManager,
	// 	flowcontrol.NewBackOff(time.Second, 300*time.Second),
	// 	false,
	// 	0, // Disable image pull throttling by setting QPS to 0,
	// 	0,
	// )
	rioRuntimeManager.runner = lifecycle.NewHandlerRunner(
		&fakeHTTP{},
		rioRuntimeManager,
		rioRuntimeManager)

	return rioRuntimeManager, nil
}

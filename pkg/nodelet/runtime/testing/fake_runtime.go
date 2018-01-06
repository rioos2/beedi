/*
Copyright 2016 The RioOS corp In.
*/

package testing

import (
	"fmt"
	"io"
	"net/url"
	"reflect"
	"sync"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	. "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/volume"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/remotecommand"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

type FakeAssembly struct {
	Assembly       *Assembly
	NetnsPath string
}

// FakeRuntime is a fake container runtime for testing.
type FakeRuntime struct {
	sync.Mutex
	CalledFunctions   []string
	AssemblyList           []*FakeAssembly
	AllAssemblyList        []*FakeAssembly
	ImageList         []Image
	APIAssemblyStatus      v1.AssemblyStatus
	AssemblyStatus         AssemblyStatus
	StartedAssemblys       []string
	KilledAssemblys        []string
	StartedContainers []string
	KilledContainers  []string
	RuntimeStatus     *RuntimeStatus
	VersionInfo       string
	APIVersionInfo    string
	RuntimeType       string
	Err               error
	InspectErr        error
	StatusErr         error
}

type FakeDirectStreamingRuntime struct {
	*FakeRuntime

	// Arguments to streaming method calls.
	Args struct {
		// Attach / Exec args
		InstanceID InstanceID
		Cmd         []string
		Stdin       io.Reader
		Stdout      io.WriteCloser
		Stderr      io.WriteCloser
		TTY         bool
		// Port-forward args
		Assembly    *Assembly
		Port   int32
		Stream io.ReadWriteCloser
	}
}

var _ DirectStreamingRuntime = &FakeDirectStreamingRuntime{}

const FakeHost = "localhost:12345"

type FakeIndirectStreamingRuntime struct {
	*FakeRuntime
}

var _ IndirectStreamingRuntime = &FakeIndirectStreamingRuntime{}

// FakeRuntime should implement Runtime interfaces.
var _ Containers = &FakeRuntime{}

type FakeVersion struct {
	Version string
}

func (fv *FakeVersion) String() string {
	return fv.Version
}

func (fv *FakeVersion) Compare(other string) (int, error) {
	result := 0
	if fv.Version > other {
		result = 1
	} else if fv.Version < other {
		result = -1
	}
	return result, nil
}

type assemblysGetter interface {
	GetAssemblys(bool) ([]*Assembly, error)
}

type FakeRuntimeCache struct {
	getter assemblysGetter
}

// func NewFakeRuntimeCache(getter assemblysGetter) RuntimeCache {
// 	return &FakeRuntimeCache{getter}
// }
//
// func (f *FakeRuntimeCache) GetAssemblys() ([]*Assembly, error) {
// 	return f.getter.GetAssemblys(false)
// }
//
// func (f *FakeRuntimeCache) ForceUpdateIfOlder(time.Time) error {
// 	return nil
// }

// ClearCalls resets the FakeRuntime to the initial state.
func (f *FakeRuntime) ClearCalls() {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = []string{}
	f.AssemblyList = []*FakeAssembly{}
	f.AllAssemblyList = []*FakeAssembly{}
	f.APIAssemblyStatus = v1.AssemblyStatus{}
	f.StartedAssemblys = []string{}
	f.KilledAssemblys = []string{}
	f.StartedContainers = []string{}
	f.KilledContainers = []string{}
	f.RuntimeStatus = nil
	f.VersionInfo = ""
	f.RuntimeType = ""
	f.Err = nil
	f.InspectErr = nil
	f.StatusErr = nil
}

// UpdateAssemblyCIDR fulfills the cri interface.
func (f *FakeRuntime) UpdateAssemblyCIDR(c string) error {
	return nil
}

func (f *FakeRuntime) assertList(expect []string, test []string) error {
	if !reflect.DeepEqual(expect, test) {
		return fmt.Errorf("expected %#v, got %#v", expect, test)
	}
	return nil
}

// AssertCalls test if the invoked functions are as expected.
func (f *FakeRuntime) AssertCalls(calls []string) error {
	f.Lock()
	defer f.Unlock()
	return f.assertList(calls, f.CalledFunctions)
}

func (f *FakeRuntime) AssertStartedAssemblys(assemblys []string) error {
	f.Lock()
	defer f.Unlock()
	return f.assertList(assemblys, f.StartedAssemblys)
}

func (f *FakeRuntime) AssertKilledAssemblys(assemblys []string) error {
	f.Lock()
	defer f.Unlock()
	return f.assertList(assemblys, f.KilledAssemblys)
}

func (f *FakeRuntime) AssertStartedContainers(containers []string) error {
	f.Lock()
	defer f.Unlock()
	return f.assertList(containers, f.StartedContainers)
}

func (f *FakeRuntime) AssertKilledContainers(containers []string) error {
	f.Lock()
	defer f.Unlock()
	return f.assertList(containers, f.KilledContainers)
}

func (f *FakeRuntime) Type() string {
	return f.RuntimeType
}

func (f *FakeRuntime) Version() (Version, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "Version")
	return &FakeVersion{Version: f.VersionInfo}, f.Err
}

func (f *FakeRuntime) APIVersion() (Version, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "APIVersion")
	return &FakeVersion{Version: f.APIVersionInfo}, f.Err
}

func (f *FakeRuntime) Status() (*RuntimeStatus, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "Status")
	return f.RuntimeStatus, f.StatusErr
}

func (f *FakeRuntime) GetAssemblys(all bool) ([]*Assembly, error) {
	f.Lock()
	defer f.Unlock()

	var assemblys []*Assembly

	f.CalledFunctions = append(f.CalledFunctions, "GetAssemblys")
	if all {
		for _, fakeAssembly := range f.AllAssemblyList {
			assemblys = append(assemblys, fakeAssembly.Assembly)
		}
	} else {
		for _, fakeAssembly := range f.AssemblyList {
			assemblys = append(assemblys, fakeAssembly.Assembly)
		}
	}
	return assemblys, f.Err
}

func (f *FakeRuntime) CreateContainer(config *ContainerConfig) (InstanceID, error) {
	in := InstanceID{}
	return in, nil
}

func (f *FakeRuntime)  ResizeContainer(config *ContainerConfig) error {
	return nil
}

func (r *FakeRuntime) Stop(in InstanceID) error {
	return nil
}

func (r *FakeRuntime) Start(in InstanceID) error {
	return nil
}

func (r *FakeRuntime) Reboot(in InstanceID) error {
	return nil
}

func (r *FakeRuntime) ForceStop(in InstanceID) error {
	return nil
}

func (f *FakeRuntime) SyncAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (result AssemblySyncResult) {
	f.Lock()
	defer f.Unlock()
	//
	// f.CalledFunctions = append(f.CalledFunctions, "SyncAssembly")
	// f.StartedAssemblys = append(f.StartedAssemblys, string(assembly.UID))
	// for _, c := range assembly.Spec.Containers {
	// 	f.StartedContainers = append(f.StartedContainers, c.Name)
	// }
	// // TODO(random-liu): Add SyncResult for starting and killing containers
	// if f.Err != nil {
	// 	result.Fail(f.Err)
	// }
	return
}

func (f *FakeRuntime) KillAssembly(assembly *v1.Assembly, runningAssembly Assembly, gracePeriodOverride *int64) error {
	// f.Lock()
	// defer f.Unlock()
	//
	// f.CalledFunctions = append(f.CalledFunctions, "KillAssembly")
	// f.KilledAssemblys = append(f.KilledAssemblys, string(runningAssembly.ID))
	// for _, c := range runningAssembly.Containers {
	// 	f.KilledContainers = append(f.KilledContainers, c.Name)
	// }
	return f.Err
}

func (f *FakeRuntime) RunContainerInAssembly(container v1.Container, assembly *v1.Assembly, volumeMap map[string]volume.VolumePlugin) error {
	f.Lock()
	defer f.Unlock()
	//
	// f.CalledFunctions = append(f.CalledFunctions, "RunContainerInAssembly")
	// f.StartedContainers = append(f.StartedContainers, container.Name)
	//
	// assembly.Spec.Containers = append(assembly.Spec.Containers, container)
	// for _, c := range assembly.Spec.Containers {
	// 	if c.Name == container.Name { // Container already in the assembly.
	// 		return f.Err
	// 	}
	// }
	// assembly.Spec.Containers = append(assembly.Spec.Containers, container)
	return f.Err
}

func (f *FakeRuntime) KillContainerInAssembly(container v1.Container, assembly *v1.Assembly) error {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "KillContainerInAssembly")
	f.KilledContainers = append(f.KilledContainers, container.Name)

	// var containers []v1.Container
	// for _, c := range assembly.Spec.Containers {
	// 	if c.Name == container.Name {
	// 		continue
	// 	}
	// 	containers = append(containers, c)
	// }
	return f.Err
}

func (f *FakeRuntime) GetAssemblyStatus(uid string, name, namespace string) (*AssemblyStatus, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "GetAssemblyStatus")
	status := f.AssemblyStatus
	return &status, f.Err
}

func (f *FakeDirectStreamingRuntime) ExecInContainer(containerID InstanceID, cmd []string, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize, timeout time.Duration) error {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "ExecInContainer")
	f.Args.InstanceID = containerID
	f.Args.Cmd = cmd
	f.Args.Stdin = stdin
	f.Args.Stdout = stdout
	f.Args.Stderr = stderr
	f.Args.TTY = tty

	return f.Err
}

func (f *FakeDirectStreamingRuntime) AttachContainer(containerID InstanceID, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize) error {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "AttachContainer")
	f.Args.InstanceID = containerID
	f.Args.Stdin = stdin
	f.Args.Stdout = stdout
	f.Args.Stderr = stderr
	f.Args.TTY = tty

	return f.Err
}

func (f *FakeRuntime) GetContainerLogs(assembly *v1.Assembly, containerID InstanceID, logOptions *v1.AssemblyLogOptions, stdout, stderr io.Writer) (err error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "GetContainerLogs")
	return f.Err
}

func (f *FakeRuntime) PullImage(image ImageSpec, pullSecrets []v1.Secret) (string, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "PullImage")
	return image.Image, f.Err
}

func (f *FakeRuntime) GetImageRef(image ImageSpec) (string, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "GetImageRef")
	for _, i := range f.ImageList {
		if i.ID == image.Image {
			return i.ID, nil
		}
	}
	return "", f.InspectErr
}

func (f *FakeRuntime) ListImages() ([]Image, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "ListImages")
	return f.ImageList, f.Err
}

func (f *FakeRuntime) RemoveImage(image ImageSpec) error {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "RemoveImage")
	index := 0
	for i := range f.ImageList {
		if f.ImageList[i].ID == image.Image {
			index = i
			break
		}
	}
	f.ImageList = append(f.ImageList[:index], f.ImageList[index+1:]...)

	return f.Err
}

func (f *FakeDirectStreamingRuntime) PortForward(assembly *Assembly, port int32, stream io.ReadWriteCloser) error {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "PortForward")
	f.Args.Assembly = assembly
	f.Args.Port = port
	f.Args.Stream = stream

	return f.Err
}

func (f *FakeRuntime) GetNetNS(containerID InstanceID) (string, error) {
	// f.Lock()
	// defer f.Unlock()
	//
	// f.CalledFunctions = append(f.CalledFunctions, "GetNetNS")
	//
	// for _, fp := range f.AllAssemblyList {
	// 	for _, c := range fp.Assembly.Containers {
	// 		if c.ID == containerID {
	// 			return fp.NetnsPath, nil
	// 		}
	// 	}
	// }

	return "", f.Err
}

func (f *FakeRuntime) GetAssemblyInstanceID(assembly *Assembly) (InstanceID, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "GetAssemblyInstanceID")
	return InstanceID{}, f.Err
}

func (f *FakeRuntime) GarbageCollect(gcPolicy ContainerGCPolicy, ready bool, evictNonDeletedAssemblys bool) error {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "GarbageCollect")
	return f.Err
}

func (f *FakeRuntime) DeleteContainer(containerID InstanceID) error {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "DeleteContainer")
	return f.Err
}

func (f *FakeRuntime) ImageStats() (*ImageStats, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "ImageStats")
	return nil, f.Err
}

func (f *FakeIndirectStreamingRuntime) GetExec(id InstanceID, cmd []string, stdin, stdout, stderr, tty bool) (*url.URL, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "GetExec")
	return &url.URL{Host: FakeHost}, f.Err
}

func (f *FakeIndirectStreamingRuntime) GetAttach(id InstanceID, stdin, stdout, stderr, tty bool) (*url.URL, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "GetAttach")
	return &url.URL{Host: FakeHost}, f.Err
}

func (f *FakeIndirectStreamingRuntime) GetPortForward(assemblyName, assemblyNamespace string, assemblyUID string, ports []int32) (*url.URL, error) {
	f.Lock()
	defer f.Unlock()

	f.CalledFunctions = append(f.CalledFunctions, "GetPortForward")
	return &url.URL{Host: FakeHost}, f.Err
}

type FakeContainerCommandRunner struct {
	// what to return
	Stdout string
	Err    error

	// actual values when invoked
	InstanceID InstanceID
	Cmd         []string
}

var _ ContainerCommandRunner = &FakeContainerCommandRunner{}

func (f *FakeContainerCommandRunner) RunInContainer(containerID InstanceID, cmd []string, timeout time.Duration) ([]byte, error) {
	// record invoked values
	f.InstanceID = containerID
	f.Cmd = cmd

	return []byte(f.Stdout), f.Err
}

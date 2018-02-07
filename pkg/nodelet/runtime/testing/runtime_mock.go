/*Copyright (c) 2018 Rio Advancement Inc.*/

package testing

import (
	"io"
	"time"

	"github.com/stretchr/testify/mock"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	. "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/volume"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/remotecommand"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

type Mock struct {
	mock.Mock
}

var _ Containers = new(Mock)

// func (r *Mock) Start() error {
// 	args := r.Called()
// 	return args.Error(0)
// }

func (r *Mock) Type() string {
	args := r.Called()
	return args.Get(0).(string)
}

func (r *Mock) Version() (Version, error) {
	args := r.Called()
	return args.Get(0).(Version), args.Error(1)
}

func (r *Mock) APIVersion() (Version, error) {
	args := r.Called()
	return args.Get(0).(Version), args.Error(1)
}

func (r *Mock) Status() (*RuntimeStatus, error) {
	args := r.Called()
	return args.Get(0).(*RuntimeStatus), args.Error(0)
}

func (r *Mock) GetAssemblys(all bool) ([]*Assembly, error) {
	args := r.Called(all)
	return args.Get(0).([]*Assembly), args.Error(1)
}

func (r *Mock) CreateContainer(config *ContainerConfig) (InstanceID, error) {
	in := InstanceID{}
	return in, nil
}

func (r *Mock) ResizeContainer(config *ContainerConfig) error {
	return nil
}

func (r *Mock) Stop(in InstanceID) error {
	return nil
}

func (r *Mock) Start(in InstanceID) error {
	return nil
}

func (r *Mock) Reboot(in InstanceID) error {
	return nil
}

func (r *Mock) ForceStop(in InstanceID) error {
	return nil
}

func (r *Mock) SyncAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (result AssemblySyncResult) {
	// args := r.Called(assembly, apiStatus, status, secrets, backOff)
	// result = args.Get(0).(AssemblySyncResult)
	return
}

func (r *Mock) KillAssembly(assembly *v1.Assembly, runningAssembly Assembly, gracePeriodOverride *int64) error {
	args := r.Called(assembly, runningAssembly, gracePeriodOverride)
	return args.Error(0)
}

func (r *Mock) RunContainerInAssembly(container v1.Container, assembly *v1.Assembly, volumeMap map[string]volume.VolumePlugin) error {
	args := r.Called(assembly, assembly, volumeMap)
	return args.Error(0)
}

func (r *Mock) KillContainerInAssembly(container v1.Container, assembly *v1.Assembly) error {
	args := r.Called(assembly, assembly)
	return args.Error(0)
}

func (r *Mock) GetAssemblyStatus(uid string, name, namespace string) (*AssemblyStatus, error) {
	args := r.Called(uid, name, namespace)
	return args.Get(0).(*AssemblyStatus), args.Error(1)
}

func (r *Mock) ExecInContainer(containerID InstanceID, cmd []string, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize, timeout time.Duration) error {
	args := r.Called(containerID, cmd, stdin, stdout, stderr, tty)
	return args.Error(0)
}

func (r *Mock) AttachContainer(containerID InstanceID, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize) error {
	args := r.Called(containerID, stdin, stdout, stderr, tty)
	return args.Error(0)
}

func (r *Mock) GetContainerLogs(assembly *v1.Assembly, containerID InstanceID, logOptions *v1.AssemblyLogOptions, stdout, stderr io.Writer) (err error) {
	args := r.Called(assembly, containerID, logOptions, stdout, stderr)
	return args.Error(0)
}

func (r *Mock) PullImage(image ImageSpec, pullSecrets []v1.Secret) (string, error) {
	args := r.Called(image, pullSecrets)
	return image.Image, args.Error(0)
}

func (r *Mock) GetImageRef(image ImageSpec) (string, error) {
	args := r.Called(image)
	return args.Get(0).(string), args.Error(1)
}

func (r *Mock) ListImages() ([]Image, error) {
	args := r.Called()
	return args.Get(0).([]Image), args.Error(1)
}

func (r *Mock) RemoveImage(image ImageSpec) error {
	args := r.Called(image)
	return args.Error(0)
}

func (r *Mock) PortForward(assembly *Assembly, port uint16, stream io.ReadWriteCloser) error {
	args := r.Called(assembly, port, stream)
	return args.Error(0)
}

func (r *Mock) GetNetNS(containerID InstanceID) (string, error) {
	args := r.Called(containerID)
	return "", args.Error(0)
}

func (r *Mock) GetAssemblyInstanceID(assembly *Assembly) (InstanceID, error) {
	args := r.Called(assembly)
	return InstanceID{}, args.Error(0)
}

func (r *Mock) GarbageCollect(gcPolicy ContainerGCPolicy, ready bool, evictNonDeletedAssemblys bool) error {
	args := r.Called(gcPolicy, ready, evictNonDeletedAssemblys)
	return args.Error(0)
}

func (r *Mock) DeleteContainer(containerID InstanceID) error {
	args := r.Called(containerID)
	return args.Error(0)
}

func (r *Mock) ImageStats() (*ImageStats, error) {
	args := r.Called()
	return args.Get(0).(*ImageStats), args.Error(1)
}

// UpdateAssemblyCIDR fulfills the cri interface.
func (r *Mock) UpdateAssemblyCIDR(c string) error {
	return nil
}

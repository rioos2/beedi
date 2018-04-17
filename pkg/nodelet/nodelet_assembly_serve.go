/*Copyright (c) 2018 Rio Advancement Inc.*/

package nodelet

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server/portforward"
	remotecommandserver "gitlab.com/rioos/beedi/pkg/nodelet/container/server/remotecommand"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/remotecommand"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"time"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// findContainer finds and returns the container with the given assembly ID, full name, and container name.
// It returns nil if not found.
func (nl *Nodelet) findContainer(assemblyFullName string, assemblyUID string, containerName string) (*rioruntime.Container, error) {
	cruntime, err := nl.GetContainerRuntime()
	if err != nil {
		return nil, err
	}
	assemblys, err := cruntime.GetAssemblys(false)
	if err != nil {
		return nil, err
	}
	assemblyUID = nl.assemblyManager.TranslateAssemblyUID(assemblyUID)
	assembly := rioruntime.Assemblys(assemblys).FindAssembly(assemblyFullName, assemblyUID)
	return assembly.FindContainerByName(containerName), nil
}

// Run a command in a container, returns the combined stdout, stderr as an array of bytes
func (nl *Nodelet) RunInContainer(assemblyFullName string, assemblyUID string, containerName string, cmd []string) ([]byte, error) {
	container, err := nl.findContainer(assemblyFullName, assemblyUID, containerName)
	if err != nil {
		return nil, err
	}
	if container == nil {
		return nil, fmt.Errorf("Container not found (%q)", containerName)
	}
	// TODO(timstclair): Pass a proper timeout value.
	return nl.runner.RunInContainer(container.ID, cmd, 0)
}

// ExecInContainer executes a command in a container, connecting the supplied
// stdin/stdout/stderr to the command's IO streams.
func (nl *Nodelet) ExecInContainer(assemblyFullName string, assemblyUID string, containerName string, cmd []string, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize, timeout time.Duration) error {
	streamingRuntime, ok := nl.runtimes[rioruntime.CONTAINER].(rioruntime.DirectStreamingRuntime)
	if !ok {
		return fmt.Errorf("streaming methods not supported by runtime")
	}

	container, err := nl.findContainer(assemblyFullName, assemblyUID, containerName)
	if err != nil {
		return err
	}
	if container == nil {
		return fmt.Errorf("container not found (%q)", containerName)
	}
	return streamingRuntime.ExecInContainer(container.ID, cmd, stdin, stdout, stderr, tty, resize, timeout)
}

// AttachContainer uses the container runtime to attach the given streams to
// the given container.
func (nl *Nodelet) AttachContainer(assemblyFullName string, assemblyUID string, containerName string, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize) error {
	streamingRuntime, ok := nl.runtime[rioruntime.CONTAINER].(rioruntime.DirectStreamingRuntime)
	if !ok {
		return fmt.Errorf("Streaming methods not supported by runtime")
	}

	container, err := nl.findContainer(assemblyFullName, assemblyUID, containerName)
	if err != nil {
		return err
	}
	if container == nil {
		return fmt.Errorf("Container not found (%q)", containerName)
	}
	return streamingRuntime.AttachContainer(container.ID, stdin, stdout, stderr, tty, resize)
}

// GetNodeletContainerLogs returns logs from the container
// TODO: this method is returning logs of random container attempts, when it should be returning the most recent attempt
// or all of them.
func (nl *Nodelet) GetNodeletContainerLogs(assemblyFullName, containerName string, logOptions *v1.AssemblyLogOptions, stdout, stderr io.Writer) error {
	return nil
}

func (nl *Nodelet) ServeLogs(w http.ResponseWriter, req *http.Request) {

}

func (nl *Nodelet) PortForward(name string, uid string, port int32, stream io.ReadWriteCloser) error {
	return nil
}

// GetExec gets the URL the exec will be served from, or nil if the Nodelet will serve it.
func (kl *Nodelet) GetExec(assemblyFullName string, assemblyUID string, containerName string, cmd []string, streamOpts remotecommandserver.Options) (*url.URL, error) {
	switch streamingRuntime := kl.runtime[rioruntime.CONTAINER].(type) {
	case rioruntime.DirectStreamingRuntime:
		// Nodelet will serve the exec directly.
		return nil, nil
	case rioruntime.IndirectStreamingRuntime:
		container, err := kl.findContainer(assemblyFullName, assemblyUID, containerName)
		if err != nil {
			return nil, err
		}
		if container == nil {
			return nil, fmt.Errorf("container not found (%q)", containerName)
		}
		return streamingRuntime.GetExec(container.ID, cmd, streamOpts.Stdin, streamOpts.Stdout, streamOpts.Stderr, streamOpts.TTY)
	default:
		return nil, fmt.Errorf("container runtime does not support exec")
	}
}

func (nl *Nodelet) GetAttach(assemblyFullName string, assemblyUID string, containerName string, streamOpts remotecommandserver.Options) (*url.URL, error) {
	return &url.URL{}, nil
}

func (nl *Nodelet) GetPortForward(assemblyName, assemblyNamespace string, assemblyUID string, portForwardOpts portforward.V4Options) (*url.URL, error) {
	return &url.URL{}, nil
}

// Get a list of assemblys that have data directories.
func (nl *Nodelet) listAssemblysFromDisk() ([]string, error) {
	assemblys := []string{}
	assemblyInfos, err := ioutil.ReadDir(nl.getAssemblysDir())
	if err != nil {
		return nil, err
	}

	for i := range assemblyInfos {
		if assemblyInfos[i].IsDir() {
			assemblys = append(assemblys, string(assemblyInfos[i].Name()))
		}
	}
	return assemblys, nil
}

func (nl *Nodelet) GetActivePods() []*v1.Pod {
	activeAssemblys := make([]*v1.Pod, 0)
	// activeAssemblys := nl.filterOutTerminatedAssemblys(allAssemblys)
	return activeAssemblys
}

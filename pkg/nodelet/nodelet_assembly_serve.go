/*Copyright 2017 The Rioos Authors.*/

package nodelet

import (
  "gitlab.com/rioos/beedi/pkg/apis/core/v1"
  "gitlab.com/rioos/beedi/pkg/nodelet/container/server/portforward"
  remotecommandserver "gitlab.com/rioos/beedi/pkg/nodelet/container/server/remotecommand"
  "gitlab.com/rioos/beedi/rio.io/client-go/tools/remotecommand"
  "io"
  "net/http"
  "net/url"
  "time"
  //"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

func (nl *Nodelet) RunInContainer(name string, uid string, container string, cmd []string) ([]byte, error) {
  return []byte("test"), nil
}
func (nl *Nodelet) ExecInContainer(name string, uid string, container string, cmd []string, in io.Reader, out, err io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize, timeout time.Duration) error {
  return nil
}
func (nl *Nodelet) AttachContainer(name string, uid string, container string, in io.Reader, out, err io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize) error {
  return nil
}
func (nl *Nodelet) GetNodeletContainerLogs(podFullName, containerName string, logOptions *v1.PodLogOptions, stdout, stderr io.Writer) error {
  return nil
}
func (nl *Nodelet) ServeLogs(w http.ResponseWriter, req *http.Request) {

}
func (nl *Nodelet) PortForward(name string, uid string, port int32, stream io.ReadWriteCloser) error {
  return nil
}

func (nl *Nodelet) GetExec(podFullName string, podUID string, containerName string, cmd []string, streamOpts remotecommandserver.Options) (*url.URL, error) {
  return &url.URL{}, nil
}
func (nl *Nodelet) GetAttach(podFullName string, podUID string, containerName string, streamOpts remotecommandserver.Options) (*url.URL, error) {
  return &url.URL{}, nil
}
func (nl *Nodelet) GetPortForward(podName, podNamespace string, podUID string, portForwardOpts portforward.V4Options) (*url.URL, error) {
  return &url.URL{}, nil
}

// Get a list of pods that have data directories.
func (kl *Nodelet) listPodsFromDisk() ([]string, error) {
  pods := []string{}
  // podInfos, err := ioutil.ReadDir(kl.getPodsDir())
  // if err != nil {
  //  return nil, err
  // }

  // for i := range podInfos {
  //  if podInfos[i].IsDir() {
  //    pods = append(pods, string(podInfos[i].Name()))
  //  }
  // }
  return pods, nil
}

// GetActivePods returns non-terminal pods
func (kl *Nodelet) GetActivePods() []*v1.Pod {
  allPods := []*v1.Pod{}
  return allPods
}

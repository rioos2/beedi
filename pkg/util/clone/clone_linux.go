
package clone

import (
	"fmt"
 "os/exec"
	"github.com/golang/glog"
	// utilexec "gitlab.com/rioos/beedi/pkg/util/exec"
)

type Cloner struct {
}

func (c *Cloner) Clone(src, target string) error {
  return c.doClone(defaultCloneCommand, src, target)
}
// doMount runs the mount command. mounterPath is the path to mounter binary if containerized mounter is used.
func (c *Cloner) doClone(cpCmd, source , target string) error {
	cloneArgs := makeCloneArgs(source, target)

	glog.V(4).Infof("Cloning cmd (%s) with arguments (%s)", cpCmd, cloneArgs)
	command := exec.Command(cpCmd, cloneArgs...)
	output, err := command.CombinedOutput()
	if err != nil {
		glog.Errorf("Cloning failed: %v\nCloning command: %s\nCloning arguments: %s %v\nOutput: %s\n", err, cpCmd, source, target, string(output))
		return fmt.Errorf("clone failed: %v\nCloning command: %s\nCloning arguments: %s %v\nOutput: %s\n",
			err, cpCmd, source, target, string(output))
	}
	return err
}

// func (c *Cloner) remove(target string) error {
// 	glog.V(4).Infof("Removing file (%s) ", target)
// 	force := "-rf"
// 	command := exec.Command("rm", force, target)
// 	output, err := command.CombinedOutput()
// }

// makeMountArgs makes the arguments to the mount(8) command.
func makeCloneArgs(source, target string) []string {
	// Build mount command as follows:
	//   cp [-t $fstype] [-o $options] [$source] $target
	cloneArgs := []string{}
	if len(source) > 0 {
		cloneArgs = append(cloneArgs, source)
	}
	cloneArgs = append(cloneArgs, target)

	return cloneArgs
}

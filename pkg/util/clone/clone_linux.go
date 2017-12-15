package clone

import (
	"fmt"
	"github.com/golang/glog"
	"os/exec"
	// utilexec "gitlab.com/rioos/beedi/pkg/util/exec"
)

type Cloner struct {
}

func (c *Cloner) Clone(src, target string) error {
	return c.doClone(defaultCloneCommand, src, target)
}

// doMount runs the mount command. mounterPath is the path to mounter binary if containerized mounter is used.
func (c *Cloner) doClone(cpCmd, source, target string) error {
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

func (c *Cloner) Move(src, target string) error {
	return c.doMove(defaultMoveCommand, src, target)
}

// doMount runs the mount command. mounterPath is the path to mounter binary if containerized mounter is used.
func (c *Cloner) doMove(mvCmd, source, target string) error {
	mvArgs := makeArgsWithOmitEmpty(source, target)

	glog.V(4).Infof("Moving cmd (%s) with arguments (%s)", mvCmd, mvArgs)
	command := exec.Command(mvCmd, mvArgs...)
	output, err := command.CombinedOutput()
	if err != nil {
		glog.Errorf("Moving failed: %v\nMoving command: %s\nMoving arguments: %s %v\nOutput: %s\n", err, mvCmd, source, target, string(output))
		return fmt.Errorf("move failed: %v\nMoving command: %s\nMoving arguments: %s %v\nOutput: %s\n",
			err, mvCmd, source, target, string(output))
	}
	return err
}


func (c *Cloner) Remove(target string, force bool) error {
	glog.V(4).Infof("Removing file (%s) ", target)
	mvCmd := "rm"
	args := []string{}
	if force {
		args =  makeArgsWithOmitEmpty("-rf" , target)
	} else {
		args =  makeArgsWithOmitEmpty("-r" , target)
	}

	command := exec.Command(mvCmd, args...)
	output, err := command.CombinedOutput()
	if err != nil {
		glog.Errorf("Removing failed: %v\nRemoving command: %s\nRemoving arguments:  %v\nOutput: %s\n", err, mvCmd,  target, string(output))
		return fmt.Errorf("remove failed: %v\nRemoving command: %s\nRemoving arguments:  %v\nOutput: %s\n",
			err, mvCmd, target, string(output))
	}
	return nil
}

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

// makeMountArgs makes the arguments to the mount(8) command.
func makeArgsWithOmitEmpty(args ...string) []string {
	// Build mount command as follows:
	//   cp [-t $fstype] [-o $options] [$source] $target
	cloneArgs := []string{}
  for _, arg := range args {
		if len(arg) > 0 {
			cloneArgs = append(cloneArgs, arg)
		}
	}

	return cloneArgs
}

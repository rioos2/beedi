/* Copyright (c) 2018 Rio Advancement Inc. */

package utils

/*
import (
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func verifyWaitProc(t *testing.T, tmpDir string) {
	procFile := filepath.Join(tmpDir, "sample.proc")
	cmd := exec.Command("/bin/sh", "-c",
		fmt.Sprintf("sleep 0.5 && echo \"$$ `cut -d' ' -f22 /proc/$$/stat`\" > '%s' && sleep 1000", procFile))
	if err := cmd.Start(); err != nil {
		t.Fatalf("couldn't run command: %v", err)
	}
	defer func() {
		if err := cmd.Process.Kill(); err != nil {
			t.Fatalf("couldn't kill the process")
		}
		cmd.Wait()
	}()

	pid, err := WaitForProcess(procFile)
	if err != nil {
		t.Fatalf("WaitForProcess(): %v", err)
	} else if pid != cmd.Process.Pid {
		t.Errorf("bad pid returned by WaitForProcess: %d instead of %d", pid, cmd.Process.Pid)
	}
}

func TestWaitProc(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "waitproc-test")
	if err != nil {
		t.Fatalf("ioutil.TempDir(): %v", err)
	}
	defer os.RemoveAll(tmpDir)

	for i := 0; i < 3; i++ {
		verifyWaitProc(t, tmpDir)
	}
}
*/

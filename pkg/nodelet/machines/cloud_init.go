/* Copyright (c) 2018 Rio Advancement Inc. */

package machines

import (
	"fmt"
	"github.com/golang/glog"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	utilio "gitlab.com/rioos/beedi/pkg/util/io"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	defaultLocalPath = "/var/lib/rioos/storages/local/default"
)

func (v *VirtletManager) writeContext(contextPath string, labels map[string]string) error {
	lines := []string{}
	dns := labels[rioruntime.RioosInternalDnsServer]
	for key, value := range labels {
		if len(dns) > 0 && strings.Contains(key, "_DNS") {
			value = strings.TrimSpace(dns + " " + value)
		}
		lines = append(lines, fmt.Sprintf(`%s='%s'`, key, value))
	}
	return utilio.WriteLines(lines, contextPath)
}

func (v *VirtletManager) mkdir(path string) error {
	app := "mkdir"
	arg0 := "-p"
	arg1 := path
	cmd := exec.Command(app, arg0, arg1)
	_, err := cmd.Output()
	return err
}

func (v *VirtletManager) contextFiles() []string {
	contextFiles := []string{}
	files, err := ioutil.ReadDir(v.contextDir)
	if err != nil {
		glog.V(4).Infof("%v", err)
	}
	for _, f := range files {
		contextFiles = append(contextFiles, filepath.Join(v.contextDir, f.Name()))
	}
	return contextFiles
}

func exists(path string) (bool, error) {
	_, err := os.Stat(path)
	if err == nil {
		return true, nil
	}
	if os.IsNotExist(err) {
		return false, nil
	}
	return true, err
}

func (v *VirtletManager) removeISO(id string) error {
	contextDir := filepath.Join(v.contextStoragePath, id, "context.iso")
	fmt.Printf("remove source iso %s ", contextDir)
	if ok, _ := exists(contextDir); !ok {
		glog.V(4).Infof("file not exist")
		return nil
	}
	return v.remove(contextDir)
}

func (v *VirtletManager) createISO(id string, labels map[string]string) (string, int64, error) {
	size := int64(0)
	contextDir := filepath.Join(v.contextStoragePath, id)
	if ok, _ := exists(contextDir); !ok {
		if err := v.mkdir(contextDir); err != nil {
			return "", size, err
		}
	}

	contextPath := filepath.Join(contextDir, "context.sh")
	err := v.writeContext(contextPath, labels)
	if err != nil {
		return "", size, err
	}
	outPath := filepath.Join(v.contextStoragePath, id, "context.iso")

	contextFiles := v.contextFiles()
	contextFiles = append(contextFiles, contextPath)
	// genisoimage -V CONTEXT -o iso_outputname -r context.sh init.sh gulpd VERSION
	args := []string{"-V", "CONTEXT", "-o", outPath, "-r"}
	cmdArgs := append(args, contextFiles...)
	cmd := exec.Command("genisoimage", cmdArgs...)

	_, err = cmd.Output()
	if err != nil {
		glog.V(4).Infof("error generating context iso : %v", err.Error())
		return "", size, err
	}
	return outPath, size, nil
}

func (v *VirtletManager) clone(src, dest string) error {
	// genisoimage -V CONTEXT -o iso_outputname -r context.sh init.sh gulpd VERSION
	app := "cp"
	cmd := exec.Command(app, src, dest)
	_, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return err
	}
	return nil
}

func (v *VirtletManager) remove(dest string) error {
	app := "rm"
	cmd := exec.Command(app, "-r", dest)
	_, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return err
	}
	return nil
}

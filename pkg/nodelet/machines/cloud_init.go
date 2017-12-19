/* Copyright (c) 2017 RioCorp Inc. */

package machines

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	// "path/filepath"
	"github.com/golang/glog"
	utilio "gitlab.com/rioos/beedi/pkg/util/io"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"io/ioutil"
)

const (
	defaultLocalPath = "/var/lib/rioos/storages/local/default/vms"
)

func (v *VirtletManager) writeContext(contextPath string, labels map[string]string) error {
	lines := []string{}
	dns := labels[rioruntime.RioosInternalDnsServer]
	for key, value := range labels {
		if len(dns) > 0 && strings.Contains(key, "_DNS") {
			value = strings.TrimSpace(dns + " " + value)
		}
		lines = append(lines, fmt.Sprintf(`%s="%s"`, key, value))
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
		contextFiles = append(contextFiles, v.contextDir+"/"+f.Name())
	}
	return contextFiles
}

func (v *VirtletManager) createISO(id string, labels map[string]string) (string, int64, error) {
	size := int64(0)
	contextPath := defaultLocalPath + "/" + id + "/context.sh"
	err := v.writeContext(contextPath, labels)
	if err != nil {
		return "", size, err
	}
	outPath := defaultLocalPath + "/" + id + "/context.iso"

	contextFiles := v.contextFiles()
	contextFiles = append(contextFiles, contextPath)
	// genisoimage -V CONTEXT -o iso_outputname -r context.sh init.sh gulpd VERSION
	args := []string{"-V", "CONTEXT", "-o", outPath, "-r"}
	cmdArgs := append(args, contextFiles...)
	cmd := exec.Command("genisoimage", cmdArgs...)

	out, err := cmd.Output()
	if err != nil {
		glog.V(4).Infof("error generating context iso : %v", err.Error())
		return "", size, err
	}
	fmt.Println(string(out))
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

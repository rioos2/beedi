/* Copyright (c) 2018 Rio Advancement Inc. */

package disk

import (
	// "os"
	"fmt"
	"github.com/golang/glog"
	v1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
	"regexp"
	"runtime"
	"strings"
)

func DiskInfo() ([]v1.Disk, error) {
	sout, err := diskInfo()
	if err != nil {
		return nil, err
	}
	disks := setUsedSize(parselsblk(strings.Split(sout, "\n")))
	return disks, nil
}

func setUsedSize(disks []v1.Disk) []v1.Disk {
	newDisks := []v1.Disk{}
	for _, disk := range disks {
		if len(disk.Mounted) > 0 {
			if str, err := df(disk.Mounted); err == nil {
				tused := parseUsed(strings.Split(str, "\n"))
				if tused != "" {
					used := binSize(tused)
					disk.UsedSize = used
				}
			}
		}
		newDisks = append(newDisks, disk)
	}
	return newDisks
}

func parseUsed(lines []string) string {
	if len(lines) > 1 {
		chunks2 := strings.Fields(lines[1])
		if len(chunks2) > 5 && chunks2[3] != "" {
			return chunks2[3]
		}
	}
	return ""
}

func df(mounted string) (string, error) {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		sout, err := exe.Command("df", "-h", mounted).CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary df is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	case "darwin":
		sout, err := exe.Command("df", "-h", mounted).CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary df is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	}
	return "", fmt.Errorf("unsupported distro system")

}

func diskInfo() (string, error) {
	exe := exec.New()
	switch runtime.GOOS {
	case "linux":
		sout, err := exe.Command("lsblk").CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary lsblk is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	case "darwin":
		sout, err := exe.Command("lsblk").CombinedOutput()
		if err != nil {
			glog.V(4).Infof("Required binary lsblk is missing %v", err)
			return string(sout), err
		}
		return string(sout), nil
	}
	return "", fmt.Errorf("unsupported distro system")
}

func parselsblk(lines []string) []v1.Disk {
	blk := []v1.Disk{}
	reg, err := regexp.Compile("[^A-Za-z0-9]+")
	if err != nil {
		glog.V(4).Infof("%s", err)
		return blk
	}
	reg2, err := regexp.Compile("[^-A-Za-z0-9]+")
	if err != nil {
		glog.V(4).Infof("%s", err)
		return blk
	}
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) > 5 && chunks[0] != "NAME" {
			d := v1.Disk{}
			switch len(chunks) {
			case 6:
				a := strings.TrimSpace(reg.ReplaceAllString(chunks[0], ""))
				d.Disk = a
				d.Size = chunks[3]
				d.Type = chunks[5]
				d.Mounted = ""
			case 7:
				if chunks[6] == "lvm" {
					a := strings.TrimSpace(reg2.ReplaceAllString(chunks[0], ""))
					d.Disk = a
					d.Size = chunks[4]
					d.Type = chunks[6]
					d.Mounted = ""
				} else {
					a := strings.TrimSpace(reg.ReplaceAllString(chunks[0], ""))
					d.Disk = a
					d.Size = chunks[3]
					d.Type = chunks[5]
					d.Mounted = chunks[6]
				}

			}
			d.Size = binSize(d.Size)
			blk = append(blk, d)
		}
	}
	return blk
}

func binSize(size string) string {
	bytes, err := bytefmt.ParseBytes(size)
	if err != nil {
		return size
	}
	return bytefmt.BinarySI(bytes, bytefmt.By)
}

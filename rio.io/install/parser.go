/* Copyright (c) 2018 Rio Advancement Inc. */

package install

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"regexp"
	"strings"
)

type HostInfos struct {
	Status        string             `json:"status"`
	Statusmsg     string             `json:"statusmsg"`
	Cpu           string             `json:"cpu"`
	RAM           string             `json:"ram"`
	OS            string             `json:"os"`
	Hostname      string             `json:"hostname"`
	Disks         *[]apihelpers.Disk `json:"disks"`
	MachineId     string             `json:"machineid"`
	SystemUUID    string             `json:"systemuuid"`
	Architecture  string             `json:"architecture"`
	KernalVersion string             `json:"kenalversion"`
}

func (a *HostInfos) ParserCommand(str string) error {
	var key string
	m := make(map[string][]string)
	commands := strings.Split(strings.TrimSpace(str), "[EXEC    ][COMMAND]")
	if len(commands) <= 1 {
		return fmt.Errorf("Failed to execute command")
	}
	for _, j := range commands {
		switch true {
		case strings.Contains(j, "# free -m"):
			key = "free_mem"
		case strings.Contains(j, "# lsblk"):
			key = "lsblk"
		case strings.Contains(j, "# lscpu"):
			key = "lscpu"
		case strings.Contains(j, "# hostname"):
			key = "hostname"
		case strings.Contains(j, "# lsb_release -s -d"):
			key = "os"
		case strings.Contains(j, "# cat /var/lib/dbus/machine-id"):
			key = "machineid"
		case strings.Contains(j, "# cat /sys/devices/virtual/dmi/id/product_uuid"):
			key = "systemuuid"
		case strings.Contains(j, "# dpkg --print-architecture"):
			key = "architecture"
		case strings.Contains(j, "# uname -r"):
			key = "kernalversion"
		}
		lines1 := strings.Split(strings.TrimSpace(j), "\n")
		m[key] = parserLines(lines1)
	}
	a.Cpu = parseCpu(m["lscpu"])
	a.RAM = parseRam(m["free_mem"])
	a.Disks = parselsblk(m["lsblk"])
	a.OS = parseOS(m["os"])
	a.Hostname = parseHostName(m["hostname"])
	a.MachineId = parseMachineId(m["machineid"])
	a.SystemUUID = parseSystemId(m["systemuuid"])
	a.Architecture = parseArchitecture(m["architecture"])
	a.KernalVersion = parseKernalVersion(m["kernalversion"])
	return nil
}

func parseHostName(lines []string) string {
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) == 1 {
			return chunks[0]
		}
	}
	return ""
}

func parseOS(lines []string) string {
	for _, line := range lines {
		if strings.Contains(line, "Ubuntu") {
			os := strings.TrimSpace(line)
			return os
		}
	}
	return ""
}

func parseMachineId(lines []string) string {
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) == 1 {
			return chunks[0]
		}
	}
	return ""
}

func parseSystemId(lines []string) string {
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) == 1 {
			return chunks[0]
		}
	}
	return ""
}

func parseArchitecture(lines []string) string {
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) == 1 {
			return chunks[0]
		}
	}
	return ""
}

func parseKernalVersion(lines []string) string {
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) == 1 {
			return chunks[0]
		}
	}
	return ""
}

func parserLines(lines []string) []string {
	var lines2 []string
	for _, k := range lines {
		s := strings.Split(k, "] ")
		if len(s) > 1 {
			lines2 = append(lines2, s[1])
		}
	}
	return lines2
}

func parselsblk(lines []string) *[]apihelpers.Disk {
	blk := []apihelpers.Disk{}
	reg, err := regexp.Compile("[^A-Za-z0-9]+")
	if err != nil {
		glog.V(4).Info(err)
	}
	reg2, err := regexp.Compile("[^-A-Za-z0-9]+")
	if err != nil {
		glog.V(4).Info(err)
	}
	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) > 5 && chunks[0] != "NAME" {
			d := apihelpers.Disk{}
			switch len(chunks) {
			case 6:
				a := strings.TrimSpace(reg.ReplaceAllString(chunks[0], ""))
				d.Disk = a
				d.Size = chunks[3]
				d.Type = chunks[5]
				d.Point = ""
			case 7:
				if chunks[6] == "lvm" {
					a := strings.TrimSpace(reg2.ReplaceAllString(chunks[0], ""))
					d.Disk = a
					d.Size = chunks[4]
					d.Type = chunks[6]
					d.Point = ""
				} else {
					a := strings.TrimSpace(reg.ReplaceAllString(chunks[0], ""))
					d.Disk = a
					d.Size = chunks[3]
					d.Type = chunks[5]
					d.Point = chunks[6]
				}
			}
			blk = append(blk, d)
		}
	}
	return &blk
}

func parseRam(lines []string) string {
	for _, line := range lines {
		if strings.Contains(line, "Mem:") {
			chunks := strings.Fields(line)
			if len(chunks) > 5 {
				return chunks[1]
			}
		}
	}
	return ""
}

func parseCpu(lines []string) string {
	for _, line := range lines {
		chunks := strings.Fields(line)
		if chunks[0] == "CPU(s):" {
			return strings.TrimSpace(chunks[1])
		}
	}
	return ""
}

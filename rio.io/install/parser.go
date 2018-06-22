/* Copyright (c) 2018 Rio Advancement Inc. */

package install

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/util/slice"
	"regexp"
	"strconv"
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

func ParserHostInfoTemplate(str string) (*apihelpers.HostInfo, error) {
	var key string
	m := make(map[string][]string)
	hostInfo := &apihelpers.HostInfo{}
	commands := strings.Split(strings.TrimSpace(str), "[EXEC    ][COMMAND]")
	if len(commands) <= 1 {
		return hostInfo, fmt.Errorf("Failed to execute command")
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
		case strings.Contains(j, "# if [ -f /var/lib/dbus/machine-id ]"):
			key = "machineid"
		case strings.Contains(j, "# sudo cat /sys/devices/virtual/dmi/id/product_uuid"):
			key = "systemuuid"
		case strings.Contains(j, "# dpkg --print-architecture"):
			key = "architecture"
		case strings.Contains(j, "# uname -r"):
			key = "kernalversion"
		}
		lines1 := strings.Split(strings.TrimSpace(j), "\n")
		m[key] = parserLines(lines1)
	}
	hostInfo.Cpu = parseCpu(m["lscpu"])
	hostInfo.Memory = parseRam(m["free_mem"])
	hostInfo.Disks = parselsblk(m["lsblk"])
	hostInfo.OS_Image = parseOS(m["os"])
	hostInfo.HostName = parseHostName(m["hostname"])
	hostInfo.MachineId = parseMachineId(m["machineid"])
	hostInfo.SystemUUID = parseSystemId(m["systemuuid"])
	hostInfo.Architecture = parseArchitecture(m["architecture"])
	hostInfo.KernelVersion = parseKernalVersion(m["kernalversion"])
	return hostInfo, nil
}

// Parse template
func ParseStatusTemplate(packages []string, outstr string) ([]apihelpers.Status, error) {
	m := make(map[string][]string)
	statuses := make([]apihelpers.Status, len(packages))
	commands := strings.Split(strings.TrimSpace(outstr), "[EXEC    ][COMMAND]")
	if len(commands) <= 1 {
		return statuses, fmt.Errorf("Failed to execute command")
	}

	if len(packages) != len(commands) {
		glog.Errorf("Command output and packages are mismatch, some packages may failed")
	}

	for _, out := range commands {
		for _, p := range packages {
			if strings.Contains(out, fmt.Sprintf("# systemctl status %s", p)) {
				lines1 := strings.Split(strings.TrimSpace(out), "\n")
				m[p] = parserLines(lines1)
			}
		}
	}

	for packageName, out := range m {
		status := parseSystemdStatus(out)
		status.PackageName = packageName
		statuses = append(statuses, status)
	}

	return statuses, nil
}

func parseSystemdStatus(lines []string) apihelpers.Status {
	var installed bool
	var status apihelpers.ApplicationStatus

	for _, line := range lines {
		chunks := strings.Fields(line)
		if len(chunks) >= 3 && (slice.HasElem(chunks, "Active:") || slice.HasElem(chunks, "Loaded:")) {
			switch {
			case chunks[1] == "inactive" && strings.Contains(chunks[2], "dead"):
				status = apihelpers.InactiveDead
			case chunks[1] == "active" && strings.Contains(chunks[2], "running"):
				status = apihelpers.ActiveRunning
			case strings.Contains(strings.ToLower(chunks[0]), "loaded") && strings.Contains(strings.ToLower(chunks[1]), "loaded"):
				installed = true
			}
		}
	}

	return apihelpers.Status{
		Installed: installed,
		Status:    status,
	}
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

func parselsblk(lines []string) []apihelpers.Disk {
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
	return blk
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

func parseCpu(lines []string) int {
	for _, line := range lines {
		chunks := strings.Fields(line)
		if chunks[0] == "CPU(s):" {
			cpu, _ := strconv.Atoi(strings.TrimSpace(chunks[1]))
			return cpu
		}
	}
	return 0
}

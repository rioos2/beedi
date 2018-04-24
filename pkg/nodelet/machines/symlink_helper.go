/*Copyright (c) 2018 Rio Advancement Inc.*/

package machines

import (
	"fmt"
	"path"
)

const (
	prefixMachinelogPath    = "/var/lib/rioos/logs/machines"
	prefixMachineSourcePath = "/var/log/libvirt/qemu"
)

func legacyLogSymlink(accountId string, asmId string, machineID string) string {
	return path.Join(prefixMachinelogPath, accountId, asmId, fmt.Sprintf("%s.log", machineID))
}

func machineSourcePath(machineName string) string {
	return path.Join(prefixMachineSourcePath, fmt.Sprintf("%s.log", machineName))
}

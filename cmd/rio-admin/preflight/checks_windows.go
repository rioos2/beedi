// +build windows

/*
Copyright 2017 The RioOS Authors.
*/

package preflight

import (
	"fmt"
	"os/exec"
	"strings"
)

// Check validates if an user has elevated (administrator) privileges.
func (ipuc IsPrivilegedUserCheck) Check() (warnings, errors []error) {
	errors = []error{}

	// The "Well-known SID" of Administrator group is S-1-5-32-544
	// The following powershell will return "True" if run as an administrator, "False" otherwise
	// See https://msdn.microsoft.com/en-us/library/cc980032.aspx
	args := []string{"[bool](([System.Security.Principal.WindowsIdentity]::GetCurrent()).groups -match \"S-1-5-32-544\")"}
	isAdmin, err := exec.Command("powershell", args...).Output()

	if err != nil {
		errors = append(errors, fmt.Errorf("unable to determine if user is running as administrator: %s", err))
	} else if strings.EqualFold(strings.TrimSpace(string(isAdmin)), "false") {
		errors = append(errors, fmt.Errorf("user is not running as administrator"))
	}

	return nil, errors
}

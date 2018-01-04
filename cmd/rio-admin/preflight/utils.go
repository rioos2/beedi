/*
Copyright 2017 The RioOS Authors.
*/

package preflight

import (
	"fmt"
	"os/exec"
	"regexp"
	"strings"

	"gitlab.com/rioos/beedi/pkg/util/version"
)

// GetNodeletVersion is helper function that returns version of nodelet available in $PATH
func GetNodeletVersion() (*version.Version, error) {
	nodeletVersionRegex := regexp.MustCompile(`^\s*RioOS v((0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)([-0-9a-zA-Z_\.+]*)?)\s*$`)

	out, err := exec.Command("nodelet", "--version").Output()
	if err != nil {
		return nil, err
	}

	cleanOutput := strings.TrimSpace(string(out))
	subs := nodeletVersionRegex.FindAllStringSubmatch(cleanOutput, -1)
	if len(subs) != 1 || len(subs[0]) < 2 {
		return nil, fmt.Errorf("Unable to parse output from Nodelet: %q", cleanOutput)
	}
	return version.ParseSemantic(subs[0][1])
}

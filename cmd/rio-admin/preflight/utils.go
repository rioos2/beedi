/*
Copyright 2017 The RioOS Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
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

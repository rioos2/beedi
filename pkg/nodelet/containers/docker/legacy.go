/*
Copyright (c) 2018 Rio Advancement Inc.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package docker

import (
	"fmt"
	"path"
)

// This file implements the functions that are needed for backward
// compatibility. Therefore, it imports various rioos packages
// directly.

const (
	// legacyContainerLogsDir is the legacy location of container logs. It is the same with
	// nodelet.containerLogsDir.
	legacyContainerLogsDir = "/var/lib/rioos/logs/containers"
	legacyLogSuffix        = "log"
)

// legacyLogSymlink composes the legacy container log path. It is only used for legacy cluster
// logging support.
func legacyLogSymlink(accountId string, asmId string, containerID string) string {
	return path.Join(legacyContainerLogsDir, accountId, asmId, fmt.Sprintf("%s.log", containerID))
}

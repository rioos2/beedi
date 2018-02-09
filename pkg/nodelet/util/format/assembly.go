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

package format

import (
	"fmt"
	"strings"
	"time"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

type assemblyHandler func(*v1.Assembly) string

// Assembly returns a string representing a assembly in a consistent human readable format,
// with assembly UID as part of the string.
func Assembly(assembly *v1.Assembly) string {
	return desc(assembly.Name, assembly.Namespace, assembly.Id)
}

// Assembly returns a string representing a assembly in a consistent human readable format,
// with assembly UID as part of the string.
func AssemblyFactory(assemblyfactory *v1.AssemblyFactory) string {
	return desc(assemblyfactory.Name, assemblyfactory.Namespace, assemblyfactory.Id)
}

// AssemblyDesc returns a string representing a assembly in a consistent human readable format,
// with assembly UID as part of the string.
func AssemblyDesc(assemblyName, assemblyNamespace string, uid string) string {
	// Use underscore as the delimiter because it is not allowed in assembly name
	// (DNS subdomain format), while allowed in the container name format.
	return desc(assemblyName, assemblyNamespace, string(uid))
}

// desc returns a string representing a assembly in a consistent human readable format,
// with assembly UID as part of the string.
func desc(assemblyName, assemblyNamespace, uid string) string {
	// Use underscore as the delimiter because it is not allowed in assembly name
	// (DNS subdomain format), while allowed in the container name format.
	return fmt.Sprintf("%s_%s(%s)", assemblyName, assemblyNamespace, uid)
}

// AssemblyWithDeletionTimestamp is the same as Assembly. In addition, it prints the
// deletion timestamp of the assembly if it's not nil.
func AssemblyWithDeletionTimestamp(assembly *v1.Assembly) string {
	var deletionTimestamp string
	if assembly.DeletionTimestamp != nil {
		deletionTimestamp = ":DeletionTimestamp=" + assembly.DeletionTimestamp.UTC().Format(time.RFC3339)
	}
	return Assembly(assembly) + deletionTimestamp
}

// Assemblys returns a string representating a list of assemblys in a human
// readable format.
func Assemblys(assemblys []*v1.Assembly) string {
	return aggregateAssemblys(assemblys, Assembly)
}

// AssemblysWithDeletiontimestamps is the same as Assemblys. In addition, it prints the
// deletion timestamps of the assemblys if they are not nil.
func AssemblysWithDeletiontimestamps(assemblys []*v1.Assembly) string {
	return aggregateAssemblys(assemblys, AssemblyWithDeletionTimestamp)
}

func aggregateAssemblys(assemblys []*v1.Assembly, handler assemblyHandler) string {
	assemblyStrings := make([]string, 0, len(assemblys))
	for _, assembly := range assemblys {
		assemblyStrings = append(assemblyStrings, handler(assembly))
	}
	return fmt.Sprintf(strings.Join(assemblyStrings, ", "))
}

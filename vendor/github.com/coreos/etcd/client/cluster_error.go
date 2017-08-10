// Copyright 2015 The etcd Authors
//
// 
// 
// You may obtain a copy of the License at
//
//     
//
// 
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package client

import "fmt"

type ClusterError struct {
	Errors []error
}

func (ce *ClusterError) Error() string {
	s := ErrClusterUnavailable.Error()
	for i, e := range ce.Errors {
		s += fmt.Sprintf("; error #%d: %s\n", i, e)
	}
	return s
}

func (ce *ClusterError) Detail() string {
	s := ""
	for i, e := range ce.Errors {
		s += fmt.Sprintf("error #%d: %s\n", i, e)
	}
	return s
}

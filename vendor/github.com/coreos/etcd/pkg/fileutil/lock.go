// Copyright 2016 The etcd Authors
//
// 
// 
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// 
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package fileutil

import (
	"errors"
	"os"
)

var (
	ErrLocked = errors.New("fileutil: file already locked")
)

type LockedFile struct{ *os.File }

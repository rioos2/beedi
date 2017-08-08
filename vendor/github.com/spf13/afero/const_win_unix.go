// Copyright © 2016 Steve Francia <spf@spf13.com>.
//
// 
// 
// You may obtain a copy of the License at
// 
//
// 
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.
// +build !darwin
// +build !openbsd
// +build !freebsd
// +build !dragonfly
// +build !netbsd

package afero

import (
	"syscall"
)

const BADFD = syscall.EBADFD

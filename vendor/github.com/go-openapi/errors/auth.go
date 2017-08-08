// Copyright 2015 go-swagger maintainers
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

package errors

// Unauthenticated returns an unauthenticated error
func Unauthenticated(scheme string) Error {
	return New(401, "unauthenticated for %s", scheme)
}

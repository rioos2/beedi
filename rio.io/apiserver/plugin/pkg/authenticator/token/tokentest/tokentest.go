/*
Copyright (c) 2018 Rio Advancement Inc.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package tokentest

import "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authentication/user"

type TokenAuthenticator struct {
	Tokens map[string]*user.DefaultInfo
}

func New() *TokenAuthenticator {
	return &TokenAuthenticator{
		Tokens: make(map[string]*user.DefaultInfo),
	}
}
func (a *TokenAuthenticator) AuthenticateToken(value string) (user.Info, bool, error) {
	user, ok := a.Tokens[value]
	if !ok {
		return nil, false, nil
	}
	return user, true, nil
}

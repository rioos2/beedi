/*
Copyright 2017 The Rioos Authors.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package initializer_test

import (
	"testing"
	"time"

	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/admission"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/admission/initializer"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authorization/authorizer"
	"gitlab.com/rioos/beedi/pkg/client/informers"
	rioos "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
)

// TestWantsAuthorizer ensures that the authorizer is injected
// when the WantsAuthorizer interface is implemented by a plugin.
func TestWantsAuthorizer(t *testing.T) {
	target, err := initializer.New(nil, nil, &TestAuthorizer{})
	if err != nil {
		t.Fatalf("expected to create an instance of initializer but got an error = %s", err.Error())
	}
	wantAuthorizerAdmission := &WantAuthorizerAdmission{}
	target.Initialize(wantAuthorizerAdmission)
	if wantAuthorizerAdmission.auth == nil {
		t.Errorf("expected authorizer to be initialized but found nil")
	}
}

// TestWantsExternalRioClientSet ensures that the clienset is injected
// when the WantsExternalRioClientSet interface is implemented by a plugin.
func TestWantsExternalRioClientSet(t *testing.T) {
	cs := &fake.Clientset{}
	target, err := initializer.New(cs, nil, &TestAuthorizer{})
	if err != nil {
		t.Fatalf("expected to create an instance of initializer but got an error = %s", err.Error())
	}
	wantExternalRioClientSet := &WantExternalRioClientSet{}
	target.Initialize(wantExternalRioClientSet)
	if wantExternalRioClientSet.cs != cs {
		t.Errorf("expected clientset to be initialized")
	}
}

// TestWantsExternalRioInformerFactory ensures that the informer factory is injected
// when the WantsExternalRioInformerFactory interface is implemented by a plugin.
func TestWantsExternalRioInformerFactory(t *testing.T) {
	cs := &fake.Clientset{}
	sf := informers.NewSharedInformerFactory(cs, time.Duration(1)*time.Second)
	target, err := initializer.New(cs, sf, &TestAuthorizer{})
	if err != nil {
		t.Fatalf("expected to create an instance of initializer but got an error = %s", err.Error())
	}
	wantExternalRioInformerFactory := &WantExternalRioInformerFactory{}
	target.Initialize(wantExternalRioInformerFactory)
	if wantExternalRioInformerFactory.sf != sf {
		t.Errorf("expected informer factory to be initialized")
	}
}

// WantExternalRioInformerFactory is a test stub that fulfills the WantsExternalRioInformerFactory interface
type WantExternalRioInformerFactory struct {
	sf informers.SharedInformerFactory
}

func (self *WantExternalRioInformerFactory) SetExternalRioInformerFactory(sf informers.SharedInformerFactory) {
	self.sf = sf
}
func (self *WantExternalRioInformerFactory) Admit(a admission.Attributes) error { return nil }
func (self *WantExternalRioInformerFactory) Handles(o admission.Operation) bool { return false }
func (self *WantExternalRioInformerFactory) Validate() error                    { return nil }

var _ admission.Interface = &WantExternalRioInformerFactory{}
var _ initializer.WantsExternalRioInformerFactory = &WantExternalRioInformerFactory{}

// WantExternalRioClientSet is a test stub that fulfills the WantsExternalRioClientSet interface
type WantExternalRioClientSet struct {
	cs rioos.Interface
}

func (self *WantExternalRioClientSet) SetExternalRioClientSet(cs rioos.Interface) { self.cs = cs }
func (self *WantExternalRioClientSet) Admit(a admission.Attributes) error               { return nil }
func (self *WantExternalRioClientSet) Handles(o admission.Operation) bool               { return false }
func (self *WantExternalRioClientSet) Validate() error                                  { return nil }

var _ admission.Interface = &WantExternalRioClientSet{}
var _ initializer.WantsExternalRioClientSet = &WantExternalRioClientSet{}

// WantAuthorizerAdmission is a test stub that fulfills the WantsAuthorizer interface.
type WantAuthorizerAdmission struct {
	auth authorizer.Authorizer
}

func (self *WantAuthorizerAdmission) SetAuthorizer(a authorizer.Authorizer) { self.auth = a }
func (self *WantAuthorizerAdmission) Admit(a admission.Attributes) error    { return nil }
func (self *WantAuthorizerAdmission) Handles(o admission.Operation) bool    { return false }
func (self *WantAuthorizerAdmission) Validate() error                       { return nil }

var _ admission.Interface = &WantAuthorizerAdmission{}
var _ initializer.WantsAuthorizer = &WantAuthorizerAdmission{}

// TestAuthorizer is a test stub for testing that fulfills the authorizer interface.
type TestAuthorizer struct{}

func (t *TestAuthorizer) Authorize(a authorizer.Attributes) (authorized bool, reason string, err error) {
	return false, "", nil
}

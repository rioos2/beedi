package rioos

/*import (
	"os"
	"testing"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	extensions "gitlab.com/rioos/beedi/pkg/apis/extensions/v1beta1"
	"gitlab.com/rioos/beedi/pkg/client/cache"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRoute(te *testing.T) {
	var (
		is    = assert.New(te)
		tests = []struct {
			expected    string
			annotations map[string]string
		}{
			{"Route()", map[string]string{}},
			{"Route(host(`abc`) && prefix(`/f`))", map[string]string{"host": "abc", "prefix": "/f"}},
			{"Route(method(`GET`) && method(`POST`))", map[string]string{"methods": "get; post"}},
			{
				"Route(header(`X-Foo`, `Bar`) && headerRegexp(`X-Bif`, `Baz.*`))",
				map[string]string{"headers": "X-Foo=Bar; X-Bif=|Baz.*|"},
			},
			{
				"Route(hostRegexp(`.*local`) && pathRegexp(`/f/b.*`))",
				map[string]string{"host": "|.*local|", "path": "|/f/b.*|"},
			},
		}
	)

	for _, t := range tests {
		r := NewRoute("foo", t.annotations)
		is.Equal(t.expected, r.String())
	}
}
*/

package vulcand

/*
import (
	"os"
	"testing"

	"github.com/golang/glog"
	"github.com/stretchr/testify/assert"
	rioos "gitlab.com/rioos/beedi/pkg/controllers/service/loadbalancer/providers"
	vroute "github.com/vulcand/route"

)

func TestBuildRoute(te *testing.T) {
	var (
		is    = assert.New(te)
		tests = []struct {
			expected    string
			annotations map[string]string
		}{
			{"PathRegexp(`.*`)", map[string]string{}},
			{"Host(`abc`) && PathRegexp(`/f.*`)", map[string]string{"host": "abc", "prefix": "/f"}},
			{"Method(`GET`) && Method(`POST`)", map[string]string{"methods": "get; post"}},
			{
				"Header(`X-Foo`, `Bar`) && HeaderRegexp(`X-Bif`, `Baz.*`)",
				map[string]string{"headers": "X-Foo=Bar; X-Bif=|Baz.*|"},
			},
			{
				"HostRegexp(`.*local`) && PathRegexp(`/f/b.*`)",
				map[string]string{"host": "|.*local|", "path": "|/f/b.*|"},
			},
		}
	)

	if testing.Verbose() {
		logger.Configure("debug", "[test-vulcan-buildroute] ", os.Stdout)
		defer logger.SetLevel("error")
	}

	for _, t := range tests {
		rt := rioos.NewRoute("foo", t.annotations)
		actual := NewRoute(rt).String()
		is.Equal(t.expected, actual)
		is.True(vroute.IsValid(actual))
	}
}*/

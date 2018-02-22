package v1

import (
	kapi "gitlab.com/rioos/beedi/pkg/api"
	restclient "gitlab.com/rioos/beedi/pkg/client/rest"

	api "gitlab.com/rioos/beedi/pkg/apis/build/v1"
)

// BuildLogsNamespacer has methods to work with BuildLogs resources in a namespace
type BuildLogsNamespacer interface {
	BuildLogs() BuildLogsInterface
}

// BuildLogsInterface exposes methods on BuildLogs resources.
type BuildLogsInterface interface {
	Get(name string, opts api.BuildLogOptions) *restclient.Request
}

// buildLogs implements BuildLogsNamespacer interface
type buildLogs struct {
	r  restclient.Interface
	ns string
}

// newBuildLogs returns a buildLogs
func newBuildLogs(c *BuildV1Client) *buildLogs {
	return &buildLogs{
		r: c.RESTClient(),
	}
}

// Get builds and returns a buildLog request
func (c *buildLogs) Get(name string, opts api.BuildLogOptions) *restclient.Request {
	return c.r.Get().Namespace(c.ns).Resource("builds").Name(name).SubResource("log").VersionedParams(&opts, kapi.ParameterCodec)
}

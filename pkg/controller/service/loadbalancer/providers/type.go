package providers

type Resource struct {
	*Route
	id          string
	annotations annotations
	servers     ServerList
	websocket   bool
}

type ResourceList []*Resource

type EndpointServer struct {
	id, scheme, ip string
	port           int
	websocket      bool
}

type ServerList []*EndpointServer

type Route struct {
	parts []*routePart
}

type routePart struct {
	kind, header, value string
	regex               bool
}

type annotations map[string]string

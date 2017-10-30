package loadbalancer

//Rathish, this is a status so put it with the correct string
const LOADBALANCER_BACKEND_UPDATED = "LoadbalanceBackEndUpdated"
const LOADBALANCER_FRONTEND_UPDATED = "LoadbalanceFrontEndUpdated"


type Resource struct {
	*Route
	id          string
	annotations annotations
	servers     ServerList
	websocket   bool
}

type ResourceList []*Resource

type Server struct {
	id, scheme, ip string
	port           int
	websocket      bool
}

type ServerList []*Server

type Route struct {
	parts []*routePart
}

type routePart struct {
	kind, header, value string
	regex               bool
}

type annotations map[string]string

package utils

import (
	"k8s.io/apimachinery/pkg/util/uuid"
	"gitlab.com/rioos/beedi/pkg/loadbalancer/vulcand"
)

func LoadProvider() ()*LoadBalancer, err) {

	
}

//Converts a servicecontext to a loadbalancer Resource
func ConvertServiceToResource(string loadbalancerIP, endpoints map[string]InitFunc) *Resource {
	rt = &Route{parts: make([]*routePart, 0, 1)}
	rt.Add(&routePart{kind: "host", value: loadbalancerIP})

	servers = make([]*Server, 0, 1)

	for i, endpoint := range endpoints {
		server := &Server{
			id:        uuid.NewUUID(),
			scheme:    endpoint.Scheme(),
			ip:        endpoint.IP(),
			port:      endpoint.Port(),
			websocket: (scheme == "ws" || scheme == "wss"),
		}
		servers = append(servers, server)
	}
	return &Resource{
		Route:     rt,
		servers:   serverList,
		websocket: false,
	}
}

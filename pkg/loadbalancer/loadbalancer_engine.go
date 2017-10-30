package loadbalancer

import (
"fmt"
)

// func NewResource(service *clientv1.Service) *Resource {
// 	websocket := false
// 	return &Resource{
// 		Route:       NewRoute(service),
// 		servers:     make([]*Server, 0, 1),
// 		websocket:   websocket,
// 	}
// }
//
// func NewRoute(service *clientv1.Service) *Route {
// 	var (
// 		rt = &Route{parts: make([]*routePart, 0, 1)}
// 	)
// 	rt.AddHost(service.LoadBalancerIP)
// 	return rt
// }
//
// func (r *Route) AddHost(host string) error {
// 	part := &routePart{kind: "host", value: host}
// 	return r.add(part, host)
// }


//all need to do here

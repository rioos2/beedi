package loadbalancer

import (
	"fmt"
	clientv1 "k8s.io/api/core/v1"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/loadbalancer/vulcand"
)


func getLBProvider(provider string, ip string) (LoadBalancer, error) {
	switch provider {
	default:
		return nil, fmt.Errorf("Unknown LB type")
	case string(clientv1.ServiceProviderVulcand):
		return vulcand.New(ip)
	}
	return nil, fmt.Errorf("Unknown LB type")
}

func HandleLoadBalancer(provider string, service *clientv1.Service) error {
	switch service.Status.Phase {
	case clientv1.loadbalace_status.lbstatus_ready:// when ready need update frontend
     lb, err := getLBProvider(provider, service.Spec.LoadBalancerIP)
					if err != nil {
						return err
					}
					genreatedResource := ResourceGenFrontEnd(service)
					obj := lb.NewFrontend(genreatedResource)// Here need to called engine and call frontend
					//check err case
					//update service status
	case clientv1.ServiceNeedtoupdate:
     //call when backend needtoupdatebackend
     //check err case
	default:
		glog.Infof("Service type is empty")
		return nil
	}
	return nil
}


func ResourceGenFrontEnd(service *clientv1.Service) *Resource {
	websocket := false
serverList := newServerList(service)
	return &Resource{
		Route:       NewRoute(service),
		servers:     serverList,
		websocket:   websocket,
	}
}

func NewRoute(service *clientv1.Service) *Route {
	var (
		rt = &Route{parts: make([]*routePart, 0, 1)}
	)
	rt.AddHost(service.LoadBalancerIP)
	return rt
}


func (r *Route) AddHost(host string) error {
	part := &routePart{kind: "host", value: host}
	return r.add(part, host)
}

func newServerList(service *clientv1.Service) *ServerList {
		servers = make([]*Server, 0, 1)
	server := &Server{
		id:        id,
		scheme:    scheme,
		ip:        ip,
		port:      port,
		websocket: (scheme == "ws" || scheme == "wss"),
	}
	servers = append(servers, server)
	return servers
}

package loadbalancer

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/loadbalancer/vulcand"
	clientv1 "k8s.io/api/core/v1"
)

type LoadBalancerClaimer interface {
	Claim()
}

type LoadBalancerClaimer struct {
	service Service
	lb      LoadBalancer
}

//Used to claim a loadbalancer frontend or backend.
func NewLoadBalancerClaim(provider string, service *clientv1.Service) *LoadBalancerClaim {
	return &LoadBalancerClaim{
		lb:      LoadProvider(provider, service.Spec.LoadBalancerIP),
		service: service,
	}
}

func Claim() error {
	return nil
}

func backEnd() {
	switch service.Status.Phase {
	case clientv1.loadbalace_status.lbstatus_ready: // when ready need update frontend
		genreatedResource := ResourceGenFrontEnd(service)
		obj := lb.NewFrontend(genreatedResource) // Here need to called engine and call frontend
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

func ConvertServiceToResource(service *clientv1.Service) *Resource {
	websocket := false
	serverList := newServerList(service)
	return &Resource{
		Route:     NewRoute(service),
		servers:   serverList,
		websocket: websocket,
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

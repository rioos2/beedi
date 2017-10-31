// Copyright (c) 2017 RioCorp Inc.
/*
Utilities, load loadbalancer provider, and converts a resource from Service to Resource
*/

package loadbalancer

import (
	corev1 "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/vulcand"
	"k8s.io/apimachinery/pkg/util/uuid"
)

func LoadProvider(string provider, string loadBalancerIP) (*LoadBalancer, err) {
	switch provider {
	default:
		return nil, fmt.Errorf("Un supported load balancer [%s], try vulcand", provider)
	case string(clientv1.ServiceProviderVulcand):
		return vulcand.New(loadBalancerIP)
	}
	return nil, fmt.Errorf("Un supported load balancer [%s], try vulcand", provider)
}

//Converts a servicecontext to a loadbalancer Resource
func ConvertServiceToResource(string loadbalancerIP, endpoints map[string]InitFunc) *Resource {
	rt = &Route{parts: make([]*routePart, 0, 1)}
	rt.Add(&routePart{kind: "host", value: loadbalancerIP})

	servers = make([]*Server, 0, 1)

	for i, endpoint := range endpoints {
		server := &EndPointServer{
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

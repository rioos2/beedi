// Copyright (c) 2017 RioCorp Inc.
/*
Utilities, load loadbalancer provider, and converts a resource from Service to Resource
*/

package loadbalancer

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
	rioos "gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/rioos"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/vulcand"
	"golang.org/x/net/context"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
)

func LoadProvider(provider string, loadBalancerIP string) (providers.LoadBalancer, error) {
	switch provider {
	default:
		return nil, fmt.Errorf("Un supported load balancer [%s], try vulcand", provider)
	case string(clientv1.ServiceProviderVulcand):
		ctx, _ := context.WithCancel(context.Background())
		return vulcand.New(loadBalancerIP, nil, ctx)
	}
	return nil, fmt.Errorf("Un supported load balancer [%s], try vulcand", provider)
}

//Converts a servicecontext to a loadbalancer Resource
func ConvertServiceToResource(loadbalancerIP string) *rioos.Resource {
	r := rioos.NewRioResource(loadbalancerIP)
	return r
}

//Converts a servicecontext to a loadbalancer Resource
func rioServer(scheme string, ip string, port int) *rioos.Server {
	return rioos.NewRioServer(scheme,ip,port)
}

func ConvertServerListToResource(loadbalancerIP string, serverlist rioos.ServerList) *rioos.Resource {
 return rioos.NewRioResourceWithServers(loadbalancerIP, serverlist)
}

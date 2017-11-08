// Copyright (c) 2017 RioCorp Inc.

//
//Utilities: load loadbalancer that loadsprovider, and converts a resource from Service to Resource

package loadbalancer

import (
	"fmt"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
	rioos "gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/rioos"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/vulcand"
	"golang.org/x/net/context"
)

type ServiceConditionPairs struct {
	Current clientv1.ServiceCondition
	ToUpdate clientv1.ServiceCondition
}

//Loads the default vulcand provider.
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

//Converts a rioos.ServerList, and a frontend ip to a resource. This is used to upsert servers in the backend claim.
func ConvertServerListToResource(loadbalancerIP string, serverlist rioos.ServerList) *rioos.Resource {
	return rioos.NewRioResourceWithServers(loadbalancerIP, serverlist)
}

//Creates a rioos.Server using a scheme, ip and port. This server will be upserted.
func rioServer(scheme string, ip string, port int) *rioos.Server {
	return rioos.NewRioServer(scheme, ip, port)
}

// Copyright (c) 2017 RioCorp Inc.
/*
Utilities, load loadbalancer provider, and converts a resource from Service to Resource
*/

package loadbalancer

import (
	"fmt"
	clientv1 "k8s.io/api/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/vulcand"
	rioos "gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers/rioos"
	"gitlab.com/rioos/beedi/pkg/controller/service/loadbalancer/providers"
	"golang.org/x/net/context"
	// "k8s.io/apimachinery/pkg/util/uuid"
)

func LoadProvider(provider string,loadBalancerIP string) (providers.LoadBalancer, error) {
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
	rt := rioos.NewRioRoute(loadbalancerIP)
	return &rioos.Resource{
		Route:     rt,
	}
}

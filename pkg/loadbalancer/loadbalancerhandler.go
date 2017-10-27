package loadbalancer

import (
	"fmt"
	clientv1 "k8s.io/api/core/v1"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/loadbalancer/vulcand"
)

func HandleLoadBalancer(provider string, service *clientv1.Service) error {
	switch service.Status.Phase {
	case clientv1.ServiceFrontendcreated:
     lb, err := getLBProvider(provider, service.Spec.LoadBalancerIP)
					if err != nil {
						return err
					}
					a := lb.Create()
					glog.Infof("Service type is empty %v",a)
	case clientv1.ServiceLbupdated:
	case clientv1.ServiceNeedtoupdate:
	default:
		glog.Infof("Service type is empty")
		return nil
	}
	return nil
}

func getLBProvider(provider string, ip string) (LoadBalancer, error) {
	switch provider {
	default:
		return nil, fmt.Errorf("Unknown LB type")
	case string(clientv1.ServiceProviderVulcand):
		return vulcand.New(ip)
	}
	return nil, fmt.Errorf("Unknown LB type")
}


// func getLoadBalanceDetails(s *options.CMServer) (loadbalancer.LoadBalancer,error) {
// 	switch s.LoadBalanceProvider {
// 	case "vulcand":
// 		return vulcand.New(s.LoadBalanceProviderServer)
// 	default:
// 		return nil, fmt.Errorf("Unknown LB type")
// 	}
// }

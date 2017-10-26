package loadbalancer

import (
	clientv1 "k8s.io/api/core/v1"
	"github.com/golang/glog"
)

func HandleLoadBalancer(service *clientv1.Service, lbobject LoadBalancer) error {
	switch service.Status.Phase {
	case clientv1.ServiceFrontendcreated:
    lbobject.Create()
	case clientv1.ServiceLbupdated:
	case clientv1.ServiceNeedtoupdate:
	default:
		glog.Infof("Service type is empty")
		return nil
	}
	return nil
}

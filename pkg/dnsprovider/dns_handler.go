package dnsprovider

// import (
// 	"github.com/golang/glog"
// 	clientv1 "k8s.io/api/core/v1"
// )
//
// func HandleExternalName(service *clientv1.Service, dnsobject Externalname) error {
// 	switch service.Status.Phase {
// 	case clientv1.ServiceExternalInitialized:
// 		// assembly dns create
// 		//Update service  status is created
// 	case clientv1.ServiceExternalNameUpdated:
// 		//	check service loadbalancer ip
// 		//	status ready
// 	case clientv1.ServiceExternalNameRemoved:
//
// 	default:
// 		glog.Infof("Service type is empty")
// 		return nil
// 	}
// 	return nil
// }

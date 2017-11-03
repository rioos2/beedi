package loadbalancer

import (
	"github.com/golang/glog"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

type frontend struct {
	ch *claimHandler
}

//Used to claim a loadbalancer frontend or backend.
func NewFrontEnd(claim_handler *claimHandler) LoadbalancerClaimr {
	return &frontend{
		ch: claim_handler,
	}
}

func (b *frontend) ExecClaim() (bool, error) {

	for _, condition := range b.ch.service.Status.Conditions {
		//Use conditions from service conditions data
		switch {
		case condition.ConditionType == clientv1.ServiceFrontEndReady:
			resource := ConvertServiceToResource(b.ch.service.Spec.LoadBalancerIP)
			//update Backend process
			backEnd, err := b.ch.lb.NewBackend(resource)
			if err != nil {
				return false, err
			}
			if err = b.ch.lb.UpsertBackend(backEnd); err != nil {
				return false, err
			}
			//Update frontend process
		 frontEnd, ferr := b.ch.lb.NewFrontend(resource)
			if ferr != nil {
				return false, ferr
			}
			if err = b.ch.lb.UpsertFrontend(frontEnd); err != nil {
				return false, err
			}
			// backendId := map[string]string{"backendId": backEnd.GetID()}
						// b.ch.service.Spec.Selector = append(b.ch.service.Spec.Selector, backendId)
					  // b.ch.clientset.CoreV1().Services().Update(b.ch.service)

						return true, nil
		default:
			glog.Infof("Skip frontend attach claim")
			return false, nil
		}
	}
	return false, nil
}

//send the next status
func (b *frontend) PostExecClaim() clientv1.ServiceConditionType {
	return clientv1.ServiceFrontEndCreated
}

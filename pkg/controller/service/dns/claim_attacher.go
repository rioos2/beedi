/* Copyright (c) 2018 Rio Advancement Inc. */

package dns

import (
	"fmt"
	"gitlab.com/rioos/beedi/pkg/api/service"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	"github.com/golang/glog"
	"encoding/json"
	"reflect"
)

type InitClaimFunc func(c *claimHandler) DNSClaimr

type DNSClaimr interface {
	ExecClaim() (bool, error)
	PostExecClaim() service.ServiceConditionPairs
}

type ClaimAttacher interface {
	Attach() error
}

type claimHandler struct {
	clientset clientset.Interface
	service   *corev1.Service
	zonesMap  ZonesMap
}

//Used to Register Dns Provider.
func NewClaimAttacher(clientset clientset.Interface, provider, endpoint, apikey string, service *corev1.Service) (ClaimAttacher, error) {
	if zm, err := createZonesMap(provider, endpoint, apikey, service.Spec.Names); err == nil {
		return &claimHandler{
			clientset: clientset,
			service:   service,
			zonesMap:  zm,
		}, err
	} else {
		return nil, err
	}

}

func (c *claimHandler) Attach() error {
	for _, runclaim := range newClaimInitializers() {
		cl := runclaim(c)

		glog.V(4).Info("*****claim handler*******")
		glog.V(4).Info(reflect.TypeOf(cl))
		b , _ := json.Marshal(cl)
		glog.V(4).Info(string(b))
		glog.V(4).Info("*****claim handler*******")
		ok, err := cl.ExecClaim()
		if err != nil {
			return err
		}
		if ok {
			c.setStatus(cl.PostExecClaim())
		}
	}
	return nil
}

//update the status.
func (c *claimHandler) setStatus(status service.ServiceConditionPairs) error {
	newCondition := &status.ToUpdate
	oldCondition := &status.Current

	done := service.UpdateServiceCondition(&c.service.Status, oldCondition) && service.UpdateServiceCondition(&c.service.Status, newCondition)

	if done {
		_, err := c.clientset.CoreV1().Services().Update(c.service)
		if err != nil {
			return fmt.Errorf("Service not updated, err:%v", err)
		}
	}
	return nil
}

// create a zones to provider map
func createZonesMap(provider, endpoint, apikey string, fqdns map[string]string) (ZonesMap, error) {
	zm, err := NewZoneMapper(
		&ZoneAccess{
			name:     provider,
			endpoint: endpoint,
			apikey:   apikey}, fqdns)

	if err != nil {
		return nil, err
	}

	return zm.Mapped()
}

// newClaimInitializers is a public map of named dns claim groups
func newClaimInitializers() map[string]InitClaimFunc {
	claims := map[string]InitClaimFunc{}
	claims["associater"] = loadClaimForAssociater
	return claims
}

// To call associaterclaim
func loadClaimForAssociater(c *claimHandler) DNSClaimr {
	return NewAssociaterClaim(c)
}

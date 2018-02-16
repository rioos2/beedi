// Copyright (c) 2018 Rio Advancement Inc.

package service

import (
	"fmt"
	"strconv"
	"strings"

	"gitlab.com/rioos/beedi/pkg/api"
	clientv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	netsets "gitlab.com/rioos/beedi/pkg/util/net/sets"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"

	"github.com/golang/glog"
)

const (
	defaultLoadBalancerSourceRanges = "0.0.0.0/0"
)

// Used to update current and updated status
type ServiceConditionPairs struct {
	Current  clientv1.ServiceCondition
	ToUpdate clientv1.ServiceCondition
}

// IsAllowAll checks whether the netsets.IPNet allows traffic from 0.0.0.0/0
func IsAllowAll(ipnets netsets.IPNet) bool {
	for _, s := range ipnets.StringSlice() {
		if s == "0.0.0.0/0" {
			return true
		}
	}
	return false
}

// GetLoadBalancerSourceRanges first try to parse and verify LoadBalancerSourceRanges field from a service.
// If the field is not specified, turn to parse and verify the AnnotationLoadBalancerSourceRangesKey annotation from a service,
// extracting the source ranges to allow, and if not present returns a default (allow-all) value.
func GetLoadBalancerSourceRanges(service *api.Service) (netsets.IPNet, error) {
	var ipnets netsets.IPNet
	var err error
	// if SourceRange field is specified, ignore sourceRange annotation
	if len(service.Spec.LoadBalancerSourceRanges) > 0 {
		specs := service.Spec.LoadBalancerSourceRanges
		ipnets, err = netsets.ParseIPNets(specs...)

		if err != nil {
			return nil, fmt.Errorf("service.Spec.LoadBalancerSourceRanges: %v is not valid. Expecting a list of IP ranges. For example, 10.0.0.0/24. Error msg: %v", specs, err)
		}
	} else {
		val := service.Annotations[api.AnnotationLoadBalancerSourceRangesKey]
		val = strings.TrimSpace(val)
		if val == "" {
			val = defaultLoadBalancerSourceRanges
		}
		specs := strings.Split(val, ",")
		ipnets, err = netsets.ParseIPNets(specs...)
		if err != nil {
			return nil, fmt.Errorf("%s: %s is not valid. Expecting a comma-separated list of source IP ranges. For example, 10.0.0.0/24,192.168.2.0/24", api.AnnotationLoadBalancerSourceRangesKey, val)
		}
	}
	return ipnets, nil
}

// RequestsOnlyLocalTraffic checks if service requests OnlyLocal traffic.
func RequestsOnlyLocalTraffic(service *api.Service) bool {
	if service.Spec.Type != api.ServiceTypeLoadBalancer &&
		service.Spec.Type != api.ServiceTypeNodePort {
		return false
	}

	// First check the beta annotation and then the first class field. This is so that
	// existing Services continue to work till the user decides to transition to the
	// first class field.
	if l, ok := service.Annotations[api.BetaAnnotationExternalTraffic]; ok {
		switch l {
		case api.AnnotationValueExternalTrafficLocal:
			return true
		case api.AnnotationValueExternalTrafficGlobal:
			return false
		default:
			glog.Errorf("Invalid value for annotation %v: %v", api.BetaAnnotationExternalTraffic, l)
			return false
		}
	}
	return service.Spec.ExternalTrafficPolicy == api.ServiceExternalTrafficPolicyTypeLocal
}

// NeedsHealthCheck Check if service needs health check.
func NeedsHealthCheck(service *api.Service) bool {
	if service.Spec.Type != api.ServiceTypeLoadBalancer {
		return false
	}
	return RequestsOnlyLocalTraffic(service)
}

// GetServiceHealthCheckNodePort Return health check node port for service, if one exists
func GetServiceHealthCheckNodePort(service *api.Service) int32 {
	// First check the beta annotation and then the first class field. This is so that
	// existing Services continue to work till the user decides to transition to the
	// first class field.
	if l, ok := service.Annotations[api.BetaAnnotationHealthCheckNodePort]; ok {
		p, err := strconv.Atoi(l)
		if err != nil {
			glog.Errorf("Failed to parse annotation %v: %v", api.BetaAnnotationHealthCheckNodePort, err)
			return 0
		}
		return int32(p)
	}
	return service.Spec.HealthCheckNodePort
}

// ClearExternalTrafficPolicy resets the ExternalTrafficPolicy field.
func ClearExternalTrafficPolicy(service *api.Service) {
	// First check the beta annotation and then the first class field. This is so that
	// existing Services continue to work till the user decides to transition to the
	// first class field.
	if _, ok := service.Annotations[api.BetaAnnotationExternalTraffic]; ok {
		delete(service.Annotations, api.BetaAnnotationExternalTraffic)
		return
	}
	service.Spec.ExternalTrafficPolicy = api.ServiceExternalTrafficPolicyType("")
}

// SetServiceHealthCheckNodePort sets the given health check node port on service.
// It does not check whether this service needs healthCheckNodePort.
func SetServiceHealthCheckNodePort(service *api.Service, hcNodePort int32) {
	// First check the beta annotation and then the first class field. This is so that
	// existing Services continue to work till the user decides to transition to the
	// first class field.
	if _, ok := service.Annotations[api.BetaAnnotationExternalTraffic]; ok {
		if hcNodePort == 0 {
			delete(service.Annotations, api.BetaAnnotationHealthCheckNodePort)
		} else {
			service.Annotations[api.BetaAnnotationHealthCheckNodePort] = fmt.Sprintf("%d", hcNodePort)
		}
		return
	}
	service.Spec.HealthCheckNodePort = hcNodePort
}

func IsFrontEndAvailable(service *clientv1.Service) bool {
	if !IsServiceReady(service) {
		return false
	}

	return false
}

func IsServiceReady(service *clientv1.Service) bool {
	return IsServiceReadyConditionTrue(service.Status)
}

func IsServiceReadyConditionTrue(status clientv1.ServiceStatus) bool {
	condition := GetServiceReadyCondition(status)
	return condition != nil && condition.Status == clientv1.ConditionTrue
}

func GetServiceReadyCondition(status clientv1.ServiceStatus) *clientv1.ServiceCondition {
	_, condition := GetServiceCondition(&status, clientv1.ServiceFrontEndReady)
	return condition
}

func GetServiceCondition(status *clientv1.ServiceStatus, conditionType clientv1.ServiceConditionType) (int, *clientv1.ServiceCondition) {
	if status == nil {
		return -1, nil
	}
	for i := range status.Conditions {
		if status.Conditions[i].ConditionType == conditionType {
			return i, &status.Conditions[i]
		}
	}
	return -1, nil
}

func UpdateServiceCondition(status *clientv1.ServiceStatus, condition *clientv1.ServiceCondition) bool {
	condition.LastTransitionTime = metav1.Now().String()

	conditionIndex, oldCondition := GetServiceCondition(status, condition.ConditionType)

	if oldCondition == nil {
		// We are adding new service condition.
		status.Conditions = append(status.Conditions, *condition)
		return true
	}
	// We are updating an existing condition, so we need to check if it has changed.
	if condition.Status == oldCondition.Status {
		condition.LastTransitionTime = oldCondition.LastTransitionTime
	}

	isEqual := condition.Status == oldCondition.Status &&
		condition.Reason == oldCondition.Reason &&
		condition.Message == oldCondition.Message &&
		condition.LastProbeTime == oldCondition.LastProbeTime &&
		condition.LastTransitionTime == oldCondition.LastTransitionTime

	status.Conditions[conditionIndex] = *condition
	// Return true if one of the fields have changed.
	return !isEqual
}

func RemoveServiceCondition(status *clientv1.ServiceStatus, condition *clientv1.ServiceCondition) bool {
	if status == nil {
		glog.Errorf("Service status is empty %v", status)
		return false
	}

	for i := range status.Conditions {
		if status.Conditions[i].ConditionType != condition.ConditionType {
			status.Conditions = append(status.Conditions[:0])
			return true
		}
	}
	return false
}

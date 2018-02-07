// Copyright (c) 2018 Rio Advancement Inc.

package oned

//
// import "github.com/prometheus/client_golang/prometheus"
//
// const (
// 	OpenstackSubsystem         = "openstack"
// 	OpenstackOperationKey      = "cloudprovider_openstack_api_request_duration_seconds"
// 	OpenstackOperationErrorKey = "cloudprovider_openstack_api_request_errors"
// )
//
// var (
// 	OpenstackOperationsLatency = prometheus.NewHistogramVec(
// 		prometheus.HistogramOpts{
// 			Subsystem: OpenstackSubsystem,
// 			Name:      OpenstackOperationKey,
// 			Help:      "Latency of openstack api call",
// 		},
// 		[]string{"request"},
// 	)
//
// 	OpenstackApiRequestErrors = prometheus.NewCounterVec(
// 		prometheus.CounterOpts{
// 			Subsystem: OpenstackSubsystem,
// 			Name:      OpenstackOperationErrorKey,
// 			Help:      "Cumulative number of openstack Api call errors",
// 		},
// 		[]string{"request"},
// 	)
// )
//
// func RegisterMetrics() {
// 	prometheus.MustRegister(OpenstackOperationsLatency)
// 	prometheus.MustRegister(OpenstackApiRequestErrors)
// }

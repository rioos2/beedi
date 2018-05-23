/*Copyright (c) 2018 Rio Advancement Inc.*/

package docker

/*
import (
	"github.com/prometheus/client_golang/prometheus"
	"github.com/stretchr/testify/assert"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/metrics"
	"net"
	"net/http"
	"testing"
	"time"
)

func TestRecordOperation(t *testing.T) {
	prometheus.MustRegister(metrics.RuntimeOperations)
	prometheus.MustRegister(metrics.RuntimeOperationsLatency)
	prometheus.MustRegister(metrics.RuntimeOperationsErrors)

	temporalServer := "127.0.0.1:1234"
	l, err := net.Listen("tcp", temporalServer)
	assert.NoError(t, err)
	defer l.Close()

	prometheusUrl := "http://" + temporalServer + "/metrics"
	mux := http.NewServeMux()
	mux.Handle("/metrics", prometheus.Handler())
	server := &http.Server{
		Addr:    temporalServer,
		Handler: mux,
	}
	go func() {
		server.Serve(l)
	}()

	recordOperation("create_container", time.Now())
	runtimeOperationsCounterExpected := "nodelet_runtime_operations{operation_type=\"create_container\"} 1"
	runtimeOperationsLatencyExpected := "nodelet_runtime_operations_latency_microseconds_count{operation_type=\"create_container\"} 1"

	assert.HTTPBodyContains(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r)
	}), "GET", prometheusUrl, nil, runtimeOperationsCounterExpected)

	assert.HTTPBodyContains(t, http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mux.ServeHTTP(w, r)
	}), "GET", prometheusUrl, nil, runtimeOperationsLatencyExpected)
}
*/

// Copyright (c) 2018 Rio Advancement Inc.

package chaosclient

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
)

type TestLogChaos struct {
	*testing.T
}

func (t TestLogChaos) OnChaos(req *http.Request, c Chaos) {
	t.Logf("CHAOS: chaotic behavior for %s %s: %v", req.Method, req.URL.String(), c)
}

func unwrapURLError(err error) error {
	if urlErr, ok := err.(*url.Error); ok && urlErr != nil {
		return urlErr.Err
	}
	return err
}

func TestChaos(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	client := http.Client{
		Transport: NewChaosRoundTripper(http.DefaultTransport, TestLogChaos{t}, ErrSimulatedConnectionResetByPeer),
	}
	resp, err := client.Get(server.URL)
	if unwrapURLError(err) != ErrSimulatedConnectionResetByPeer.error {
		t.Fatalf("expected reset by peer: %v", err)
	}
	if resp != nil {
		t.Fatalf("expected no response object: %#v", resp)
	}
}

func TestPartialChaos(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()
	seed := NewSeed(1)
	client := http.Client{
		Transport: NewChaosRoundTripper(
			http.DefaultTransport, TestLogChaos{t},
			seed.P(0.5, ErrSimulatedConnectionResetByPeer),
		),
	}
	success, fail := 0, 0
	for {
		_, err := client.Get(server.URL)
		if err != nil {
			fail++
		} else {
			success++
		}
		if success > 1 && fail > 1 {
			break
		}
	}
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package nodelet

/*
import (
	"testing"
)

func TestNetworkHostGetsPodNotFound(t *testing.T) {
	testNodelet := newTestNodelet(t, true)
	defer testNodelet.Cleanup()
	nh := networkHost{testNodelet.nodelet}

	actualPod, _ := nh.GetAssemblyByName("", "")
	if actualPod != nil {
		t.Fatalf("Was expected nil, received %v instead", actualPod)
	}
}

func TestNetworkHostGetsRioClient(t *testing.T) {
	testNodelet := newTestNodelet(t, true)
	defer testNodelet.Cleanup()
	nh := networkHost{testNodelet.nodelet}

	if nh.GetAranClient() != testNodelet.fakeRioClient {
		t.Fatalf("NetworkHost client does not match testNodelet's client")
	}
}

func TestNetworkHostGetsRuntime(t *testing.T) {
	testNodelet := newTestNodelet(t, true)
	defer testNodelet.Cleanup()
	nh := networkHost{testNodelet.nodelet}

	if nh.GetRuntime() != testNodelet.fakeRuntime {
		t.Fatalf("NetworkHost runtime does not match testNodelet's runtime")
	}
}

func TestNetworkHostSupportsLegacyFeatures(t *testing.T) {
	testNodelet := newTestNodelet(t, true)
	defer testNodelet.Cleanup()
	nh := networkHost{testNodelet.nodelet}

	if nh.SupportsLegacyFeatures() == false {
		t.Fatalf("SupportsLegacyFeatures should not be false")
	}
}

func TestNoOpHostGetsName(t *testing.T) {
	nh := NoOpLegacyHost{}
	pod, err := nh.GetAssemblyByName("", "")
	if pod != nil && err != true {
		t.Fatalf("noOpLegacyHost getpodbyname expected to be nil and true")
	}
}

func TestNoOpHostGetsRioClient(t *testing.T) {
	nh := NoOpLegacyHost{}
	if nh.GetAranClient() != nil {
		t.Fatalf("noOpLegacyHost client expected to be nil")
	}
}

func TestNoOpHostGetsRuntime(t *testing.T) {
	nh := NoOpLegacyHost{}
	if nh.GetRuntime() != nil {
		t.Fatalf("noOpLegacyHost runtime expected to be nil")
	}
}

func TestNoOpHostSupportsLegacyFeatures(t *testing.T) {
	nh := NoOpLegacyHost{}
	if nh.SupportsLegacyFeatures() != false {
		t.Fatalf("noOpLegacyHost legacy features expected to be false")
	}
}
*/

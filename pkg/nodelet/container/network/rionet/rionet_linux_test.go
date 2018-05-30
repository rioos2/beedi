// Copyright (c) 2018 Rio Advancement Inc.

package rionet

/*
import (
	"fmt"
	"net"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"testing"

	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network/cni/testing"
	hostporttest "gitlab.com/rioos/beedi/pkg/nodelet/container/network/hostport/testing"
	nettest "gitlab.com/rioos/beedi/pkg/nodelet/container/network/testing"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/util/bandwidth"
	"gitlab.com/rioos/beedi/pkg/util/exec"
	ipttest "gitlab.com/rioos/beedi/pkg/util/iptables/testing"
	sysctltest "gitlab.com/rioos/beedi/pkg/util/sysctl/testing"
)

// test it fulfills the NetworkPlugin interface
var _ network.NetworkPlugin = &rionetNetworkPlugin{}

func newFakeRionetPlugin(initMap map[riocontainer.ContainerID]string, execer exec.Interface, host network.Host) *rionetNetworkPlugin {
	return &rionetNetworkPlugin{
		podIPs: initMap,
		execer: execer,
		mtu:    1460,
		host:   host,
	}
}

func TestGetPodNetworkStatus(t *testing.T) {
	podIPMap := make(map[riocontainer.ContainerID]string)
	podIPMap[riocontainer.ContainerID{ID: "1"}] = "10.245.0.2"
	podIPMap[riocontainer.ContainerID{ID: "2"}] = "10.245.0.3"

	testCases := []struct {
		id          string
		expectError bool
		expectIP    string
	}{
		//in podCIDR map
		{
			"1",
			false,
			"10.245.0.2",
		},
		{
			"2",
			false,
			"10.245.0.3",
		},
		//not in podCIDR map
		{
			"3",
			true,
			"",
		},
		//TODO: add test cases for retrieving ip inside container network namespace
	}

	fakeCmds := make([]exec.FakeCommandAction, 0)
	for _, t := range testCases {
		// the fake commands return the IP from the given index, or an error
		fCmd := exec.FakeCmd{
			CombinedOutputScript: []exec.FakeCombinedOutputAction{
				func() ([]byte, error) {
					ip, ok := podIPMap[riocontainer.ContainerID{ID: t.id}]
					if !ok {
						return nil, fmt.Errorf("Pod IP %q not found", t.id)
					}
					return []byte(ip), nil
				},
			},
		}
		fakeCmds = append(fakeCmds, func(cmd string, args ...string) exec.Cmd {
			return exec.InitFakeCmd(&fCmd, cmd, args...)
		})
	}
	fexec := exec.FakeExec{
		CommandScript: fakeCmds,
		LookPathFunc: func(file string) (string, error) {
			return fmt.Sprintf("/fake-bin/%s", file), nil
		},
	}

	fhost := nettest.NewFakeHost(nil)
	fakeRionet := newFakeRionetPlugin(podIPMap, &fexec, fhost)

	for i, tc := range testCases {
		out, err := fakeRionet.GetPodNetworkStatus("", "", riocontainer.ContainerID{ID: tc.id})
		if tc.expectError {
			if err == nil {
				t.Errorf("Test case %d expects error but got none", i)
			}
			continue
		} else {
			if err != nil {
				t.Errorf("Test case %d expects error but got error: %v", i, err)
			}
		}
		if tc.expectIP != out.IP.String() {
			t.Errorf("Test case %d expects ip %s but got %s", i, tc.expectIP, out.IP.String())
		}
	}
}

// TestTeardownCallsShaper tests that a `TearDown` call does call
// `shaper.Reset`
func TestTeardownCallsShaper(t *testing.T) {
	fexec := &exec.FakeExec{
		CommandScript: []exec.FakeCommandAction{},
		LookPathFunc: func(file string) (string, error) {
			return fmt.Sprintf("/fake-bin/%s", file), nil
		},
	}
	fhost := nettest.NewFakeHost(nil)
	fshaper := &bandwidth.FakeShaper{}
	mockcni := &mock_cni.MockCNI{}
	rionet := newFakeRionetPlugin(map[riocontainer.ContainerID]string{}, fexec, fhost)
	rionet.cniConfig = mockcni
	rionet.iptables = ipttest.NewFake()
	rionet.bandwidthShaper = fshaper
	rionet.hostportSyncer = hostporttest.NewFakeHostportSyncer()

	mockcni.On("DelNetwork", mock.AnythingOfType("*libcni.NetworkConfig"), mock.AnythingOfType("*libcni.RuntimeConf")).Return(nil)

	details := make(map[string]interface{})
	details[network.NET_PLUGIN_EVENT_POD_CIDR_CHANGE_DETAIL_CIDR] = "10.0.0.1/24"
	rionet.Event(network.NET_PLUGIN_EVENT_POD_CIDR_CHANGE, details)

	existingContainerID := riocontainer.BuildContainerID("docker", "123")
	rionet.podIPs[existingContainerID] = "10.0.0.1"

	if err := rionet.TearDownPod("namespace", "name", existingContainerID); err != nil {
		t.Fatalf("Unexpected error in TearDownPod: %v", err)
	}
	assert.Equal(t, []string{"10.0.0.1/32"}, fshaper.ResetCIDRs, "shaper.Reset should have been called")

	mockcni.AssertExpectations(t)
}

// TestInit tests that a `Init` call with an MTU sets the MTU
func TestInit_MTU(t *testing.T) {
	var fakeCmds []exec.FakeCommandAction
	{
		// modprobe br-netfilter
		fCmd := exec.FakeCmd{
			CombinedOutputScript: []exec.FakeCombinedOutputAction{
				func() ([]byte, error) {
					return make([]byte, 0), nil
				},
			},
		}
		fakeCmds = append(fakeCmds, func(cmd string, args ...string) exec.Cmd {
			return exec.InitFakeCmd(&fCmd, cmd, args...)
		})
	}

	fexec := &exec.FakeExec{
		CommandScript: fakeCmds,
		LookPathFunc: func(file string) (string, error) {
			return fmt.Sprintf("/fake-bin/%s", file), nil
		},
	}

	fhost := nettest.NewFakeHost(nil)
	rionet := newFakeRionetPlugin(map[riocontainer.ContainerID]string{}, fexec, fhost)
	rionet.iptables = ipttest.NewFake()

	sysctl := sysctltest.NewFake()
	sysctl.Settings["net/bridge/bridge-nf-call-iptables"] = 0
	rionet.sysctl = sysctl

	if err := rionet.Init(nettest.NewFakeHost(nil), componentconfig.HairpinNone, "10.0.0.0/8", 1234); err != nil {
		t.Fatalf("Unexpected error in Init: %v", err)
	}
	assert.Equal(t, 1234, rionet.mtu, "rionet.mtu should have been set")
	assert.Equal(t, 1, sysctl.Settings["net/bridge/bridge-nf-call-iptables"], "net/bridge/bridge-nf-call-iptables sysctl should have been set")
}

func TestGenerateMacAddress(t *testing.T) {
	testCases := []struct {
		ip          net.IP
		expectedMAC string
	}{
		{
			ip:          net.ParseIP("10.0.0.2"),
			expectedMAC: privateMACPrefix + ":0a:00:00:02",
		},
		{
			ip:          net.ParseIP("10.250.0.244"),
			expectedMAC: privateMACPrefix + ":0a:fa:00:f4",
		},
		{
			ip:          net.ParseIP("172.17.0.2"),
			expectedMAC: privateMACPrefix + ":ac:11:00:02",
		},
	}

	for _, tc := range testCases {
		mac, err := generateHardwareAddr(tc.ip)
		if err != nil {
			t.Errorf("Did not expect error: %v", err)
		}
		if mac.String() != tc.expectedMAC {
			t.Errorf("generated mac: %q, expecting: %q", mac.String(), tc.expectedMAC)
		}
	}
}

// TestInvocationWithoutRuntime invokes the plugin without a runtime.
// This is how rionet is invoked from the cri.
func TestTearDownWithoutRuntime(t *testing.T) {
	testCases := []struct {
		podCIDR         string
		ip              string
		expectedGateway string
	}{
		{
			podCIDR:         "10.0.0.1/24",
			ip:              "10.0.0.1",
			expectedGateway: "10.0.0.1",
		},
		{
			podCIDR:         "2001:beef::1/48",
			ip:              "2001:beef::1",
			expectedGateway: "2001:beef::1",
		},
	}
	for _, tc := range testCases {
		fhost := nettest.NewFakeHost(nil)
		fhost.Legacy = false
		fhost.Runtime = nil
		mockcni := &mock_cni.MockCNI{}

		fexec := &exec.FakeExec{
			CommandScript: []exec.FakeCommandAction{},
			LookPathFunc: func(file string) (string, error) {
				return fmt.Sprintf("/fake-bin/%s", file), nil
			},
		}

		rionet := newFakeRionetPlugin(map[riocontainer.ContainerID]string{}, fexec, fhost)
		rionet.cniConfig = mockcni
		rionet.iptables = ipttest.NewFake()

		details := make(map[string]interface{})
		details[network.NET_PLUGIN_EVENT_POD_CIDR_CHANGE_DETAIL_CIDR] = tc.podCIDR
		rionet.Event(network.NET_PLUGIN_EVENT_POD_CIDR_CHANGE, details)

		if rionet.gateway.String() != tc.expectedGateway {
			t.Errorf("generated gateway: %q, expecting: %q", rionet.gateway.String(), tc.expectedGateway)
		}
		if rionet.podCidr != tc.podCIDR {
			t.Errorf("generated podCidr: %q, expecting: %q", rionet.podCidr, tc.podCIDR)
		}
		existingContainerID := riocontainer.BuildContainerID("docker", "123")
		rionet.podIPs[existingContainerID] = tc.ip

		mockcni.On("DelNetwork", mock.AnythingOfType("*libcni.NetworkConfig"), mock.AnythingOfType("*libcni.RuntimeConf")).Return(nil)

		if err := rionet.TearDownPod("namespace", "name", existingContainerID); err != nil {
			t.Fatalf("Unexpected error in TearDownPod: %v", err)
		}
		// Assert that the CNI DelNetwork made it through and we didn't crash
		// without a runtime.
		mockcni.AssertExpectations(t)
	}
}

//TODO: add unit test for each implementation of network plugin interface
*/

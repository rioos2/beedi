/*
Copyright 2014 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package oned

import (
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	//"net/http"
	// "regexp"
	"strings"
	"time"

	// "github.com/megamsys/opennebula-go"
	"github.com/megamsys/opennebula-go/api"

	// "github.com/mitchellh/mapstructure"
	"gopkg.in/gcfg.v1"

	"github.com/golang/glog"
	// "k8s.io/api/core/v1"
	// "k8s.io/apimachinery/pkg/types"
	// netutil "k8s.io/apimachinery/pkg/util/net"
	// certutil "k8s.io/client-go/util/cert"
	// v1helper "gitlab.com/rioos/beedi/pkg/api/v1/helper"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"gitlab.com/rioos/beedi/pkg/controller"
)

const ProviderName = "openstack"

var ErrNotFound = errors.New("Failed to find object")
var ErrMultipleResults = errors.New("Multiple results where only one expected")
var ErrNoAddressFound = errors.New("No address found for host")

// encoding.TextUnmarshaler interface for time.Duration
type MyDuration struct {
	time.Duration
}

func (d *MyDuration) UnmarshalText(text []byte) error {
	res, err := time.ParseDuration(string(text))
	if err != nil {
		return err
	}
	d.Duration = res
	return nil
}

type LoadBalancer struct {
	network *api.Rpc
	compute *api.Rpc
	opts    LoadBalancerOpts
}

type LoadBalancerOpts struct {
	LBVersion            string     `gcfg:"lb-version"` // overrides autodetection. v1 or v2
	SubnetId             string     `gcfg:"subnet-id"`  // required
	FloatingNetworkId    string     `gcfg:"floating-network-id"`
	LBMethod             string     `gcfg:"lb-method"`
	CreateMonitor        bool       `gcfg:"create-monitor"`
	MonitorDelay         MyDuration `gcfg:"monitor-delay"`
	MonitorTimeout       MyDuration `gcfg:"monitor-timeout"`
	MonitorMaxRetries    uint       `gcfg:"monitor-max-retries"`
	ManageSecurityGroups bool       `gcfg:"manage-security-groups"`
	NodeSecurityGroupID  string     `gcfg:"node-security-group"`
}

type RouterOpts struct {
	RouterId string `gcfg:"router-id"` // required
}

type Opennebula struct {
	client          *api.Rpc
	region          string
	localInstanceID string
}

type Config struct {
	Global struct {
		AuthUrl    string `gcfg:"auth-url"`
		Username   string
		UserId     string `gcfg:"user-id"`
		Password   string
		TenantId   string `gcfg:"tenant-id"`
		TenantName string `gcfg:"tenant-name"`
		TrustId    string `gcfg:"trust-id"`
		DomainId   string `gcfg:"domain-id"`
		DomainName string `gcfg:"domain-name"`
		Region     string
		CAFile     string `gcfg:"ca-file"`
	}
	LoadBalancer LoadBalancerOpts
	Route        RouterOpts
}

func init() {
	// RegisterMetrics()

	cloudprovider.RegisterCloudProvider(ProviderName, func(config io.Reader) (cloudprovider.Interface, error) {
		cfg, err := readConfig(config)
		if err != nil {
			return nil, err
		}
		return newOpennebula(cfg)
	})
}

func readConfig(config io.Reader) (Config, error) {
	if config == nil {
		err := fmt.Errorf("no Opennebula cloud provider config file given")
		return Config{}, err
	}

	var cfg Config

	err := gcfg.ReadInto(&cfg, config)
	return cfg, err
}

// Tiny helper for conditional unwind logic
type Caller bool

func NewCaller() Caller   { return Caller(true) }
func (c *Caller) Disarm() { *c = false }

func (c *Caller) Call(f func()) {
	if *c {
		f()
	}
}

func readInstanceID() (string, error) {
	// Try to find instance ID on the local filesystem (created by cloud-init)
	const instanceIDFile = "/var/lib/cloud/data/instance-id"
	idBytes, err := ioutil.ReadFile(instanceIDFile)
	if err == nil {
		instanceID := string(idBytes)
		instanceID = strings.TrimSpace(instanceID)
		glog.V(3).Infof("Got instance id from %s: %s", instanceIDFile, instanceID)
		if instanceID != "" {
			return instanceID, nil
		}
		// Fall through to metadata server lookup
	}

	md, err := getMetadata()
	if err != nil {
		return "", err
	}

	return md.Uuid, nil
}

func newOpennebula(cfg Config) (*Opennebula, error) {
	os := Opennebula{}
	return &os, nil
}

// Initialize passes a Kubernetes clientBuilder interface to the cloud provider
func (on *Opennebula) Initialize(clientBuilder controller.ControllerClientBuilder) {}

// // mapNodeNameToServerName maps a k8s NodeName to an Opennebula Server Name
// // This is a simple string cast.
// func mapNodeNameToServerName(nodeName types.NodeName) string {
// 	return string(nodeName)
// }
//
// // mapServerToNodeName maps an Opennebula Server to a k8s NodeName
// func mapServerToNodeName(server *servers.Server) types.NodeName {
// 	// Node names are always lowercase, and (at least)
// 	// routecontroller does case-sensitive string comparisons
// 	// assuming this
// 	return types.NodeName(strings.ToLower(server.Name))
// }
//
// func foreachServer(client *api.Rpc, opts servers.ListOptsBuilder, handler func(*servers.Server) (bool, error)) error {
// 	pager := servers.List(client, opts)
//
// 	err := pager.EachPage(func(page pagination.Page) (bool, error) {
// 		s, err := servers.ExtractServers(page)
// 		if err != nil {
// 			return false, err
// 		}
// 		for _, server := range s {
// 			ok, err := handler(&server)
// 			if !ok || err != nil {
// 				return false, err
// 			}
// 		}
// 		return true, nil
// 	})
// 	return err
// }
//

// func getServerByName(client *api.Rpc, name types.NodeName) (*servers.Server, error) {
// 	opts := servers.ListOpts{
// 		Name:   fmt.Sprintf("^%s$", regexp.QuoteMeta(mapNodeNameToServerName(name))),
// 		Status: "ACTIVE",
// 	}
// 	pager := servers.List(client, opts)
//
// 	serverList := make([]servers.Server, 0, 1)
//
// 	err := pager.EachPage(func(page pagination.Page) (bool, error) {
// 		s, err := servers.ExtractServers(page)
// 		if err != nil {
// 			return false, err
// 		}
// 		serverList = append(serverList, s...)
// 		if len(serverList) > 1 {
// 			return false, ErrMultipleResults
// 		}
// 		return true, nil
// 	})
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	if len(serverList) == 0 {
// 		return nil, ErrNotFound
// 	}
//
// 	return &serverList[0], nil
// }
//
// func nodeAddresses(srv *servers.Server) ([]v1.NodeAddress, error) {
// 	addrs := []v1.NodeAddress{}
//
// 	type Address struct {
// 		IpType string `mapstructure:"OS-EXT-IPS:type"`
// 		Addr   string
// 	}
//
// 	var addresses map[string][]Address
// 	err := mapstructure.Decode(srv.Addresses, &addresses)
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	for network, addrList := range addresses {
// 		for _, props := range addrList {
// 			var addressType v1.NodeAddressType
// 			if props.IpType == "floating" || network == "public" {
// 				addressType = v1.NodeExternalIP
// 			} else {
// 				addressType = v1.NodeInternalIP
// 			}
//
// 			v1helper.AddToNodeAddresses(&addrs,
// 				v1.NodeAddress{
// 					Type:    addressType,
// 					Address: props.Addr,
// 				},
// 			)
// 		}
// 	}
//
// 	// AccessIPs are usually duplicates of "public" addresses.
// 	if srv.AccessIPv4 != "" {
// 		v1helper.AddToNodeAddresses(&addrs,
// 			v1.NodeAddress{
// 				Type:    v1.NodeExternalIP,
// 				Address: srv.AccessIPv4,
// 			},
// 		)
// 	}
//
// 	if srv.AccessIPv6 != "" {
// 		v1helper.AddToNodeAddresses(&addrs,
// 			v1.NodeAddress{
// 				Type:    v1.NodeExternalIP,
// 				Address: srv.AccessIPv6,
// 			},
// 		)
// 	}
//
// 	return addrs, nil
// }
//
// func getAddressesByName(client *api.Rpc, name types.NodeName) ([]v1.NodeAddress, error) {
// 	srv, err := getServerByName(client, name)
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	return nodeAddresses(srv)
// }
//
// func getAddressByName(client *api.Rpc, name types.NodeName) (string, error) {
// 	addrs, err := getAddressesByName(client, name)
// 	if err != nil {
// 		return "", err
// 	} else if len(addrs) == 0 {
// 		return "", ErrNoAddressFound
// 	}
//
// 	for _, addr := range addrs {
// 		if addr.Type == v1.NodeInternalIP {
// 			return addr.Address, nil
// 		}
// 	}
//
// 	return addrs[0].Address, nil
// }

// ProviderName returns the cloud provider ID.
func (on *Opennebula) ProviderName() string {
	return ProviderName
}

// ScrubDNS filters DNS settings for pods.
func (on *Opennebula) ScrubDNS(nameServers, searches []string) ([]string, []string) {
	return nameServers, searches
}

func (on *Opennebula) LoadBalancer() (cloudprovider.LoadBalancer, bool) {
	return nil, false
}

func isNotFound(err error) bool {
	// e, ok := err.(*api.ErrUnexpectedResponseCode)
	// return ok && e.Actual == http.StatusNotFound
	return true
}

func (on *Opennebula) Zones() (cloudprovider.Zones, bool) {
	glog.V(1).Info("Claiming to support Zones")

	return on, true
}
func (on *Opennebula) GetZone() (cloudprovider.Zone, error) {
	md, err := getMetadata()
	if err != nil {
		return cloudprovider.Zone{}, err
	}

	zone := cloudprovider.Zone{
		FailureDomain: md.AvailabilityZone,
		Region:        on.region,
	}
	glog.V(1).Infof("Current zone is %v", zone)

	return zone, nil
}

// func (on *Opennebula) Routes() (cloudprovider.Routes, bool) {
// 	glog.V(4).Info("openstack.Routes() called")
//
// 	network, err := on.NewNetworkV2()
// 	if err != nil {
// 		return nil, false
// 	}
//
// 	netExts, err := networkExtensions(network)
// 	if err != nil {
// 		glog.Warningf("Failed to list neutron extensions: %v", err)
// 		return nil, false
// 	}
//
// 	if !netExts["extraroute"] {
// 		glog.V(3).Infof("Neutron extraroute extension not found, required for Routes support")
// 		return nil, false
// 	}
//
// 	compute, err := on.NewComputeV2()
// 	if err != nil {
// 		return nil, false
// 	}
//
// 	r, err := NewRoutes(compute, network, on.routeOpts)
// 	if err != nil {
// 		glog.Warningf("Error initialising Routes support: %v", err)
// 		return nil, false
// 	}
//
// 	glog.V(1).Info("Claiming to support Routes")
//
// 	return r, true
// }

// // Implementation of sort interface for blockstorage version probing
// type APIVersionsByID []apiversions_v1.APIVersion
//
// func (apiVersions APIVersionsByID) Len() int {
// 	return len(apiVersions)
// }
//
// func (apiVersions APIVersionsByID) Swap(i, j int) {
// 	apiVersions[i], apiVersions[j] = apiVersions[j], apiVersions[i]
// }
//
// func (apiVersions APIVersionsByID) Less(i, j int) bool {
// 	return apiVersions[i].ID > apiVersions[j].ID
// }
//
// func autoVersionSelector(apiVersion *apiversions_v1.APIVersion) string {
// 	switch strings.ToLower(apiVersion.ID) {
// 	case "v2.0":
// 		return "v2"
// 	case "v1.0":
// 		return "v1"
// 	default:
// 		return ""
// 	}
// }
//
// func doBsApiVersionAutodetect(availableApiVersions []apiversions_v1.APIVersion) string {
// 	sort.Sort(APIVersionsByID(availableApiVersions))
// 	for _, status := range []string{"CURRENT", "SUPPORTED"} {
// 		for _, version := range availableApiVersions {
// 			if strings.ToUpper(version.Status) == status {
// 				if detectedApiVersion := autoVersionSelector(&version); detectedApiVersion != "" {
// 					glog.V(3).Infof("Blockstorage API version probing has found a suitable %s api version: %s", status, detectedApiVersion)
// 					return detectedApiVersion
// 				}
// 			}
// 		}
// 	}
//
// 	return ""
//
// }

// func (on *Opennebula) volumeService(forceVersion string) (volumeService, error) {
// 	bsVersion := ""
// 	if forceVersion == "" {
// 		bsVersion = on.bsOpts.BSVersion
// 	} else {
// 		bsVersion = forceVersion
// 	}
//
// 	switch bsVersion {
// 	case "v1":
// 		sClient, err := on.NewBlockStorageV1()
// 		if err != nil {
// 			return nil, err
// 		}
// 		return &VolumesV1{sClient, on.bsOpts}, nil
// 	case "v2":
// 		sClient, err := on.NewBlockStorageV2()
// 		if err != nil {
// 			return nil, err
// 		}
// 		return &VolumesV2{sClient, on.bsOpts}, nil
// 	case "auto":
// 		sClient, err := on.NewBlockStorageV1()
// 		if err != nil {
// 			return nil, err
// 		}
// 		availableApiVersions := []apiversions_v1.APIVersion{}
// 		err = apiversions_v1.List(sClient).EachPage(func(page pagination.Page) (bool, error) {
// 			// returning false from this handler stops page iteration, error is propagated to the upper function
// 			apiversions, err := apiversions_v1.ExtractAPIVersions(page)
// 			if err != nil {
// 				glog.Errorf("Unable to extract api versions from page: %v", err)
// 				return false, err
// 			}
// 			availableApiVersions = append(availableApiVersions, apiversions...)
// 			return true, nil
// 		})
//
// 		if err != nil {
// 			glog.Errorf("Error when retrieving list of supported blockstorage api versions: %v", err)
// 			return nil, err
// 		}
// 		if autodetectedVersion := doBsApiVersionAutodetect(availableApiVersions); autodetectedVersion != "" {
// 			return on.volumeService(autodetectedVersion)
// 		} else {
// 			// Nothing suitable found, failed autodetection
// 			return nil, errors.New("BS API version autodetection failed.")
// 		}
//
// 	default:
// 		err_txt := fmt.Sprintf("Config error: unrecognised bs-version \"%v\"", on.bsOpts.BSVersion)
// 		glog.Warningf(err_txt)
// 		return nil, errors.New(err_txt)
// 	}
// }

func (on *Opennebula) volumeService(forceVersion string) (volumeService, error) {
	return &InstancesV1{}, nil
}

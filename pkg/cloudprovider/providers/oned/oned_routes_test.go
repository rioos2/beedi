// Copyright (c) 2018 Rio Advancement Inc.

package oned

//
// import (
// 	"net"
// 	"testing"
//
// 	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
// 	"gitlab.com/rioos/beedi/pkg/cloudprovider"
// )
//
// func TestRoutes(t *testing.T) {
// 	const clusterName = "ignored"
//
// 	cfg, ok := configFromEnv()
// 	if !ok {
// 		t.Skipf("No config found in environment")
// 	}
//
// 	os, err := newOpenStack(cfg)
// 	if err != nil {
// 		t.Fatalf("Failed to construct/authenticate OpenStack: %s", err)
// 	}
//
// 	r, ok := os.Routes()
// 	if !ok {
// 		t.Fatalf("Routes() returned false - perhaps your stack doens't support Neutron?")
// 	}
//
// 	newroute := cloudprovider.Route{
// 		DestinationCIDR: "10.164.2.0/24",
// 		TargetNode:      types.NodeName("testinstance"),
// 	}
// 	err = r.CreateRoute(clusterName, "myhint", &newroute)
// 	if err != nil {
// 		t.Fatalf("CreateRoute error: %v", err)
// 	}
//
// 	routelist, err := r.ListRoutes(clusterName)
// 	if err != nil {
// 		t.Fatalf("ListRoutes() error: %v", err)
// 	}
// 	for _, route := range routelist {
// 		_, cidr, err := net.ParseCIDR(route.DestinationCIDR)
// 		if err != nil {
// 			t.Logf("Ignoring route %s, unparsable CIDR: %v", route.Name, err)
// 			continue
// 		}
// 		t.Logf("%s via %s", cidr, route.TargetNode)
// 	}
//
// 	err = r.DeleteRoute(clusterName, &newroute)
// 	if err != nil {
// 		t.Fatalf("DeleteRoute error: %v", err)
// 	}
// }

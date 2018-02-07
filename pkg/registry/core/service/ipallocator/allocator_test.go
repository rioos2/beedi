package ipallocator

import (
	"net"
	"testing"
)

func TestIP4RangeSuccess(t *testing.T) {
	_, net, err := net.ParseCIDR("192.168.0.0/8")
	if err != nil {
		t.Fatal(err)
	}
	rang := RangeSize(net)
	if rang <= 0 {
		t.Fatal("invalid ip range / offset ")
	}
}

func TestBaseIP4(t *testing.T) {
	ip, _, err := net.ParseCIDR("172.168.0.0/24")
	if err != nil {
		t.Fatal(err)
	}
	newIp := addIPOffset(bigForIP(ip), 25)
	if len(newIp) <= 0 {
		t.Fatal("invalid ip range / offset ")
	}
}

func TestIP6RangeSuccess(t *testing.T) {
	_, net, err := net.ParseCIDR("2001:db8::/98")
	if err != nil {
		t.Fatal(err)
	}
	rang := RangeSize(net)
	if rang <= 0 {
		t.Fatal("invalid ip range / offset ")
	}
}

func TestBaseIP6(t *testing.T) {
	ip, _, err := net.ParseCIDR("2001:db8::/98")
	if err != nil {
		t.Fatal(err)
	}
	newIp := addIPOffset(bigForIP(ip), 25)
	if len(newIp) <= 0 {
		t.Fatal("invalid ip range / offset ")
	}
}

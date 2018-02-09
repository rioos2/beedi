// +build !linux

// Copyright (c) 2018 Rio Advancement Inc.

package bandwidth

import (
	"errors"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
)

type unsupportedShaper struct {
}

func NewTCShaper(iface string) BandwidthShaper {
	return &unsupportedShaper{}
}

func (f *unsupportedShaper) Limit(cidr string, egress, ingress *resource.Quantity) error {
	return errors.New("unimplemented")
}

func (f *unsupportedShaper) Reset(cidr string) error {
	return nil
}

func (f *unsupportedShaper) ReconcileInterface() error {
	return errors.New("unimplemented")
}

func (f *unsupportedShaper) ReconcileCIDR(cidr string, egress, ingress *resource.Quantity) error {
	return errors.New("unimplemented")
}

func (f *unsupportedShaper) GetCIDRs() ([]string, error) {
	return []string{}, nil
}

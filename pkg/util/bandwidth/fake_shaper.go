// Copyright (c) 2018 Rio Advancement Inc.

package bandwidth

import (
	"errors"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
)

type FakeShaper struct {
	CIDRs      []string
	ResetCIDRs []string
}

func (f *FakeShaper) Limit(cidr string, egress, ingress *resource.Quantity) error {
	return errors.New("unimplemented")
}

func (f *FakeShaper) Reset(cidr string) error {
	f.ResetCIDRs = append(f.ResetCIDRs, cidr)
	return nil
}

func (f *FakeShaper) ReconcileInterface() error {
	return errors.New("unimplemented")
}

func (f *FakeShaper) ReconcileCIDR(cidr string, egress, ingress *resource.Quantity) error {
	return errors.New("unimplemented")
}

func (f *FakeShaper) GetCIDRs() ([]string, error) {
	return f.CIDRs, nil
}

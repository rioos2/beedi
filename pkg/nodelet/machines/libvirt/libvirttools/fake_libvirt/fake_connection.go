/* Copyright (c) 2018 Rio Advancement Inc. */

package libvirttools

import (
	fakelibvirt "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt/fake"
)

func NewFakeConnection(uri string) (*Connection, error) {
	conn, err := fakelibvirt.NewFakeDomainConnection(nil)
	if err != nil {
		return nil, err
	}
	return &Connection{
		LibvirtDomainConnection:  newLibvirtDomainConnection(conn),
		LibvirtStorageConnection: newLibvirtStorageConnection(conn),
	}, nil
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package libvirttools

import (
	libtool "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/libvirttools"
	fakelibvirt "gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt/fake"
)

type Connection struct {
	*LibvirtDomainConnection
	*LibvirtStorageConnection
}

func NewFakeConnection(uri string) (*Connection, error) {
	conn, err := fakelibvirt.NewFakeDomainConnection(nil)
	if err != nil {
		return nil, err
	}
	return &Connection{
		LibvirtDomainConnection:  libtool.newLibvirtDomainConnection(conn),
		LibvirtStorageConnection: libtool.newLibvirtStorageConnection(conn),
	}, nil
}

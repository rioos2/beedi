/* Copyright (c) 2018 Rio Advancement Inc. */

package libvirttools

import (
	libvirt "github.com/libvirt/libvirt-go"
)

type Connection struct {
	*LibvirtDomainConnection
	*LibvirtStorageConnection
}

func NewConnection(uri string) (*Connection, error) {
	conn, err := libvirt.NewConnect(uri)
	if err != nil {
		return nil, err
	}
	return &Connection{
		LibvirtDomainConnection:  newLibvirtDomainConnection(conn),
		LibvirtStorageConnection: newLibvirtStorageConnection(conn),
	}, nil
}

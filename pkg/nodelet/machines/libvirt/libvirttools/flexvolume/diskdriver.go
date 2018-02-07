/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	"errors"
	"fmt"

	libvirtxml "github.com/libvirt/libvirt-go-xml"
)

const (
	minBlockDevChar = 'a'
	// https://access.redhat.com/documentation/en-US/Red_Hat_Enterprise_Linux/5/html/Virtualization/sect-Virtualization-Virtualization_limitations-KVM_limitations.html
	// Actually there can be more than 21 block devices (including
	// the root volume), but we want to be on the safe side here
	maxVirtioBlockDevChar = 'u'
	maxScsiBlockDevChar   = 'z'
	maxIdeBlockDevChar    = 'u'
)

type DiskDriverType string

const (
	DiskDriverVirtio DiskDriverType = "virtio"
	DiskDriverScsi   DiskDriverType = "scsi"
	DiskDriverIde    DiskDriverType = "ide"
)

type DiskDriver interface {
	devPath() string
	target() *libvirtxml.DomainDiskTarget
	address() *libvirtxml.DomainAddress
}

type diskDriverFactory func(n int) (DiskDriver, error)

var diskDriverMap = map[DiskDriverType]diskDriverFactory{
	DiskDriverVirtio: virtioBlkDriverFactory,
	DiskDriverScsi:   scsiDriverFactory,
	DiskDriverIde:    ideDriverFactory,
}

type virtioBlkDriver struct {
	n        int
	diskChar int
}

func virtioBlkDriverFactory(n int) (DiskDriver, error) {
	diskChar := minBlockDevChar + n
	if diskChar > maxVirtioBlockDevChar {
		return nil, errors.New("too many virtio block devices")
	}
	return &virtioBlkDriver{n, diskChar}, nil
}

func (d *virtioBlkDriver) devPath() string {
	return fmt.Sprintf("/dev/vd%c", d.diskChar)
}

func (d *virtioBlkDriver) target() *libvirtxml.DomainDiskTarget {
	return &libvirtxml.DomainDiskTarget{
		Dev: fmt.Sprintf("vd%c", d.diskChar),
		Bus: "virtio",
	}
}

func (d *virtioBlkDriver) address() *libvirtxml.DomainAddress {
	domain := libvirtxml.HexUint(0)
	// use bus1 to have more predictable addressing for virtio devs
	bus := libvirtxml.HexUint(1)
	slot := libvirtxml.HexUint(d.n + 1)
	function := libvirtxml.HexUint(0)
	return &libvirtxml.DomainAddress{
		Type:     "pci",
		Domain:   &domain,
		Bus:      &bus,
		Slot:     &slot,
		Function: &function,
	}
}

type scsiDriver struct {
	n        int
	diskChar int
}

func scsiDriverFactory(n int) (DiskDriver, error) {
	diskChar := minBlockDevChar + n
	if diskChar > maxScsiBlockDevChar {
		return nil, errors.New("too many scsi block devices")
	}
	return &scsiDriver{n, diskChar}, nil
}

func (d *scsiDriver) devPath() string {
	// FIXME: in case of cdrom, that's actually sr0, but we're
	// only using cdrom for nocloud drive currently
	return fmt.Sprintf("/dev/sd%c", d.diskChar)
}

func (d *scsiDriver) target() *libvirtxml.DomainDiskTarget {
	return &libvirtxml.DomainDiskTarget{
		Dev: fmt.Sprintf("sd%c", d.diskChar),
		Bus: "scsi",
	}
}

func (d *scsiDriver) address() *libvirtxml.DomainAddress {
	controller := uint(0)
	bus := libvirtxml.HexUint(0)
	target := uint(0)
	unit := uint(d.n)
	return &libvirtxml.DomainAddress{
		Type:       "drive",
		Controller: &controller,
		Bus:        &bus,
		Target:     &target,
		Unit:       &unit,
	}
}

type ideDriver struct {
	n        int
	diskChar int
}

func ideDriverFactory(n int) (DiskDriver, error) {
	diskChar := minBlockDevChar + n
	if diskChar > maxIdeBlockDevChar {
		return nil, errors.New("too many ide block devices")
	}
	return &ideDriver{n, diskChar}, nil
}

func (d *ideDriver) devPath() string {
	// FIXME: in case of cdrom, that's actually sr0, but we're
	// only using cdrom for nocloud drive currently
	return fmt.Sprintf("/dev/hd%c", d.diskChar)
}

func (d *ideDriver) target() *libvirtxml.DomainDiskTarget {
	return &libvirtxml.DomainDiskTarget{
		Dev: fmt.Sprintf("hd%c", d.diskChar),
		Bus: "ide",
	}
}

func (d *ideDriver) address() *libvirtxml.DomainAddress {
	controller := uint(0)
	bus := libvirtxml.HexUint(0)
	target := uint(0)
	unit := uint(d.n)
	return &libvirtxml.DomainAddress{
		Type:       "drive",
		Controller: &controller,
		Bus:        &bus,
		Target:     &target,
		Unit:       &unit,
	}
}

func getDiskDriverFactory(name string) (diskDriverFactory, error) {
	var driver DiskDriverType
	switch name {
	case "scsi":
		driver = DiskDriverScsi
	case "virtio":
		driver = DiskDriverVirtio
	case "ide":
		driver = DiskDriverIde
	case "":
		driver = DiskDriverVirtio
	default:
		return nil, fmt.Errorf("bad disk driver name: %q", name)
	}

	if f, found := diskDriverMap[driver]; found {
		return f, nil
	}
	return nil, fmt.Errorf("bad disk driver name: %q", name)
}

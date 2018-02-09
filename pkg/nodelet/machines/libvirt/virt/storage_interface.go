/* Copyright (c) 2018 Rio Advancement Inc. */

package virt

import (
	"errors"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
)

// TODO: move VolumeInfo here from storage_pool.go

// ErrStoragePoolNotFound error is returned by VirtStorageConnection's
// LookupByName() method when the pool in question cannot be found
var ErrStoragePoolNotFound = errors.New("storage pool not found")

// ErrStorageVolumeNotFound error is returned by VirtStoragePool's
// LookupVolumeByName() method when the volume in question cannot
// be found
var ErrStorageVolumeNotFound = errors.New("storage volume not found")

// VirtStorageConnection provides operations on the storage pools and storage volumes
type VirtStorageConnection interface {
	// CreateStoragePool creates a storage pool based on the specified definition
	CreateStoragePool(def *libvirtxml.StoragePool) (VirtStoragePool, error)
	// LookupByName tries to locate the storage pool by its
	// UUID. In case if the domain cannot be found but no other
	// error occurred, it returns ErrStoragePoolNotFound
	LookupStoragePoolByName(name string) (VirtStoragePool, error)
}

// VirtStoragePool represents a pool of volumes
type VirtStoragePool interface {
	// CreateStorageVol creates a new storage volume based on the specified definition
	CreateStorageVol(def *libvirtxml.StorageVolume) (VirtStorageVolume, error)
	// CreateStorageVolClone creates a new storage volume clone
	// based on the specified definition and an existing volume
	// passed as 'from'
	CreateStorageVolClone(def *libvirtxml.StorageVolume, from VirtStorageVolume) (VirtStorageVolume, error)
	// ListAllVolumes lists all storage volumes available in the pool
	ListAllVolumes() ([]VirtStorageVolume, error)
	// LookupVolumeByName tries to locate the storage volume by its
	// UUID. In case if the domain cannot be found but no other
	// error occurred, it returns ErrStorageVolumeNotFound
	LookupVolumeByName(name string) (VirtStorageVolume, error)
	// ImageToVolume converts an image at sourcePath to a storage
	// volume using the specified definition
	ImageToVolume(def *libvirtxml.StorageVolume, sourcePath string) (VirtStorageVolume, error)
	// RemoveVolumeByName removes the storage volume with the
	// specified name
	RemoveVolumeByName(name string) error
}

type VirtStorageVolume interface {
	// Name returns the name of this storage volume
	Name() string
	// Size returns the size of this storage volume
	Size() (uint64, error)
	// Size returns the path to the file representing this storage volume
	Path() (string, error)
	// Remove removes this storage volume
	Remove() error
	// Format formats the volume as ext4 filesystem
	Format() error
}

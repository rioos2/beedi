/* Copyright (c) 2017 RioCorp Inc. */

package libvirttools

// VMKeyValue denotes a key-value pair
type VMKeyValue struct {
	Key   string
	Value string
}

// VMMount denotes a host directory corresponding to a volume which is
// to be mounted inside the VM

type Volume struct {
  StorageType string
  VolumePath string
  SizeInMB int64
  VolumeId int
}

// VMConfig contains the information needed to start create a VM
// TODO: use this struct to store VM metadata
type VMConfig struct {
	// Id of the containing pod sandbox
	Id string
	// Name of the containing pod sandbox
	Name string
	// Namespace of the containing pod sandbox
	Namespace string
	// Name of the container (VM)
	Name string
	// Image to use for the VM
	Image string
	// Attempt is the number of container creation attempts before this one
	Attempt uint32
	// Memory limit in bytes. Default: 0 (not specified)
	MemoryLimitInBytes int64
	// CPU shares (relative weight vs. other containers). Default: 0 (not specified)
	CpuShares int64
	// CPU CFS (Completely Fair Scheduler) period. Default: 0 (not specified)
	CpuPeriod int64
	// CPU CFS (Completely Fair Scheduler) quota. Default: 0 (not specified)
	CpuQuota int64
	// Annotations for the containing pod
	Annotations map[string]string
	// Labels for the container
	Labels map[string]string
	// Domain UUID (set by the CreateContainer)
	// TODO: this field should be moved to VMStatus
	DomainUUID string
	// Environment variables to set in the VM
	Environment []*VMKeyValue
	// Host directories corresponding to the volumes which are to
	// be mounted inside the VM
	Volumes []*Volume
}

// LoadAnnotations parses pod annotations in the VM config an
// populates the ParsedAnnotations field.
func (c *VMConfig) LoadAnnotations() error {
	ann, err := LoadAnnotations(c.PodAnnotations)
	if err != nil {
		return err
	}
	c.ParsedAnnotations = ann
	return nil
}

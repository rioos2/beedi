package v1

import (
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

const (
	RioOSPoolPolicy        = "rioos_sh_pool_strategy"
	RioOSRemoteConnectorID = "rioos_sh_remote_conncetor_id"

	// StoragePoolType
	RioOSLocalNewPool  = "LocalNewPool"
	RioOSRemoteCephOSD = "RemoteCephOSD"
)

func (s *Status) RemoveCondition(scondtype StorageConditionType) {
	copyCond := make([]Condition, 0)
	if s.Conditions == nil {
		s.Conditions = copyCond
	}
	for _, c := range s.Conditions {
		if c.Type != scondtype {
			copyCond = append(copyCond, c)
		}
	}
	s.Conditions = copyCond
}

func (s *Status) IsConditionTrue(scondtype StorageConditionType) bool {
	if s.Conditions == nil {
		return false
	}
	for _, c := range s.Conditions {
		if c.Type == scondtype && c.Status == ConditionTrue {
			return true
		}
	}
	return false
}

func (s *StoragePool) TotalSizeMB() uint64 {
	total := uint64(0)
	if s.StorageInfo == nil {
		return total
	}

	for _, disk := range s.StorageInfo.Disks {
		if bytes, err := bytefmt.ParseBytes(disk.Size); err == nil {
			mibs := bytefmt.BinarySINumber(bytes, bytefmt.MiB)
			total += mibs
		}
	}

	return total
}

func (s *StoragePool) StoragePoolPolicy() string {
	if v, ok := s.Parameters[RioOSPoolPolicy]; ok {
		return v
	}
	return RioOSLocalNewPool
}

func (s *StoragePool) RemoteConnectorID() string {
	if v, ok := s.Parameters[RioOSRemoteConnectorID]; ok {
		return v
	}
	return ""
}

func freeSize(disks []Disk, to bytefmt.IEC) uint64 {
	var err error
	total := uint64(0)
	for _, disk := range disks {
		var totbytes, usedbytes, totsize, usedsize uint64
		if totbytes, err = bytefmt.ParseBytes(disk.Size); err != nil {
			continue
		}
		if usedbytes, err = bytefmt.ParseBytes(disk.UsedSize); err != nil {
			continue
		}
		totsize = bytefmt.BinarySINumber(totbytes, to)
		usedsize = bytefmt.BinarySINumber(usedbytes, to)
		total += (totsize - usedsize)

	}
	return total
}

func usedSize(disks []Disk, to bytefmt.IEC) uint64 {
	var err error
	total := uint64(0)
	for _, disk := range disks {
		var usedsize, usedbytes uint64
		if usedbytes, err = bytefmt.ParseBytes(disk.UsedSize); err != nil {
			continue
		}
		usedsize = bytefmt.BinarySINumber(usedbytes, to)
		total += usedsize
	}
	return total
}

func (s *Storage) TotalFreeSizeMB() uint64 {
	total := uint64(0)
	if s.StorageInfo == nil {
		return total
	}
	total = freeSize(s.StorageInfo.Disks, bytefmt.MiB)
	return total
}

func (s *Storage) GetRootDisk() Disk {
	var rootDisk Disk
	if s.StorageInfo != nil && len(s.StorageInfo.Disks) > 0 {
		for _, disk := range s.StorageInfo.Disks {
			if disk.Mounted == "/" {
				return disk
			}
		}
	}
	return rootDisk
}

func (s *StoragePool) TotalFreeSizeMB() uint64 {
	total := uint64(0)
	if s.StorageInfo == nil {
		return total
	}
	total = freeSize(s.StorageInfo.Disks, bytefmt.MiB)
	return total
}

func (s *Storage) IsReady() bool {
	if s.Status == nil {
		return false
	}
	return s.Status.Phase == StorageReady
}

func (s *Storage) MachineID() string {
	return s.NodeInfo.MachineID
}

func (s *Storage) NewObject(name string) metav1.ObjectMeta {
	block := true
	obj := metav1.ObjectMeta{
		Name: name,
	}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion:         "v1",
			Kind:               "StorageConnector",
			UID:                s.Id,
			Name:               s.Name,
			BlockOwnerDeletion: &block,
		},
	})
	return obj
}

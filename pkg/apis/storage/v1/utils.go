package v1

import (
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
)

func (s *Status) RemoveOldCondition(scondtype StorageConditionType) {
	copyCond := make([]Condition, 0)
	if s.Conditions == nil {
		s.Conditions = copyCond
	}
	for _, c := range s.Conditions {
		if c.ConditionType != scondtype {
			copyCond = append(copyCond, c)
		}
	}
	s.Conditions = copyCond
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

func (s *Storage) MachineID() string {
  return s.NodeInfo.MachineID
}

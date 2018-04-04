/* Copyright (c) 2018 Rio Advancement Inc. */

package apihelpers

const (
	RioOSDefaultIntallManager = "rioos_sh/riodc"
)

type MapFlag map[string]string

type Installers struct {
	Installers []Installer `json:"hosts"`
}

type Installer struct {
	Host         string            `json:"ipaddress"`
	NodeId       string            `json:"id"`
	Username     string            `json:"username"`
	PrivateKey   string            `json:"private_key"`
	PublicKey    string            `json:"public_key"`
	Password     string            `json:"password"`
	Storages     []Storage         `json:"storages"`
	ClusterId    string            `json:"cluster_id"`
	RootDiskSize string            `json:"root_disksize"`
	Repos        map[string]string `json:"repos"`
	HostName     string            `json:"hostname"`
}

type Storage struct {
	Id    string `json:"storage_id"`
	Type  string `json:"storage_type"`
	Disks []Disk `json:"disks"`
}

type Disk struct {
	Disk  string `json:"disk"`
	Type  string `json:"type"`
	Point string `json:"point"`
	Size  string `json:"size"`
}

func (s *Storage) DiskToSlice() (res []string) {
	for _, d := range s.Disks {
		res = append(res, d.Disk)
	}
	return
}

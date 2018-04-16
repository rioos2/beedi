/* Copyright (c) 2018 Rio Advancement Inc. */

package apihelpers

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"reflect"
)

const (
	RioOSDefaultIntallManager = "rioos_sh/riodc"
	RioOSDefaultVersion       = "v1"
)

type MapFlag map[string]string

type Error struct {
	Status  string `json:"status"`
	Code    string `json:"code"`
	Message string `json:"message"`
	Reason  string `json:"reason"`
}

type Installers struct {
	Installers []Installer `json:"hosts"`
}

func GetKind(myvar interface{}) string {
	if t := reflect.TypeOf(myvar); t.Kind() == reflect.Ptr {
		return t.Elem().Name()
	} else {
		return t.Name()
	}
}

func TypeMeta(object interface{}) metav1.TypeMeta {
	return metav1.TypeMeta{
		Kind:       GetKind(object),
		APIVersion: RioOSDefaultVersion,
	}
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

/* Copyright (c) 2018 Rio Advancement Inc. */

package apihelpers

import (
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/meta"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"math/rand"
	"reflect"
	"strconv"
)

const (
	RioOSNinjaInstaller = "rioos_sh/ninja_installer"
	RioOSDefaultVersion = "v1"
)

type ApplicationStatus string

const (
	ActiveRunning ApplicationStatus = "active:running"
	ActiveDead    ApplicationStatus = "active:dead"
	InactiveDead  ApplicationStatus = "inactive:dead"
)

type ApplicationType string

const (
	DockerContainer ApplicationType = "docker"
	SystemD         ApplicationType = "systemd"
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

type HostAccessor struct {
	Host       string `json:"ipaddress"`
	Username   string `json:"username"`
	PrivateKey string `json:"private_key"`
	PublicKey  string `json:"public_key"`
	Password   string `json:"password"`
}

type Installer struct {
	HostAccessor
	Storages        []Storage         `json:"storages"`
	ClusterId       string            `json:"cluster_id"`
	RootDiskSize    string            `json:"root_disksize"`
	Repos           map[string]string `json:"repos"`
	ConfigPath      string            `json:"config_path"`
	ConfigContent   string            `json:"config_content"`
	HostName        string            `json:"hostname"`
	Packages        []Package         `json:"packages"`
	Actions         string            `json:"actions"`
	LifeCycleAction []string          `json:"actions"`
	Inputs          map[string]string `json:"inputs"`
}

type HostInfo struct {
	HostName      string `json:"hostname"`
	MachineId     string
	SystemUUID    string
	KernelVersion string
	OS_Image      string
	Architecture  string
	Memory        string
	Addresses     []string
	Cpu           int
	Disks         []Disk `json:"disks"`
}

type Package struct {
	Name string
	Type ApplicationType
}

type Status struct {
	PackageName string
	Installed   bool
	Status      ApplicationStatus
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

const letterBytes = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ1234567890"

func RandStringBytes(n int) string {
	b := make([]byte, n)
	for i := range b {
		b[i] = letterBytes[rand.Intn(len(letterBytes))]
	}
	return string(b)
}

func SliceToMapFlag(slice []string) MapFlag {
	var m MapFlag
	for i, s := range slice {
		m[strconv.Itoa(i)] = s
	}
	return m
}

func ConcatRandonString(name string, n int) string {
	return name + "-" + RandStringBytes(n)
}

func FormObjectMeta(obj interface{}, id, name string) metav1.ObjectMeta {
	block := true
	m, _ := meta.Accessor(obj)
	objectMeta := metav1.ObjectMeta{
		Name:    name,
		Account: m.GetAccount(),
		UID:     m.GetUID(),
		DeletionGracePeriodSeconds: m.GetDeletionGracePeriodSeconds(),
		Labels:      m.GetLabels(),
		Annotations: m.GetAnnotations(),
		ClusterName: m.GetClusterName(),
	}
	objectMeta.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion:         RioOSDefaultVersion,
			Kind:               GetKind(obj),
			UID:                id,
			Name:               m.GetName(),
			BlockOwnerDeletion: &block,
		},
	})
	return objectMeta
}

func GetOwnerReference(obj interface{}, kind string) (string, string) {
	m, _ := meta.Accessor(obj)
	for _, owner := range m.GetOwnerReferences() {
		if owner.Kind == kind {
			return owner.Name, owner.UID
		}
	}
	return "", ""
}

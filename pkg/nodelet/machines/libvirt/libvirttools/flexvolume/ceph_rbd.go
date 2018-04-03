/* Copyright (c) 2018 Rio Advancement Inc. */

package flexvolume

import (
	"fmt"
	"strings"

	"github.com/golang/glog"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	"gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
)

const (
	ContainerNsUuid = "67b7fb47-7735-4b64-86d2-6d062d121966"
)

type cephFlexvolumeOptions struct {
	// Type field is needed here so it gets written during
	// remarshalling after removing the contents of 'Secret' field
	Type    string `json:"type"`
	Monitor string `json:"monitor"`
	Pool    string `json:"pool"`
	Volume  string `json:"volume"`
	User    string `json:"user"`
	Uuid    string `json:"uuid"`
}

// cephVolume denotes a Ceph RBD volume
type cephVolume struct {
	volumeBase
	opts *cephFlexvolumeOptions
}

func (v *cephVolume) secretUsageName() string {
	return v.opts.User + "-" + utils.NewUuid5(ContainerNsUuid, v.config.Id)
}

func GetCephVolume(config *rioruntime.MachineConfig, owner VolumeOwner) (VMVolume, error) {
	v := &cephVolume{
		volumeBase: volumeBase{config, owner},
	}
	return v, nil
}

func (v *cephVolume) GetVolumeName() string {
	return v1.StorageCephRBD.String()
}

func (v *cephVolume) Uuid() string {
	return v.opts.Uuid
}

func (v *cephVolume) Setup(volumeMap map[string]string) (*libvirtxml.DomainDisk, error) {
	cephMonitor := volumeMap[v1.RioosCephMonitorIP] + ":" + volumeMap[v1.RioosCephMonitorPort]
	ipPortPair := strings.Split(cephMonitor, ":")
	if len(ipPortPair) != 2 {
		return nil, fmt.Errorf("Invalid format of ceph monitor setting: %s. Expected ip:port", volumeMap[v1.RioosCephMonitor])
	}

	return &libvirtxml.DomainDisk{
		Type:   "rbd",
		Device: volumeMap[VolumeDevice],
		Driver: &libvirtxml.DomainDiskDriver{Name: "qemu", Type: volumeMap[VolumeDeviceType]},
		Auth: &libvirtxml.DomainDiskAuth{
			Username: volumeMap[v1.RioosCephUser],
			Secret: &libvirtxml.DomainDiskSecret{
				Type: "ceph",
				UUID: volumeMap[v1.RioosCephSecretUID],
			},
		},
		Source: &libvirtxml.DomainDiskSource{
			Protocol: "rbd",
			Name:     volumeMap[v1.RioosCephPoolName] + "/" + volumeMap[VolumeTarget],
			Hosts: []libvirtxml.DomainDiskSourceHost{
				libvirtxml.DomainDiskSourceHost{
					Name: ipPortPair[0],
					Port: ipPortPair[1],
				},
			},
		},
	}, nil
}

func (v *cephVolume) Teardown() error {
	secret, err := v.owner.DomainConnection().LookupSecretByUsageName("ceph", v.secretUsageName())
	switch {
	case err == virt.ErrSecretNotFound:
		// ok, no need to delete the secret
		glog.V(3).Infof("No secret with usage name %q for ceph volume was found", v.secretUsageName())
		return nil
	case err == nil:
		glog.V(3).Infof("Removing secret with usage name: %q", v.secretUsageName())
		err = secret.Remove()
	}
	if err != nil {
		return fmt.Errorf("error deleting secret with usage name %q: %v", v.secretUsageName(), err)
	}
	return nil
}

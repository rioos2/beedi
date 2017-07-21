/*
Copyright 2016 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package oned

import (
	// "errors"
	 "fmt"
	// "io/ioutil"
	// "path"
	// "strings"
	// "time"

	// rio_instance "gitlab.com/rioos/beedi/pkg/instance"

	"github.com/golang/glog"

 "github.com/megamsys/opennebula-go/api"
	// "github.com/megamsys/opennebula-go/compute"
)

type volumeService interface {
	createInstance(opts InstanceCreateOpts) (string, string, error)
	getInstance(instanceID string) (Instance, error)
	deleteInstance(volumeName string) error
}


// Instances implementation for v2
type InstancesV1 struct {
	client *api.Rpc
}

type Instance struct {
	// ID of the instance, to which this volume is deployed. "" if not deployed
	DeployedServerId string
	// Device file path
	DeployedDevice string
	// Unique identifier for the volume.
	ID string
	// Human-readable display name for the volume.
	Name string
	// Current status of the volume.
	Status string
}

type InstanceCreateOpts struct {
	Size         int
	Availability string
	Name         string
	InstanceType   string
	Metadata     map[string]string
}

const (
	InstanceAvailableStatus = "available"
	InstanceInUseStatus     = "in-use"
	InstanceDeletedStatus   = "deleted"
	InstanceErrorStatus     = "error"
)

func (ins *InstancesV1) createInstance(opts InstanceCreateOpts) (string, string, error) {
	// startTime := time.Now()

	// create_opts := compute.CreateOpts{
	// 	Name:             opts.Name,
	// 	Size:             opts.Size,
	// 	InstanceType:       opts.InstanceType,
	// 	AvailabilityZone: opts.Availability,
	// 	Metadata:         opts.Metadata,
	// }
	//
	// vol, err := compute.Create(volumes.blockstorage, create_opts).Extract()
	// timeTaken := time.Since(startTime).Seconds()
	// recordOpenstackOperationMetric("create_v1_volume", timeTaken, err)
	// if err != nil {
	// 	return "", "", err
	// }
	return "", "", nil //err
//	return vol.ID, vol.AvailabilityZone, nil
}

func (ins *InstancesV1) getInstance(instanceID string) (Instance, error) {
	// startTime := time.Now()
	// volumeV1, err := compute.Get(volumes.blockstorage, instanceID).Extract()
	// timeTaken := time.Since(startTime).Seconds()
	// recordOpenstackOperationMetric("get_v1_volume", timeTaken, err)
	// if err != nil {
	// 	glog.Errorf("Error occurred getting volume by ID: %s", instanceID)
	// 	return Instance{}, err
	// }
	//
	// volume := Instance{}
	// 	ID:     volumeV1.ID,
	// 	Name:   volumeV1.Name,
	// 	Status: volumeV1.Status,
	// }
	//
	// if len(volumeV1.Deployments) > 0 && volumeV1.Deployments[0]["server_id"] != nil {
	// 	volume.DeployedServerId = volumeV1.Deployments[0]["server_id"].(string)
	// 	volume.DeployedDevice = volumeV1.Deployments[0]["device"].(string)
	// }

	return Instance{}, nil
}

func (ins *InstancesV1) deleteInstance(instanceID string) error {
	// startTime := time.Now()
	// err := compute.Delete(volumes.blockstorage, instanceID).ExtractErr()
	// timeTaken := time.Since(startTime).Seconds()
	// recordOpenstackOperationMetric("delete_v1_volume", timeTaken, err)
	// if err != nil {
	// 	glog.Errorf("Cannot delete volume %s: %v", instanceID, err)
	// }

	return nil
}

func (on *Opennebula) OperationPending(vmName string) (bool, string, error) {
	// volume, err := on.getInstance(vmName)
	// if err != nil {
	// 	return false, "", err
	// }
	// volumeStatus := volume.Status
	// if volumeStatus == InstanceErrorStatus {
	// 	glog.Errorf("status of volume %s is %s", vmName, volumeStatus)
	// 	return false, volumeStatus, nil
	// }
	// if volumeStatus == InstanceAvailableStatus || volumeStatus == InstanceInUseStatus || volumeStatus == InstanceDeletedStatus {
	// 	return false, volume.Status, nil
	// }
	return true, "volumeStatus", nil
}

// Deployes given cinder volume to the compute running kubelet
func (on *Opennebula) DeployVm(nodeID, instanceID string) (string, error) {
	// volume, err := on.getInstance(instanceID)
	// if err != nil {
	// 	return "", err
	// }
	// if volume.Status != InstanceAvailableStatus {
	// 	errmsg := fmt.Sprintf("volume %s status is %s, not %s, can not be deployed to instance %s.", volume.Name, volume.Status, InstanceAvailableStatus, nodeID)
	// 	glog.Errorf(errmsg)
	// 	return "", errors.New(errmsg)
	// }
	// cClient, err := on.NewComputeV2()
	// if err != nil {
	// 	return "", err
	// }
	//
	// if volume.DeployedServerId != "" {
	// 	if nodeID == volume.DeployedServerId {
	// 		glog.V(4).Infof("Vm %s is already deployed to instance %s", instanceID, nodeID)
	// 		return volume.ID, nil
	// 	}
	// 	glog.V(2).Infof("Vm %s is deployed to a different instance (%s), detaching", instanceID, volume.DeployedServerId)
	// 	err = on.DestroyVm(volume.DeployedServerId, instanceID)
	// 	if err != nil {
	// 		return "", err
	// 	}
	// }
	//
	// startTime := time.Now()
	// // add read only flag here if possible spothanis
	// _, err = volumedeploy.Create(cClient, nodeID, &volumedeploy.CreateOpts{
	// 	InstanceID: volume.ID,
	// }).Extract()
	// timeTaken := time.Since(startTime).Seconds()
	// recordOpenstackOperationMetric("deploy_vm", timeTaken, err)
	// if err != nil {
	// 	glog.Errorf("Failed to deploy %s volume to %s compute: %v", instanceID, nodeID, err)
	// 	return "", err
	// }
	 glog.V(2).Infof("Successfully deployed %s volume to %s compute", instanceID, nodeID)
	return "volume.ID", nil
}

// DestroyVm detaches given cinder volume from the compute running kubelet
func (on *Opennebula) DestroyVm(nodeID, instanceID string) error {
	// volume, err := on.getInstance(instanceID)
	// if err != nil {
	// 	return err
	// }
	// if volume.Status != InstanceInUseStatus {
	// 	errmsg := fmt.Sprintf("can not detach volume %s, its status is %s.", volume.Name, volume.Status)
	// 	glog.Errorf(errmsg)
	// 	return errors.New(errmsg)
	// }
	// cClient, err := on.NewComputeV2()
	// if err != nil {
	// 	return err
	// }
	// if volume.DeployedServerId != nodeID {
	// 	errMsg := fmt.Sprintf("Vm: %s has no deployments or is not deployed to compute: %s", volume.Name, nodeID)
	// 	glog.Errorf(errMsg)
	// 	return errors.New(errMsg)
	// } else {
	// 	startTime := time.Now()
	// 	// This is a blocking call and effects kubelet's performance directly.
	// 	// We should consider kicking it out into a separate routine, if it is bad.
	// 	err = volumedeploy.Delete(cClient, nodeID, volume.ID).ExtractErr()
	// 	timeTaken := time.Since(startTime).Seconds()
	// 	recordOpenstackOperationMetric("detach_vm", timeTaken, err)
	// 	if err != nil {
	// 		glog.Errorf("Failed to delete volume %s from compute %s deployed %v", volume.ID, nodeID, err)
	// 		return err
	// 	}
	// 	glog.V(2).Infof("Successfully detached volume: %s from compute: %s", volume.ID, nodeID)
	// }

	return nil
}

// Retrieves Instance by its ID.
func (on *Opennebula) getInstance(instanceID string) (Instance, error) {
	volumes, err := on.volumeService("")
	if err != nil || volumes == nil {
		glog.Errorf("Unable to initialize cinder client for region: %s", on.region)
		return Instance{}, err
	}
	return volumes.getInstance(instanceID)
}

// Create a volume of given size (in GiB)
func (on *Opennebula) CreateInstance(name string, size int, vtype, availability string, tags *map[string]string) (string, string, error) {
	// volumes, err := on.volumeService("")
	// if err != nil || volumes == nil {
	// 	glog.Errorf("Unable to initialize cinder client for region: %s", on.region)
	// 	return "", "", err
	// }
	//
	// opts := InstanceCreateOpts{
	// 	Name:         name,
	// 	Size:         size,
	// 	InstanceType:   vtype,
	// 	Availability: availability,
	// }
	// if tags != nil {
	// 	opts.Metadata = *tags
	// }
	//
	// instanceID, volumeAZ, err := volumes.createInstance(opts)
	//
	// if err != nil {
	// 	glog.Errorf("Failed to create a %d GB volume: %v", size, err)
	// 	return "", "", err
	// }
  //
	// glog.Infof("Created volume %v in Availability Zone: %v", instanceID, volumeAZ)
	return "instanceID", "volumeAZ", nil
}

// GetDevicePath returns the path of an deployed block storage volume, specified by its id.
func (on *Opennebula) GetDevicePath(instanceID string) string {
	// // Build a list of candidate device paths
	// candidateDeviceNodes := []string{
	// 	// KVM
	// 	fmt.Sprintf("virtio-%s", instanceID[:20]),
	// 	// KVM virtio-scsi
	// 	fmt.Sprintf("scsi-0QEMU_QEMU_HARDDISK_%s", instanceID[:20]),
	// 	// ESXi
	// 	fmt.Sprintf("wwn-0x%s", strings.Replace(instanceID, "-", "", -1)),
	// }
	//
	// files, _ := ioutil.ReadDir("/dev/vm/by-id/")
	//
	// for _, f := range files {
	// 	for _, c := range candidateDeviceNodes {
	// 		if c == f.Name() {
	// 			glog.V(4).Infof("Found vm deployed as %q; full devicepath: %s\n", f.Name(), path.Join("/dev/vm/by-id/", f.Name()))
	// 			return path.Join("/dev/vm/by-id/", f.Name())
	// 		}
	// 	}
	// }
	//
	// glog.Warningf("Failed to find device for the instanceID: %q\n", instanceID)
	return ""
}

func (on *Opennebula) DeleteInstance(instanceID string) error {
	// used, err := on.vmIsUsed(instanceID)
	// if err != nil {
	// 	return err
	// }
	// if used {
	// 	msg := fmt.Sprintf("Cannot delete the volume %q, it's still deployed to a node", instanceID)
	// 	return rio_instance.NewDeletedInstanceInUseError(msg)
	// }
	//
	// volumes, err := on.volumeService("")
	// if err != nil || volumes == nil {
	// 	glog.Errorf("Unable to initialize cinder client for region: %s", on.region)
	// 	return err
	// }
	//
	// err = volumes.deleteInstance(instanceID)
	// if err != nil {
	// 	glog.Errorf("Cannot delete volume %s: %v", instanceID, err)
	// }
	return nil

}

// Get device path of deployed volume to the compute running kubelet, as known by cinder
func (on *Opennebula) GetDeploymentVmPath(nodeID, instanceID string) (string, error) {
	// // See issue #33128 - Cinder does not always tell you the right device path, as such
	// // we must only use this value as a last resort.
	// volume, err := on.getInstance(instanceID)
	// if err != nil {
	// 	return "", err
	// }
	// if volume.Status != InstanceInUseStatus {
	// 	errmsg := fmt.Sprintf("can not get device path of volume %s, its status is %s.", volume.Name, volume.Status)
	// 	glog.Errorf(errmsg)
	// 	return "", errors.New(errmsg)
	// }
	// if volume.DeployedServerId != "" {
	// 	if nodeID == volume.DeployedServerId {
	// 		// Deployment[0]["device"] points to the device path
	// 		// see http://developer.openstack.org/api-ref-blockstorage-v1.html
	// 		return volume.DeployedDevice, nil
	// 	} else {
	// 		errMsg := fmt.Sprintf("Vm %q is deployed to a different compute: %q, should be detached before proceeding", instanceID, volume.DeployedServerId)
	// 		glog.Errorf(errMsg)
	// 		return "", errors.New(errMsg)
	// 	}
	// }
	return "", fmt.Errorf("volume %s has no ServerId.", instanceID)
}

// query if a instance is deployed in a compute node
func (on *Opennebula) VmIsDeployed(nodeID, instanceID string) (bool, error) {
	instance, err := on.getInstance(instanceID)
	if err != nil {
		return false, err
	}

	return nodeID == instance.DeployedServerId, nil
}

// query if a list of instances are deployed in a compute node
func (on *Opennebula) VmsAreDeployed(nodeID string, instanceIDs []string) (map[string]bool, error) {
	deployed := make(map[string]bool)
	for _, instanceID := range instanceIDs {
		isDeployed, _ := on.VmIsDeployed(nodeID, instanceID)
		deployed[instanceID] = isDeployed
	}
	return deployed, nil
}

// vmIsUsed returns true a vm is deployed to any node.
func (on *Opennebula) vmIsUsed(instanceID string) (bool, error) {
	volume, err := on.getInstance(instanceID)
	if err != nil {
		return false, err
	}
	return volume.DeployedServerId != "", nil
}

// query if we should trust the cinder provide deviceName, See issue #33128
func (on *Opennebula) ShouldTrustDevicePath() bool {
//	return on.bsOpts.TrustDevicePath
return false
}

// recordOpenstackOperationMetric records openstack operation metrics
func recordOpenstackOperationMetric(operation string, timeTaken float64, err error) {
	// if err != nil {
	// 	OpenstackApiRequestErrors.With(prometheus.Labels{"request": operation}).Inc()
	// } else {
	// 	OpenstackOperationsLatency.With(prometheus.Labels{"request": operation}).Observe(timeTaken)
	// }
}

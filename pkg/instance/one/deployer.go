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

package one

import (
	"fmt"
	"path"
	"strings"
	"time"

	"github.com/golang/glog"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/wait"
	"github.com/megamsys/opennebula-go/compute"
	// "gitlab.com/rioos/beedi/pkg/util/exec"
	"gitlab.com/rioos/beedi/pkg/instance"
	insutil "gitlab.com/rioos/beedi/pkg/instance/util"
	"gitlab.com/rioos/beedi/pkg/util/mount"
)

type oneVmDeployer struct {
	host        instance.CloudHost
	oneProvider OneProvider
}

var _ instance.Deployer = &oneVmDeployer{}

var _ instance.DeployableInstancePlugin = &onePlugin{}

const (
	checkSleepDuration       = 1 * time.Second
	operationFinishInitDealy = 1 * time.Second
	operationFinishFactor    = 1.1
	operationFinishSteps     = 10
	vmDeployInitDealy        = 1 * time.Second
	vmDeployFactor           = 1.2
	vmDeploySteps            = 15
	vmDestroyInitDealy       = 1 * time.Second
	vmDestroyFactor          = 1.2
	vmDestroySteps           = 13
)

func (plugin *onePlugin) NewDeployer() (instance.Deployer, error) {
	one, err := getCloudProvider(plugin.host.GetCloudProvider())
	if err != nil {
		return nil, err
	}
	return &oneVmDeployer{
		host:        plugin.host,
		oneProvider: one,
	}, nil
}

func (deployer *oneVmDeployer) waitOperationFinished(instanceID string) error {
	backoff := wait.Backoff{
		Duration: operationFinishInitDealy,
		Factor:   operationFinishFactor,
		Steps:    operationFinishSteps,
	}

	var instanceStatus string
	err := wait.ExponentialBackoff(backoff, func() (bool, error) {
		var pending bool
		var err error
		pending, instanceStatus, err = deployer.oneProvider.OperationPending(instanceID)
		if err != nil {
			return false, err
		}
		return !pending, nil
	})

	if err == wait.ErrWaitTimeout {
		err = fmt.Errorf("Instance %q is %s, can't finish within the alloted time", instanceID, instanceStatus)
	}

	return err
}

func (deployer *oneVmDeployer) waitVmDeployed(nodeID, instanceID string) error {
	backoff := wait.Backoff{
		Duration: vmDeployInitDealy,
		Factor:   vmDeployFactor,
		Steps:    vmDeploySteps,
	}

	err := wait.ExponentialBackoff(backoff, func() (bool, error) {
		deployed, err := deployer.oneProvider.VmIsDeployed(nodeID, instanceID)
		if err != nil {
			return false, err
		}
		return deployed, nil
	})

	if err == wait.ErrWaitTimeout {
		err = fmt.Errorf("Instance %q failed to be deployed within the alloted time", instanceID)
	}

	return err
}

func (deployer *oneVmDeployer) buildCompute(spec *instance.Spec) *compute.VirtualMachine {
	 return &compute.VirtualMachine{
		Name:   spec.Instance.Name,
		Image: spec.Instance.One.ImageName,
		ContextMap: spec.Instance.One.Context,
		Cpu: spec.Instance.One.CPU,
		CpuCost:  spec.Instance.One.CpuCost,
		VCpu: spec.Instance.One.CPU,
		Memory: spec.Instance.One.Memory,
		MemoryCost: spec.Instance.One.MemoryCost,
		HDD: spec.Instance.One.Disk,
		HDDCost: spec.Instance.One.StorageCost,
		Region: spec.Instance.One.Region,
		Vnets:  spec.Instance.One.Networks,
	}
}

func (deployer *oneVmDeployer) Deploy(spec *instance.Spec, nodeName types.NodeName) (string, error) {
	instanceSource, err := getInstanceSource(spec)
	if err != nil {
		return "", err
	}

	instanceID := instanceSource.InstanceID

	nodeID, err := deployer.nodeServerID(nodeName)
	if err != nil {
		return "", err
	}

	if err := deployer.waitOperationFinished(instanceID); err != nil {
		return "", err
	}

	deployed, err := deployer.oneProvider.VmIsDeployed(nodeID, instanceID)
	if err != nil {
		// Log error and continue with deploy
		glog.Warningf(
			"Error checking if instance (%q) is already deployed to current instance (%q). Will continue and try deploy anyway. err=%v",
			instanceID, instanceID, err)
	}

	if err == nil && deployed {
		// Instance is already deployed to instance.
		glog.Infof("Deploy operation is successful. instance %q is already deployed to node %q.", instanceID, nodeID)
	} else {
		_, err = deployer.oneProvider.DeployVm(deployer.buildCompute(spec))
		if err == nil {
			if err = deployer.waitVmDeployed(nodeID, instanceID); err != nil {
				glog.Errorf("Error waiting for instance %q to be deployed from node %q: %v", instanceID, nodeName, err)
				return "", err
			}
			glog.Infof("Deploy operation successful: instance %q deployed to node %q.", instanceID, nodeID)
		} else {
			glog.Infof("Deploy instance %q to instance %q failed with: %v", instanceID, nodeID, err)
			return "", err
		}
	}

	// vmId, err := deployer.oneProvider.GetDeploymentVmId(nodeID, instanceID)
	// if err != nil {
	// 	glog.Infof("Can not get device path of instance %q which be deployed to node %q, failed with: %v", instanceID, nodeID, err)
	// 	return "", err
	// }

	return "", nil
}

func (deployer *oneVmDeployer) InstancesAreDeployed(specs []*instance.Spec, nodeName types.NodeName) (map[*instance.Spec]bool, error) {
	instancesDeployedCheck := make(map[*instance.Spec]bool)
	instanceSpecMap := make(map[string]*instance.Spec)
	instanceIDList := []string{}
	for _, spec := range specs {
		instanceSource, err := getInstanceSource(spec)
		if err != nil {
			glog.Errorf("Error getting instance (%q) source : %v", spec.Name(), err)
			continue
		}

		instanceIDList = append(instanceIDList, instanceSource.InstanceID)
		instancesDeployedCheck[spec] = true
		instanceSpecMap[instanceSource.InstanceID] = spec
	}

	nodeID, err := deployer.nodeServerID(nodeName)
	if err != nil {
		return instancesDeployedCheck, err
	}

	deployedResult, err := deployer.oneProvider.VmsAreDeployed(nodeID, instanceIDList)
	if err != nil {
		// Log error and continue with deploy
		glog.Errorf(
			"Error checking if Instances (%v) are already deployed to current node (%q). Will continue and try deploy anyway. err=%v",
			instanceIDList, nodeName, err)
		return instancesDeployedCheck, err
	}

	for instanceID, deployed := range deployedResult {
		if !deployed {
			spec := instanceSpecMap[instanceID]
			instancesDeployedCheck[spec] = false
			glog.V(2).Infof("InstancesAreDeployed: check instance %q (specName: %q) is no longer deployed", instanceID, spec.Name())
		}
	}
	return instancesDeployedCheck, nil
}

func (deployer *oneVmDeployer) WaitForDeploy(spec *instance.Spec, devicePath string, timeout time.Duration) (string, error) {
	// NOTE: devicePath is is path as reported by One, which may be incorrect and should not be used. See Issue #33128
	instanceSource, err := getInstanceSource(spec)
	if err != nil {
		return "", err
	}

	instanceID := instanceSource.InstanceID

	if devicePath == "" {
		return "", fmt.Errorf("WaitForDeploy failed for One vm %q: devicePath is empty.", instanceID)
	}

	ticker := time.NewTicker(checkSleepDuration)
	defer ticker.Stop()
	timer := time.NewTimer(timeout)
	defer timer.Stop()

	for {
		//	probeDeployedInstance()  //have to find the process of this method probeAttachedVolume
		select {
		case <-ticker.C:
			glog.V(5).Infof("Checking One vm %q is deployed.", instanceID)
			//	probeDeployedInstance()
			// if !deployer.oneProvider.ShouldTrustDevicePath() {
			// 	// Using the One instance ID, find the real device path (See Issue #33128)
			// 	devicePath = deployer.oneProvider.GetDevicePath(instanceID)
			// }
			exists, err := insutil.PathExists(devicePath)
			if exists && err == nil {
				glog.Infof("Successfully found deployed One vm %q at %v.", instanceID, devicePath)
				return devicePath, nil
			} else {
				// Log an error, and continue checking periodically
				glog.Errorf("Error: could not find deployed One vm %q (path: %q): %v", instanceID, devicePath, err)
			}
		case <-timer.C:
			return "", fmt.Errorf("Could not find deployed One vm %q. Timeout waiting for mount paths to be created.", instanceID)
		}
	}
}

//
// func (deployer *oneVmDeployer) GetDeviceMountPath(
// 	spec *instance.Spec) (string, error) {
// 	instanceSource, err := getInstanceSource(spec)
// 	if err != nil {
// 		return "", err
// 	}
//
// 	return makeGlobalPDName(deployer.host, instanceSource.InstanceID), nil
// }
//
// // FIXME: this method can be further pruned.
// func (deployer *oneVmDeployer) MountDevice(spec *instance.Spec, devicePath string, deviceMountPath string) error {
// 	mounter := deployer.host.GetMounter()
// 	notMnt, err := mounter.IsLikelyNotMountPoint(deviceMountPath)
// 	if err != nil {
// 		if os.IsNotExist(err) {
// 			if err := os.MkdirAll(deviceMountPath, 0750); err != nil {
// 				return err
// 			}
// 			notMnt = true
// 		} else {
// 			return err
// 		}
// 	}
//
// 	instanceSource,  err := getInstanceSource(spec)
// 	if err != nil {
// 		return err
// 	}
//
// 	options := []string{}
// 	if readOnly {
// 		options = append(options, "ro")
// 	}
// 	if notMnt {
// 		vmMounter := &mount.SafeFormatAndMount{Interface: mounter, Runner: exec.New()}
// 		mountOptions := instance.MountOptionFromSpec(spec, options...)
// 		err = vmMounter.FormatAndMount(devicePath, deviceMountPath, instanceSource.FSType, mountOptions)
// 		if err != nil {
// 			os.Remove(deviceMountPath)
// 			return err
// 		}
// 	}
// 	return nil
// }

type oneVmDestroyer struct {
	mounter     mount.Interface
	oneProvider OneProvider
}

var _ instance.Destroyer = &oneVmDestroyer{}

func (plugin *onePlugin) NewDestroyer() (instance.Destroyer, error) {
	one, err := getCloudProvider(plugin.host.GetCloudProvider())
	if err != nil {
		return nil, err
	}
	return &oneVmDestroyer{
		oneProvider: one,
	}, nil
}

func (destroyer *oneVmDestroyer) waitOperationFinished(instanceID string) error {
	backoff := wait.Backoff{
		Duration: operationFinishInitDealy,
		Factor:   operationFinishFactor,
		Steps:    operationFinishSteps,
	}

	var instanceStatus string
	err := wait.ExponentialBackoff(backoff, func() (bool, error) {
		var pending bool
		var err error
		pending, instanceStatus, err = destroyer.oneProvider.OperationPending(instanceID)
		if err != nil {
			return false, err
		}
		return !pending, nil
	})

	if err == wait.ErrWaitTimeout {
		err = fmt.Errorf("Instance %q is %s, can't finish within the alloted time", instanceID, instanceStatus)
	}

	return err
}

func (destroyer *oneVmDestroyer) waitVmDestroyed(nodeID, instanceID string) error {
	backoff := wait.Backoff{
		Duration: vmDestroyInitDealy,
		Factor:   vmDestroyFactor,
		Steps:    vmDestroySteps,
	}

	err := wait.ExponentialBackoff(backoff, func() (bool, error) {
		deployed, err := destroyer.oneProvider.VmIsDeployed(nodeID, instanceID)
		if err != nil {
			return false, err
		}
		return !deployed, nil
	})

	if err == wait.ErrWaitTimeout {
		err = fmt.Errorf("Instance %q failed to destroy within the alloted time", instanceID)
	}

	return err
}

func (destroyer *oneVmDestroyer) Destroy(deviceMountPath string, nodeName types.NodeName) error {
	instanceID := path.Base(deviceMountPath)
	// default instances name have to change
	nodes, res := destroyer.oneProvider.Nodes()
	if !res {
		return fmt.Errorf("failed to list opennebula nodes")
	}
	nodeID, err := nodes.NodeServerID(nodeName)
	if ind := strings.LastIndex(instanceID, "/"); ind >= 0 {
		nodeID = instanceID[(ind + 1):]
	}

	if err := destroyer.waitOperationFinished(instanceID); err != nil {
		return err
	}

	deployed, err := destroyer.oneProvider.VmIsDeployed(nodeID, instanceID)
	if err != nil {
		// Log error and continue with destroy
		glog.Errorf(
			"Error checking if instance (%q) is already deployed to current node (%q). Will continue and try destroy anyway. err=%v",
			instanceID, nodeName, err)
	}

	if err == nil && !deployed {
		// Instance is already destroyed from node.
		glog.Infof("destroy operation was successful. instance %q is already destroyed from node %q.", instanceID, nodeName)
		return nil
	}

	if err = destroyer.oneProvider.DestroyVm(nodeID, instanceID); err != nil {
		glog.Errorf("Error destroying instance %q from node %q: %v", instanceID, nodeName, err)
		return err
	}
	if err = destroyer.waitVmDestroyed(nodeID, instanceID); err != nil {
		glog.Errorf("Error waiting for instance %q to destroy from node %q: %v", instanceID, nodeName, err)
		return err
	}
	glog.Infof("destroyed instance %q from node %q", instanceID, nodeName)
	return nil
}

// func (destroyer *oneVmDestroyer) UnmountDevice(deviceMountPath string) error {
// 	return insutil.UnmountPath(deviceMountPath, destroyer.mounter)
// }

func (deployer *oneVmDeployer) nodeServerID(nodeName types.NodeName) (string, error) {
	nodes, res := deployer.oneProvider.Nodes()
	if !res {
		return "", fmt.Errorf("failed to list openstack instances")
	}
	nodeID, err := nodes.NodeServerID(nodeName)
	if err != nil {
		return "", err
	}
	if ind := strings.LastIndex(nodeID, "/"); ind >= 0 {
		nodeID = nodeID[(ind + 1):]
	}
	return nodeID, nil
}

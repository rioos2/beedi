/*
Copyright 2017 The Rioos Authors.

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
	"errors"
	"fmt"
	// "os"
	// "path"
	"strings"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	// "k8s.io/apimachinery/pkg/api/resource"
	// metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	// "gitlab.com/rioos/beedi/pkg/util/exec"
	// "k8s.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/pkg/util/mount"
	// "gitlab.com/rioos/beedi/pkg/util/strings"
	"gitlab.com/rioos/beedi/pkg/cloudprovider"
	"github.com/megamsys/opennebula-go/compute"
	"gitlab.com/rioos/beedi/pkg/util/keymutex"

	"gitlab.com/rioos/beedi/pkg/cloudprovider/providers/oned"
	"gitlab.com/rioos/beedi/pkg/instance"
	// "gitlab.com/rioos/beedi/pkg/instance/util"
	// "gitlab.com/rioos/beedi/pkg/instance/util/cloudhelper"
)

// This is the primary entrypoint for instance plugins.
func ProbeInstancePlugins() []instance.CloudPlugin {
	return []instance.CloudPlugin{&onePlugin{}}
}

type OneProvider interface {
	// instanceID replaced as nodeID have see instanceID feature
	DeployVm(*compute.VirtualMachine) (string, error)
	DestroyVm(nodeID, instanceID string) error
	// DeleteInstance(instanceID string) error
	// CreateInstance(name string, size int, vtype, availability string, tags *map[string]string) (string, string, error)
	GetDevicePath(instanceID string) string
	NodeServerID() (string, error)
	// GetDeploymentVmId(nodeID, instanceID string) (string, error)
	OperationPending(diskName string) (bool, string, error)
	VmIsDeployed(nodeID, instanceID string) (bool, error)
	VmsAreDeployed(nodeID string, instanceIDs []string) (map[string]bool, error)
	// ShouldTrustDevicePath() bool
	Nodes() (cloudprovider.Nodes, bool)
}

type onePlugin struct {
	host instance.CloudHost
	// Guarding SetUp and TearDown operations
	instanceLocks keymutex.KeyMutex
}

var _ instance.CloudPlugin = &onePlugin{}
var _ instance.DeletableInstancePlugin = &onePlugin{}

const (
	oneCloudPluginName = "rioos/one"
)

func (plugin *onePlugin) Init(host instance.CloudHost) error {
	plugin.host = host
	plugin.instanceLocks = keymutex.NewKeyMutex()
	return nil
}

func (plugin *onePlugin) GetPluginName() string {
	return oneCloudPluginName
}

func (plugin *onePlugin) GetInstanceName(spec *instance.Spec) (string, error) {
	instanceSource, err := getInstanceSource(spec)
	if err != nil {
		return "", err
	}

	return instanceSource.InstanceID, nil
}


func (plugin *onePlugin) CanSupport(spec *instance.Spec) bool {
	return (spec.Instance != nil && spec.Instance.One != nil)
}

func (plugin *onePlugin) RequiresRemount() bool {
	return false
}

func (plugin *onePlugin) SupportsMountOption() bool {
	return true

}
func (plugin *onePlugin) SupportsBulkInstanceVerification() bool {
	return false
}

// func (plugin *onePlugin) NewDeleter(spec *instance.Spec) (instance.Deleter, error) {
// 	return plugin.newDeleterInternal(spec, &OneVmUtil{})
// }
//
// func (plugin *onePlugin) newDeleterInternal(spec *instance.Spec, manager onedManager) (instance.Deleter, error) {
// 	return &oneInstanceDeleter{
// 		&oneInstance{
// 			insName: spec.Name(),
// 			manager: manager,
// 			plugin:  plugin,
// 		}}, nil
// }

func getCloudProvider(cloudProvider cloudprovider.Interface) (OneProvider, error) {
	if cprovider, ok := cloudProvider.(*oned.Opennebula); ok && cprovider != nil {
		return cprovider, nil
	}
	return nil, fmt.Errorf("wrong cloud type")
}

func (plugin *onePlugin) getCloudProvider() (OneProvider, error) {
	cprovider := plugin.host.GetCloudProvider()
	if cprovider == nil {
		glog.Errorf("Cloud provider not initialized properly")
		return nil, errors.New("Cloud provider not initialized properly")
	}

	switch cprovider := cprovider.(type) {
	case *oned.Opennebula:
		return cprovider, nil
	default:
		return nil, errors.New("Invalid cloud provider: expected Opennebula.")
	}
}

func (plugin *onePlugin) ConstructInstanceSpec(assembly *v1.Assembly) (*instance.Spec, error) {
	asmFac := assembly.Spec.AssemblyFactory
	oneInstance := &v1.Instance{
		InstanceID: assembly.Status.InstanceID,
		Name: assembly.Name,
		InstanceSource: v1.InstanceSource{
			One: &v1.OneInstanceSource{
				ImageName: asmFac.Plan.GetImageName(),
				Labels: map[string]string{"ASSEMBLY_NAME": assembly.Name},
				Context: map[string]string{"ASSEMBLY_ID": assembly.Id},
				StorageType: asmFac.Properties.StorageType,
				CPU: asmFac.ComponentCollection.Flavor.CPU,
				Memory: asmFac.ComponentCollection.Flavor.Memory,
				Disk: asmFac.ComponentCollection.Flavor.Disk,
				MemoryCost: asmFac.ComponentCollection.Flavor.Prices.Match("ram_cost_hour"),
				CpuCost: asmFac.ComponentCollection.Flavor.Prices.Match("cpu_cost_hour"),
				StorageCost: getStorageCost(asmFac.ComponentCollection.Flavor.Prices, asmFac.Properties.StorageType),
				Region: asmFac.Properties.Region,
				Networks: networkMap(asmFac.ComponentCollection.Networks),
			},
		},
	}
	return instance.NewSpecFromInstance(oneInstance), nil
}

func networkMap(net v1.Networks) map[string]string {
	 return map[string]string{
		 v1.PRIVATE_IPV4: net.PrivateIPV4,
		 v1.PRIVATE_IPV6: net.PrivateIPV6,
		 v1.PUBLIC_IPV4: net.PublicIPV4,
		 v1.PUBLIC_IPV6: net.PublicIPV6,
	 }
}

func getStorageCost(price v1.JsonPairs, stype string) string {
  if strings.ToLower(stype) == "ssd" {
    return price.Match(v1.SSD_HOURLY_COST)
	}
	return price.Match(v1.HDD_HOURLY_COST)
}

//
// // Abstract interface to PD operations.
// type onedManager interface {
// 	// // Attaches the disk to the kubelet's host machine.
// 	DeployVm(deployer *oneInstanceDeployer, globalPDPath string) error
// 	// Detaches the disk from the kubelet's host machine.
// 	DestroyVm(destroy *oneInstanceDeployer) error
// 	// Creates a instance
// 	// CreateInstance(provisioner *oneInstanceProvisioner) (instanceID string, instanceSizeGB int, labels map[string]string, err error)
// 	// Deletes a instance
//   // DeleteInstance(deleter *oneInstanceDeleter) error
// }
//
// var _ instance.Deployer = &oneInstanceDeployer{}
//
// type oneInstanceDeployer struct {
// 	*oneInstance
// 	fsType             string
// 	readOnly           bool
// }
//
//
// // cinderPersistentDisk instances are disk resources provided by C3
// // that are attached to the kubelet's host machine and exposed to the pod.
// type oneInstance struct {
// 	insName string
// 	assemblyUID  types.UID
// 	// Unique identifier of the instance, used to find the disk resource in the provider.
// 	pdName string
// 	// Filesystem type, optional.
// 	fsType string
// 	// Specifies whether the disk will be attached as read-only.
// 	readOnly bool
// 	// Utility interface that provides API calls to the provider to attach/detach disks.
// 	manager onedManager
//
// 	plugin             *onePlugin
// 	//instance.MetricsNil
// }
//

// func (cd *oneInstance) GetPath() string {
// 	name := oneInstancePluginName
// 	return cd.plugin.host.GetPodInstanceDir(cd.assemblyUID, strings.EscapeQualifiedNameForDisk(name), cd.insName)
// }

// type oneInstanceDestroyer struct {
// 	*oneInstance
// }
//
// var _ instance.Destroyer = &oneInstanceDestroyer{}
//
// func (c *oneInstanceDestroyer) TearDown() error {
// 	return nil
// }
//
// // Unmounts the bind mount, and detaches the disk only if the PD
// // resource was the last reference to that disk on the kubelet.
// func (c *oneInstanceDestroyer) TearDownAt(dir string) error {
// 	return nil
// }

// type oneInstanceDeleter struct {
// 	*oneInstance
// }
//
// var _ instance.Deleter = &oneInstanceDeleter{}
//
// func (r *oneInstanceDeleter) GetPath() string {
// 	name := oneInstancePluginName
// 	return r.plugin.host.GetPodInstanceDir(r.assemblyUID, strings.EscapeQualifiedNameForDisk(name), r.insName)
// }
//
// func (r *oneInstanceDeleter) Delete() error {
// 	return r.manager.DeleteInstance(r)
// }

// type oneInstanceProvisioner struct {
// 	*oneInstance
// 	options instance.InstanceOptions
// }
//
// var _ instance.Provisioner = &oneInstanceProvisioner{}
//
// func (c *oneInstanceProvisioner) Provision() (*v1.PersistentInstance, error) {
// 	// if !instance.AccessModesContainedInAll(c.plugin.GetAccessModes(), c.options.PVC.Spec.AccessModes) {
// 	// 	return nil, fmt.Errorf("invalid AccessModes %v: only AccessModes %v are supported", c.options.PVC.Spec.AccessModes, c.plugin.GetAccessModes())
// 	// }
//
// 	instanceID, sizeGB, labels, err := c.manager.CreateInstance(c)
// 	if err != nil {
// 		return nil, err
// 	}
//
// 	pv := &v1.PersistentInstance{}
// 	// 	ObjectMeta: metav1.ObjectMeta{
// 	// 		Name:   c.options.PVName,
// 	// 		Labels: labels,
// 	// 		Annotations: map[string]string{
// 	// 			instancehelper.InstanceDynamicallyCreatedByKey: "cinder-dynamic-provisioner",
// 	// 		},
// 	// 	},
// 	// 	Spec: v1.PersistentInstanceSpec{
// 	// 		PersistentInstanceReclaimPolicy: c.options.PersistentInstanceReclaimPolicy,
// 	// 		AccessModes:                   c.options.PVC.Spec.AccessModes,
// 	// 		Capacity: v1.ResourceList{
// 	// 			v1.ResourceName(v1.ResourceStorage): resource.MustParse(fmt.Sprintf("%dGi", sizeGB)),
// 	// 		},
// 	// 		PersistentInstanceSource: v1.PersistentInstanceSource{
// 	// 			Cinder: &v1.CinderInstanceSource{
// 	// 				InstanceID: instanceID,
// 	// 				FSType:   "ext4",
// 	// 				ReadOnly: false,
// 	// 			},
// 	// 		},
// 	// 	},
// 	// }
// 	// if len(c.options.PVC.Spec.AccessModes) == 0 {
// 	// 	pv.Spec.AccessModes = c.plugin.GetAccessModes()
// 	// }
//
// 	return pv, nil
// }

func getInstanceSource(spec *instance.Spec) (*v1.OneInstanceSource, error) {
	if spec.Instance != nil && spec.Instance.One != nil {
		return spec.Instance.One, nil
	}
	return nil, fmt.Errorf("Spec does not reference a One instance type")
}

/*Copyright (c) 2018 Rio Advancement Inc.*/

package assembly

import (
	"fmt"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

func (aj *AssemblyJob) ProvisionableContainer() (rioruntime.Containers, error) {
	runtime, err := aj.FindPluginByType(rioruntime.CONTAINER)
	if err != nil {
		return nil, err
	}
	if container, ok := runtime.(rioruntime.Containers); ok {
		return container, nil
	}
	return nil, fmt.Errorf("could not convert to container runtime")
}

func (aj *AssemblyJob) deployAssemblyContainer(assembly *corev1.Assembly) error {
	var instance_id string
	provisioner, err := aj.ProvisionableContainer()
	if err != nil {
		return err
	}
	netLabels := make([]rioruntime.Network, 0)
	if len(assembly.Spec.Endpoints.Subsets.Addresses) == 0 {
		netLabels, err = aj.addNewNetwork(assembly)
		if err != nil {
			return err
		}
	}

	config := converter.NewContainer().ConvertAssemblyToContainer(assembly, netLabels)
	config.Object.Secrets = []corev1.Secret{}
	config.Object.BackOff = &flowcontrol.Backoff{}
	instanceId, err := provisioner.CreateContainer(config)
	if err != nil {
		glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("failed to create container %s on %s  : %v", assembly.Name, instanceId.Type, err), "red", "", "bold"))
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = err.Error()
		// return err
	} else {
		instance_id = instanceId.ID
		assembly.Metadata[corev1.RioosInstanceID] = instanceId.ID
		assembly.Status.Phase = corev1.AssemblyRunning
		assembly.Status.Reason = "assembly created successfully"
		glog.V(4).Infof("conatiner created Successfully %v", instanceId.ID)
	}
	if instance_id != "" || len(config.Volumes) > 0 {
		// update vmid assembly instance_id field
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("failed to update assembly %s  internalID %s : %v", assembly.Name, instanceId.ID, err)
		}
	}

	err = aj.updateAssemblyStatus(assembly, nil)
	if err != nil {
		glog.V(4).Infof("failed to update assembly %s status %v : %v", assembly.Name, corev1.AssemblyBooting, err)
	}

	return err
}

func (aj *AssemblyJob) containerLifeCycle(assembly *corev1.Assembly, action v1.ActionType) error {
	return fmt.Errorf("not implemented")
}

func (aj *AssemblyJob) containerRemove(assembly *corev1.Assembly) error {
	glog.V(4).Infof("container remove process start (%s) ", assembly.Name)

	instanceid := assembly.InstanceID()
	if instanceid == "" {
		return fmt.Errorf("cloud not process with empty instanceid")
	}
	in := rioruntime.InstanceID{
		ID:   instanceid,
		Type: assembly.InstanceType(),
	}

	provisioner, err := aj.ProvisionableContainer()
	if err != nil {
		return err
	}

	return provisioner.DeleteContainer(in)
}

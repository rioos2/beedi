/*Copyright (c) 2018 Rio Advancement Inc.*/

package assembly

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/alerts"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
	buildutil "gitlab.com/rioos/beedi/pkg/build/util"
	alertevents "gitlab.com/rioos/beedi/pkg/events/alerts"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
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

func (aj *AssemblyJob) getLatestBuildImage(factory_id string) (string, error) {
	buildConfig, err := aj.aranClient.BuildV1().BuildConfigs().GetByAssemblyFactory(factory_id)
	if err != nil {
		return "", err
	}
	build, err := aj.getLatestBuild(buildConfig.Id)
	if err != nil {
		return "", err
	}
	imageMark, err := aj.getLatestImageMark(build)
	if err != nil {
		return "", err
	}

	return imageMark.Image.DockerImageReference, nil
}

func (aj *AssemblyJob) getLatestBuild(configId string) (*buildapi.Build, error) {
	buildList, err := aj.aranClient.BuildV1().Builds().ListByConfig(configId, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	var latestBuild *buildapi.Build
	var latest time.Time
	for _, item := range buildList.Items {
		if buildutil.IsBuildComplete(&item) {
			t := item.GetBuildReadyTime()
			if latest.Before(t) {
				latestBuild = &item
				latest = t
			}
		}
	}
	if latestBuild == nil {
		return nil, fmt.Errorf("Build under processing")
	}
	return latestBuild, nil
}

func (aj *AssemblyJob) getLatestImageMark(build *buildapi.Build) (*buildapi.ImageMark, error) {
	marksList, err := aj.aranClient.BuildV1().ImageMarks("").List(build.Id, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	var latestImage *buildapi.ImageMark
	var latest int64
	for _, item := range marksList.Items {
		// TODO: find latest image based on Generation values
		if item.Tag.Generation != nil && latest <= *item.Tag.Generation {
			latestImage = &item
			latest = *item.Tag.Generation
		}
	}
	if latestImage == nil {
		return nil, fmt.Errorf("Build under processing")
	}
	return latestImage, nil
}

func (aj *AssemblyJob) deployBlockchainApplication(assembly *corev1.Assembly) error {
	var instance_id string
	provisioner, err := aj.ProvisionableContainer()
	if err != nil {
		return err
	}

	imageName, err := aj.getLatestBuildImage(assembly.ParentId())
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

	config := converter.NewContainer().ConvertAssemblyToContainer(assembly, netLabels, imageName)
	config.Object.Secrets = []corev1.Secret{}
	config.Object.BackOff = &flowcontrol.Backoff{}
	instanceId, err := provisioner.CreateContainer(config)
	if err != nil {
		glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("Failed to create container %s on %s  : %v", assembly.Name, instanceId.Type, err), "red", "", "bold"))
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = "ContainerCreateFailed"
		assembly.Status.Message = err.Error()
		return err
	} else {
		instance_id = instanceId.ID
		assembly.Metadata[corev1.RioosInstanceID] = instanceId.ID
		assembly.Status.Phase = corev1.AssemblyRunning
		assembly.Status.Reason = "ContainerCreatedSuccessfully"
		glog.V(4).Infof("Conatiner created successfully %v", instanceId.ID)
	}

	if instance_id != "" || len(config.Volumes) > 0 {
		// update vmid assembly instance_id field
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("Failed to update assembly %s  internalID %s : %v", assembly.Name, instanceId.ID, err)
		}
	}

	err = aj.updateAssemblyStatus(assembly, nil)
	if err != nil {
		glog.V(4).Infof("Failed to update assembly %s status %v : %v", assembly.Name, corev1.AssemblyFailed, err)
	}

	return err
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
	imageName := assembly.ContainerImageName()
	config := converter.NewContainer().ConvertAssemblyToContainer(assembly, netLabels, imageName)
	config.Object.Secrets = []corev1.Secret{}
	config.Object.BackOff = &flowcontrol.Backoff{}
	instanceId, err := provisioner.CreateContainer(config)
	if err != nil {
		glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("Failed to create container %s on %s  : %v", assembly.Name, instanceId.Type, err), "red", "", "bold"))
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = "ContainerCreateFailed"
		assembly.Status.Message = err.Error()
		return err
	} else {
		instance_id = instanceId.ID
		assembly.Metadata[corev1.RioosInstanceID] = instanceId.ID
		assembly.Metadata[corev1.RioosMachineVNCHost] = aj.nodeIP
		assembly.Metadata[corev1.RioosMachineVNCPort] = strconv.Itoa(int(aj.nodePort))
		assembly.Status.Phase = corev1.AssemblyRunning
		assembly.Status.Reason = "ContainerCreatedSuccessfully"
		glog.V(4).Infof("Conatiner created successfully %v", instanceId.ID)

		account, err := aj.getUserAccount(assembly.GetAccount())
		if err != nil {
			return err
		}
		event := alerts.NewAlertEvent(assembly.Id, assembly.Kind)
		event.Email = account.Email
		if eventErr := event.EventNotify("", alertevents.RUNNING); eventErr == nil {
			fmt.Printf("\nEvent notify OK\n")
		}
		event.Metadata = map[string]string{
			constants.IMAGE_NAME: assembly.GetImageName(),
			// constants.INSTANCE_TYPE: assembly.ProvisionerType(),
		}
	}
	if instance_id != "" || len(config.Volumes) > 0 {
		// update vmid assembly instance_id field
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("Failed to update assembly %s  internalID %s : %v", assembly.Name, instanceId.ID, err)
		}
	}

	err = aj.updateAssemblyStatus(assembly, nil)
	if err != nil {
		glog.V(4).Infof("Failed to update assembly %s status %v : %v", assembly.Name, corev1.AssemblyFailed, err)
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
	netLabels, err := aj.assemblyToNetworkMap(assembly)
	if err != nil {
		return err
	}

	config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels, make(map[string]string, 0))
	if err != nil {
		return err
	}

	if err := aj.removeNetworks(assembly, config.NetworkMap); err != nil {
		glog.V(4).Infof("Failed to remove network (%s)  err: %v", assembly.Name, err)
	}

	if !assembly.IsConditionTrue(corev1.HypervisorReady) || assembly.IsConditionTrue(corev1.AssemblyHypervisorRemove) {
		glog.V(4).Infof("No operation need for deletion container (%s) ", assembly.Name)
		return nil
	}

	return provisioner.DeleteContainer(in)
}

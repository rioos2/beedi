/*Copyright (c) 2018 Rio Advancement Inc.*/

package assembly

import (
	"fmt"
	"github.com/golang/glog"
	buildapi "gitlab.com/rioos/beedi/pkg/apis/build/v1"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
	buildutil "gitlab.com/rioos/beedi/pkg/build/util"
	constants "gitlab.com/rioos/beedi/pkg/events/utils"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	events "gitlab.com/rioos/beedi/pkg/nodelet/events"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"

	"strconv"
	"strings"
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
	marksRef, err := aj.aranClient.BuildV1().ImageReferences("").GetByConfig(buildConfig.Id, metav1.GetOptions{})

	if err != nil {
		return "", err
	}

	latest := fmt.Sprintf("%s:%s", marksRef.Status.DockerImageRepository, imageMark.Tag.Name)

	return latest, nil
}

func (aj *AssemblyJob) getLatestBuild(configId string) (*buildapi.Build, error) {
	build, err := aj.aranClient.BuildV1().Builds().GetByConfig(configId, metav1.ListOptions{})
	if err != nil {
		return nil, err
	}
	var latestBuild *buildapi.Build

	if buildutil.IsBuildComplete(build) {
		latestBuild = build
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

	netLabels, err := aj.updateNetwork(assembly)
	if err != nil {
		return err
	}
	config := converter.NewContainer().ConvertAssemblyToContainer(assembly, netLabels, imageName)
	config.Object.Secrets = []corev1.Secret{}
	config.Object.BackOff = &flowcontrol.Backoff{}

	if !aj.assemblyIsTerminated(assembly) {
		// Wait for volumes to attach/mount
		if err := aj.volumeManager.WaitForAttachAndMount(assembly); err != nil {
			aj.eventRecorder.Eventf(assembly, nil, corev1.EventTypeWarning, events.FailedMountVolume, "Unable to mount volumes for pod %q: %v", format.Assembly(assembly), err)
			glog.Errorf("Unable to mount volumes for assembly %q: %v; skipping assembly", format.Assembly(assembly), err)
			return err
		}
	}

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
		assembly.Status.Reason = "ContainerRunningSuccessfully"
		account, errr := aj.getUserAccount(assembly.GetAccount())
		if errr == nil {
			var labels = map[string]string{
				constants.VERTNAME:   assembly.Name,
				constants.CATEGORY:   assembly.ProvisionerType(),
				constants.IMAGE_NAME: assembly.GetImageName(),
				constants.USERMAIL:   account.Email,
				constants.USERNAME:   fmt.Sprintf("%s %s", account.FirstName, account.LastName),
			}
			glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("Container running successfully %s/%v", assembly.Name, instance_id), "cyan", "", "bold"))
			aj.eventRecorder.Eventf(assembly, labels, corev1.EventTypeNormal, events.ContainerRunning, "Container running successfully (%s) in (%s) ", assembly.Name, assembly.Region())
		}
	}

	if instance_id != "" || len(config.Volumes) > 0 {
		// update vmid assembly instance_id field
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("Failed to update assembly %s  internalID %s : %v", assembly.Name, instanceId.ID, err)
		}
	}

	aj.updateAssemblyStatus(assembly, nil)

	return err
}

func (aj *AssemblyJob) deployAssemblyContainer(assembly *corev1.Assembly) error {
	var instance_id string
	provisioner, err := aj.ProvisionableContainer()
	if err != nil {
		return err
	}

	netLabels, err := aj.updateNetwork(assembly)
	if err != nil {
		return err
	}

	if !aj.assemblyIsTerminated(assembly) {
		// Wait for volumes to attach/mount
		if err := aj.volumeManager.WaitForAttachAndMount(assembly); err != nil {
			aj.eventRecorder.Eventf(assembly, nil, corev1.EventTypeWarning, events.FailedMountVolume, "Unable to mount volumes for pod %q: %v", format.Assembly(assembly), err)
			glog.Errorf("Unable to mount volumes for assembly %q: %v; skipping assembly", format.Assembly(assembly), err)
			return err
		}
	}

	imageName := assembly.ContainerImageName()
	config := converter.NewContainer().ConvertAssemblyToContainer(assembly, netLabels, imageName)
	config.Object.Secrets = []corev1.Secret{}
	config.Object.BackOff = &flowcontrol.Backoff{}
	instanceId, err := provisioner.CreateContainer(config)

	finalCond := &corev1.AssemblyCondition{
		ConditionType: corev1.HypervisorReady,
		Status:        corev1.ConditionTrue,
	}

	if err != nil {
		glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("Failed to create container %s on %s  : %v", assembly.Name, instanceId.Type, err), "red", "", "bold"))
		errmsg := err.Error()
		assembly.Status.Phase = corev1.AssemblyFailed
		assembly.Status.Reason = "ContainerCreateFailed"
		assembly.Status.Message = errmsg
		finalCond.Status = corev1.ConditionFalse
		finalCond.Message = errmsg
		if strings.Contains(errmsg, corev1.ErrContainerRetry.Error()) {
			finalCond.ConditionType = corev1.ErrContainerRedeploy
			finalCond.Status = corev1.ConditionTrue
			finalCond.Message = errmsg
			assembly.Status.Message = errmsg
		}
		if strings.Contains(errmsg, corev1.ErrContainerNeverRetry.Error()) {
			finalCond.ConditionType = corev1.ErrContainerNeverRedeploy
			finalCond.Status = corev1.ConditionTrue
			finalCond.Message = errmsg
			assembly.Status.Message = errmsg
		}
		aj.eventRecorder.Eventf(assembly, nil, corev1.EventTypeNormal, events.FailedToCreateContainer, "Container (%s) is not deploying in (%s)", assembly.Name, assembly.Region())
	} else {
		glog.V(4).Infof("Conatiner created successfully %v", instanceId.ID)
		instance_id = instanceId.ID
		assembly.Metadata[corev1.RioosInstanceID] = instanceId.ID
		assembly.Metadata[corev1.RioosMachineVNCHost] = aj.nodeIP
		assembly.Metadata[corev1.RioosMachineVNCPort] = strconv.Itoa(int(aj.nodePort))
		assembly.Status.Phase = corev1.AssemblyRunning
		assembly.Status.Reason = "ContainerRunningSuccessfully"
		finalCond.Status = corev1.ConditionTrue

		account, errr := aj.getUserAccount(assembly.GetAccount())
		if errr == nil {
			var labels = map[string]string{
				constants.VERTNAME:   assembly.Name,
				constants.CATEGORY:   assembly.ProvisionerType(),
				constants.IMAGE_NAME: assembly.GetImageName(),
				constants.USERMAIL:   account.Email,
				constants.USERNAME:   fmt.Sprintf("%s %s", account.FirstName, account.LastName),
			}
			glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("Container running successfully %s/%v", assembly.Name, instance_id), "cyan", "", "bold"))
			aj.eventRecorder.Eventf(assembly, labels, corev1.EventTypeNormal, events.ContainerRunning, "Container running successfully (%s) in (%s) ", assembly.Name, assembly.Region())
		} else {
			glog.V(4).Info("Failed to get account information from assembly %s err:%v", account.Name, errr)
		}
	}
	if instance_id != "" || len(config.Volumes) > 0 {
		// update vmid assembly instance_id field
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("Failed to update assembly %s  internalID %s : %v", assembly.Name, instanceId.ID, err)
		}
	}

	aj.updateAssemblyStatus(assembly, finalCond)

	return err
}

// Returns true if assembly is in the terminated state ("Failed" or "Succeeded").
func (aj *AssemblyJob) assemblyIsTerminated(assembly *corev1.Assembly) bool {
	// If there is no cached status, use the status from the
	// apiserver. This is useful if nodelet has recently been
	// restarted.
	status := assembly.Status
	return status.Phase == corev1.AssemblyFailed || status.Phase == corev1.AssemblyTerminating || assembly.DeletionTimestamp != nil
}

func (aj *AssemblyJob) containerLifeCycle(assembly *corev1.Assembly, action v1.ActionType) error {
	return fmt.Errorf("not implemented")
}

func (aj *AssemblyJob) containerRemove(assembly *corev1.Assembly) error {
	glog.V(4).Infof("container remove process start (%s) ", assembly.Name)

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

	provisioner, err := aj.ProvisionableContainer()
	if err != nil {
		return err
	}

	instanceid := assembly.InstanceID()
	if instanceid == "" {
		glog.Warningf("cloud not process with empty instanceid")
		return nil
	}

	in := rioruntime.InstanceID{
		ID:   instanceid,
		Type: assembly.InstanceType(),
	}

	if !assembly.IsConditionTrue(corev1.HypervisorReady) || assembly.IsConditionTrue(corev1.AssemblyHypervisorRemove) {
		glog.V(4).Infof("No operation need for deletion container (%s) ", assembly.Name)
		return nil
	}

	cond := &corev1.AssemblyCondition{
		ConditionType: corev1.AssemblyHypervisorRemove,
		Status:        corev1.ConditionFalse,
	}

	err = provisioner.DeleteContainer(in)
	if err != nil {
		msg := fmt.Sprintf("Failed to remove container (%s). err: (%v)", assembly.Name, err)
		glog.V(4).Infof(msg)
		cond.Reason = "HypervisorRemoveFailed"
		cond.Message = msg
	} else {
		glog.Warningf("Container (%s) removed. There may remain volumes of the container", assembly.Name)
		cond.Reason = corev1.ReasonHypervisorRemoveOK
		cond.Message = fmt.Sprintf("Removed container (%s)", assembly.Name)
		cond.Status = corev1.ConditionTrue
	}

	aj.updateAssemblyStatus(assembly, cond)

	return nil
}

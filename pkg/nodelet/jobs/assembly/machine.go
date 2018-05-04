/*Copyright (c) 2018 Rio Advancement Inc.*/

package assembly

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	pp "gitlab.com/rioos/beedi/pkg/beautify"
	converter "gitlab.com/rioos/beedi/pkg/nodelet/converters"
	events "gitlab.com/rioos/beedi/pkg/nodelet/events"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	riovolume "gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
)

const (
	defaultISODirver = "ide"
)

func (aj *AssemblyJob) ProvisionableMachineVolume() (rioruntime.VolumeInterface, error) {
	runtime, err := aj.FindPluginByType(rioruntime.MACHINE)
	if err != nil {
		return nil, err
	}
	if machine, ok := runtime.(rioruntime.VolumeInterface); ok {
		return machine, nil
	}
	return nil, fmt.Errorf("Unsupported volume runtime (%s), supported are [%s]. Refer %s", rioruntime.MACHINE, strings.Join(corev1.PlanCategories, ", "), apihelpers.RioOSDefaultIntallManager)
}

func (aj *AssemblyJob) deployAssemblyMachine(assembly *corev1.Assembly) error {
	glog.V(4).Infof("Deploying machine for assembly (%s)", assembly.Name)
	var err error
	networkMap := make([]rioruntime.Network, 0)
	labels := make(map[string]string, 0)
	if len(assembly.Spec.Endpoints.Subsets.Addresses) == 0 {

		networkMap, err = aj.addNewNetwork(assembly)
		if err != nil {
			return err
		}
		aj.eventRecorder.Eventf(assembly, corev1.EventTypeNormal, events.AddNewNetwork, "An ipaddress %s added for digital cloud %s", networkMap[0].IP, assembly.Name)

	}

	if err := aj.setNewVNCPortInAssembly(assembly); err != nil {
		return err
	}

	provisioner, err := aj.ProvisionableMachine()
	if err != nil {
		return err
	}
	account, err := aj.getUserAccount(assembly.GetAccount())
	if err != nil {
		return err
	}
	// For Gulpd user authendication token
	labels[corev1.USER_EMAIL] = account.Email
	labels[corev1.USER_PASSWORD] = account.ApiKey
	labels[corev1.USER_SECRET] = aj.globalGlupSecret
	config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, networkMap, labels)
	if err != nil {
		return err
	}

	if err := aj.createContextISO(assembly, config); err != nil {
		glog.V(4).Infof("Failed to create machine context iso (%s) : %v", assembly.Name, err)
	}
	scond := &corev1.AssemblyCondition{
		ConditionType: corev1.AssemblyStorageReady,
		Status:        corev1.ConditionTrue,
	}

	config.Object.Secrets = []corev1.Secret{}
	config.Object.BackOff = &flowcontrol.Backoff{}
	if !assembly.IsConditionTrue(corev1.AssemblyStorageReady) || len(assembly.Spec.Volumes) == 0 {
		aj.eventRecorder.Eventf(assembly, corev1.EventTypeNormal, events.PullingImage, "A copy of %s image created in the storage for %s", assembly.GetImageName(), assembly.Name)
		err = aj.createPrimaryVolume(assembly, config)
		if err != nil {
			scond.Status = corev1.ConditionFalse
			if err := aj.updateAssemblyStatus(assembly, scond); err != nil {
				glog.V(4).Infof("Failed to update assembly %s condition %v : %v", assembly.Name, scond.ConditionType, err)
			}
			return err
		}
		aj.eventRecorder.Eventf(assembly, corev1.EventTypeNormal, events.PulledImage, "Copied %s image to the storage %s successfully.", assembly.GetImageName(), assembly.Name)
	}

	if err := aj.updateAssemblyStatus(assembly, scond); err != nil {
		glog.V(4).Infof("Failed to update assembly %s status %v : %v", assembly.Name, scond.ConditionType, err)
	}

	finalCond := &corev1.AssemblyCondition{
		ConditionType: corev1.HypervisorReady,
		Status:        corev1.ConditionTrue,
	}

	aj.eventRecorder.Eventf(assembly, corev1.EventTypeNormal, events.InstanceCreating, "Initiating digital cloud (%s) deployment in (%s)", assembly.Name, assembly.Region())
	vmid, err := provisioner.CreateMachine(config)
	if err != nil {
		glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("Failed to create machine %s on %s  : %v", assembly.Name, vmid, err), "red", "", "bold"))
		finalCond.Status = corev1.ConditionFalse
		finalCond.Reason = err.Error()
		aj.eventRecorder.Eventf(assembly, corev1.EventTypeNormal, events.InstanceFailed, "Digital cloud (%s) is deploying in (%s)", assembly.Name, assembly.Region())

	} else {
		finalCond.Status = corev1.ConditionTrue
		aj.instanceIDs[assembly.Id] = vmid
		assembly.Metadata[corev1.RioosInstanceID] = vmid
		glog.V(4).Infof(pp.Colorfy(fmt.Sprintf("Machine created successfully %s/%v", assembly.Name, vmid), "cyan", "", "bold"))
		aj.eventRecorder.Eventf(assembly, corev1.EventTypeNormal, events.InstanceCreated, "Failed to create digital cloud (%s) in (%s), attempted schedule in (%s). Reason: %v", assembly.Name, assembly.Region(), assembly.NodeName(), err)
	}

	if vmid != "" {
		// update vmid assembly instance_id field
		if err := aj.updateAssembly(assembly); err != nil {
			glog.V(4).Infof("Failed to update assembly %s  internalID %s : %v", assembly.Name, vmid, err)
		}
	}
	cachedAssembly, _ := aj.getAssembly(assembly.Id)
	glog.V(4).Infof("Failed to get assembly from api server : %#v", cachedAssembly)

	if err := aj.updateAssemblyStatus(assembly, finalCond); err != nil {
		glog.V(4).Infof("Failed to update assembly %s status %v : %v", assembly.Name, assembly.Status.Phase, err)
	}
	cachedAssembly, _ = aj.getAssembly(assembly.Id)
	glog.V(4).Infof("Failed to get assembly from api server : %#v", cachedAssembly)

	return err
}

func (aj *AssemblyJob) createPrimaryVolume(assembly *corev1.Assembly, config *rioruntime.MachineConfig) error {
	storageArgs := make(map[string]string, 0)
	provisioner, err := aj.ProvisionableMachineVolume()
	if err != nil {
		return err
	}

	glog.V(4).Infof("Primary disk creating for assembly (%s)", assembly.Name)
	cond := &corev1.AssemblyCondition{
		ConditionType: corev1.ImageNotCloned,
		Status:        corev1.ConditionFalse,
	}
	vol, spool, volErr := provisioner.CreatePrimaryVolume(config)

	if volErr == riovolume.ErrImageNotFound {
		cond := corev1.AssemblyCondition{
			ConditionType: corev1.ImageNotFound,
			Status:        corev1.ConditionFalse,
		}
		assembly.Status.Conditions = append(assembly.Status.Conditions, cond)
	} else {
		assembly.Status.RemoveCondition(corev1.ImageNotFound)
	}

	if volErr != nil {
		msg := fmt.Sprintf("Failed to create digital cloud (%s) volume (%s) err: [%v]", assembly.Name, assembly.GetImageName(), volErr)
		glog.V(4).Infof(msg)
		cond.Reason = "VolumeCreateFailed"
		cond.Message = msg
	} else {
		msg := fmt.Sprintf("Digital cloud (%s) storage volume (%s) created successfully", assembly.Name, assembly.GetImageName())
		glog.V(4).Infof(msg)
		cond.Reason = "Storage volume is ready"
		cond.Message = msg
		cond.ConditionType = corev1.ImageCloned
		cond.Status = corev1.ConditionTrue
		assembly.Status.Phase = corev1.AssemblyInitialized
		assembly.Status.Reason = "VolumeCreateOK"
		assembly.Status.Message = msg
	}

	if err := aj.updateAssemblyStatus(assembly, cond); err != nil {
		glog.V(4).Infof("Failed to update assembly (%s) condition (%v) ", assembly.Name, corev1.AssemblyStorageReady)
	}

	if vol == nil {
		glog.V(4).Infof("Primary disk not available for digitalcloud (%s)", assembly.Name)
		return fmt.Errorf("Could not create digitalcloud (%s) primary volumes : %v", assembly.Name, volErr)
	}
	diskDriver := assembly.DiskDriver()
	if diskDriver != "" {
		vol.DiskDriver = diskDriver
	}
	if vol.StorageType == "RBD" {
		storageArgs, err = aj.getCephCredentials(spool)
		if err != nil {
			return err
		}
	}
	vol.StorageArgs = storageArgs
	config.Volumes = append(config.Volumes, *vol)

	volume := vol.NewAssemblyVolume(assembly, spool)

	newvolume, err := aj.createVolume(volume)
	if err != nil {
		glog.V(4).Infof("Failed to update assembly (%s)  err: %v", assembly.Name, err)
		return err
	}

	assembly.Spec.Volumes = append(assembly.Spec.Volumes, *newvolume)

	return volErr
}

func (aj *AssemblyJob) removeVolumes(assembly *corev1.Assembly, config *rioruntime.MachineConfig) error {
	if !assembly.IsConditionTrue(corev1.AssemblyStorageReady) || assembly.IsConditionTrue(corev1.AssemblyStorageClean) {
		return nil
	}

	glog.V(4).Infof("Remove volumes for assembly (%s)", assembly.Name)
	provisioner, err := aj.ProvisionableMachineVolume()
	if err != nil {
		return err
	}
	cond := &corev1.AssemblyCondition{
		ConditionType: corev1.AssemblyStorageClean,
		Status:        corev1.ConditionFalse,
	}
	volErr := provisioner.RemoveVolumes(assembly.Volumes())
	if volErr != nil {
		msg := fmt.Sprintf("Failed to remove volumes[%d] err: %v", len(assembly.Volumes()), volErr)
		glog.V(4).Infof(msg)
		cond.Reason = "VolumeRemoveFailed"
		cond.Message = msg
	} else {
		msg := fmt.Sprintf("Storage volume (%s) (%s) removed successfully", assembly.GetImageName(), assembly.Name)
		glog.V(4).Infof(msg)
		cond.Reason = "Storage volume remove"
		cond.Message = msg
		cond.Status = corev1.ConditionTrue
	}

	if err := aj.updateAssemblyStatus(assembly, cond); err != nil {
		glog.V(4).Infof("Failed to update assembly %s condition %v ", assembly.Name, corev1.AssemblyStorageClean)
	}
	return nil
}

func (aj *AssemblyJob) removeContextISO(assemblyId string) error {
	glog.V(4).Infof("Remove context for assembly (%s)", assemblyId)
	provisioner, err := aj.ProvisionableMachineVolume()
	if err != nil {
		return err
	}
	volErr := provisioner.RemoveContextISO(assemblyId)
	if volErr != nil {
		glog.V(4).Infof("Remove context iso failed : %v", volErr)
		return err
	}
	glog.V(4).Infof("Assembly context storage removed successfully")
	return nil
}

func (aj *AssemblyJob) createContextISO(assembly *corev1.Assembly, config *rioruntime.MachineConfig) error {
	glog.V(4).Infof("Create new context for assembly (%s)", assembly.Name)
	provisioner, err := aj.ProvisionableMachineVolume()
	if err != nil {
		return err
	}
	vol, volErr := provisioner.CreateContextISO(config)
	if volErr != nil {
		glog.V(4).Infof("Create new context iso failed : %v", volErr)
	} else {
		glog.V(4).Infof("Assembly context storage created successfully")
	}

	if vol == nil {
		glog.V(4).Infof("Context iso available for assembly (%s)", assembly.Name)
		return fmt.Errorf("Cloud not context iso  assembly (%s) : %v", assembly.Name, volErr)
	}

	volume := corev1.Volume{
		Target: vol.VolumePath,
		Size:   strconv.Itoa(int(vol.SizeInMB)),
	}

	// Use default disk dirver (ide) for iso
	vol.DiskDriver = defaultISODirver

	tmpVolumes := []corev1.Volume{}
	for _, volm := range assembly.Spec.Volumes {
		if vol.VolumePath != volm.Target {
			tmpVolumes = append(tmpVolumes, volm)
		}
	}

	assembly.Spec.Volumes = append(tmpVolumes, volume)

	// update vmid assembly instance_id field
	glog.V(4).Infof("[createContextISO][call] **** assembly update %v ", assembly.Metadata)
	if err := aj.updateAssembly(assembly); err != nil {
		glog.V(4).Infof("Failed to update assembly %s  : %v", assembly.Name, err)
	}
	tempvolumes := rioruntime.Volumes{}
	for _, volm := range config.Volumes {
		if vol.VolumePath != volm.VolumePath {
			tempvolumes = append(tempvolumes, volm)
			// config.Volumes = append(config.Volumes[:i], config.Volumes[i+1:]...)
		}
	}

	config.Volumes = append(tempvolumes, *vol)

	return volErr
}

func (aj *AssemblyJob) machineLifeCycle(assembly *corev1.Assembly, action v1.ActionType) error {
	glog.V(4).Infof("Requested to perform action %v assembly %s ", action, assembly.Name)

	instanceid := assembly.InstanceID()
	if instanceid == "" {
		return fmt.Errorf("Cloud not process with empty instanceid")
	}
	in := rioruntime.InstanceID{
		ID:   instanceid,
		Type: assembly.InstanceType(),
	}
	provisioner, err := aj.ProvisionableMachine()
	if err != nil {
		return err
	}

	switch action {
	case v1.ActionStop:
		err = provisioner.Stop(in)
	case v1.ActionStart:
		netLabels, err := aj.assemblyToNetworkMap(assembly)
		if err != nil {
			return err
		}

		config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels, make(map[string]string, 0))
		if err != nil {
			return err
		}

		config.Object.Secrets = []corev1.Secret{}
		config.Object.BackOff = &flowcontrol.Backoff{}

		if err := aj.createContextISO(assembly, config); err != nil {
			glog.Warningf("Error create machine context iso (%s) : %v", assembly.Name, err)
		}
		err = provisioner.Start(in)
	case v1.ActionRestart:
		err = provisioner.Reboot(in)
	case v1.ActionForceStop:
		err = provisioner.ForceStop(in)
	default:
		return fmt.Errorf("Unknown action type (%v)", action)
	}

	if err != nil {
		glog.Errorf("Failed to perform action %v assembly %s : %v", action, assembly.Name, err)
		return err
	}

	assembly.Status.Phase = actionStatusMap[action]
	assembly.Status.Reason = fmt.Sprintf("Assembly %v action success", action)
	if err := aj.updateAssemblyStatus(assembly, nil); err != nil {
		glog.Warningf("Failed to update assembly %s status %v : %v", assembly.Name, assembly.Status.Phase, err)
	}

	return nil
}

func (aj *AssemblyJob) machineRemove(assembly *corev1.Assembly, force bool) error {
	glog.V(4).Infof("Machine remove process start (%s) ", assembly.Name)
	if !force {
		if err := aj.machineLifeCycle(assembly, v1.ActionStop); err != nil {
			glog.Warningf("Failed to stop machine : %v", err)
		}
	}
	netLabels, err := aj.assemblyToNetworkMap(assembly)
	if err != nil {
		return err
	}

	config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels, make(map[string]string, 0))
	if err != nil {
		return err
	}

	if err := aj.removeContextISO(assembly.Id); err != nil {
		glog.Warningf("Failed to remove context iso (%s) err: %v", assembly.Name, err)
	} else {
		glog.V(4).Infof("Context iso remove for digitalcloud (%s) Ok ", assembly.Name)
	}

	if err := aj.removeVolumes(assembly, config); err != nil {
		glog.Warningf("Failed to storage volumes (%s) err: %v", assembly.Name, err)
	} else {
		glog.V(4).Infof("Volumes remove for digitalcloud (%s) Ok ", assembly.Name)
	}

	if err := aj.removeNetworks(assembly, config.NetworkMap); err != nil {
		glog.Warningf("Failed to remove network (%s)  err: %v", assembly.Name, err)
	} else {
		glog.V(4).Infof("Networks remove for digitalcloud (%s) Ok ", assembly.Name)
	}

	provisioner, err := aj.ProvisionableMachine()
	if err != nil {
		return err
	}
	if !assembly.IsConditionTrue(corev1.HypervisorReady) || assembly.IsConditionTrue(corev1.AssemblyHypervisorRemove) {
		glog.V(4).Infof("No operation need for deletion digitalcloud (%s) ", assembly.Name)
		return nil
	}
	cond := &corev1.AssemblyCondition{
		ConditionType: corev1.AssemblyStorageClean,
		Status:        corev1.ConditionFalse,
	}

	if err := provisioner.DeleteMachine(config); err != nil {
		msg := fmt.Sprintf("Failed to remove digital cloud (%s). err: (%v)", assembly.Name, err)
		glog.V(4).Infof(msg)
		cond.Reason = "HypervisorRemoveFailed"
		cond.Message = msg

	} else {
		glog.Warningf("Digital cloud (%s) removed. There may remain volumes of the digital cloud", assembly.Name)
		cond.Reason = corev1.ReasonHypervisorRemoveOK
		cond.Message = fmt.Sprintf("Removed Digital cloud (%s)", assembly.Name)
		cond.Status = corev1.ConditionTrue
	}

	return aj.updateAssemblyStatus(assembly, cond)
}

func (aj *AssemblyJob) machineResize(assembly *corev1.Assembly) error {
	// TODO: enable vm resize
	// netLabels, err := aj.assemblyToNetworkMap(assembly)
	// if err != nil {
	// 	return err
	// }
	//
	// config, err := converter.NewMachine().ConvertAssemblyToMachine(assembly, netLabels,make(map[string]string, 0))
	// if err != nil {
	// 	return err
	// }
	//
	// config.Object.Secrets = []corev1.Secret{}
	// config.Object.BackOff = &flowcontrol.Backoff{}

	return nil

}

/* Copyright (c) 2017 The RioCorp. */

package nodelet

import (
	"fmt"
	"github.com/golang/glog"
	// assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	virtruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	// riovirt "gitlab.com/rioos/beedi/pkg/nodelet/machine/manager"
)

// // One of the following arguments must be non-nil: runningAssembly, status.
// // TODO: Modify containerRuntime.KillAssembly() to accept the right arguments.
// func (kl *Nodelet) killAssembly(assembly *v1.Assembly, runningAssembly *virtruntime.Assembly, status *virtruntime.AssemblyStatus, gracePeriodOverride *int64) error {
// 	var p virtruntime.Assembly
// 	if runningAssembly != nil {
// 		p = *runningAssembly
// 	} else if status != nil {
// 		// p = virtruntime.ConvertAssemblyStatusToRunningAssembly(kl.GetRuntime().Type(), status)
// 	} else {
// 		return fmt.Errorf("one of the two arguments must be non-nil: runningAssembly, status")
// 	}
//
// 	// Call the container runtime KillAssembly method which stops all running containers of the assembly
// 	if err := kl.machineRuntime.KillAssembly(assembly, p, gracePeriodOverride); err != nil {
// 		return err
// 	}
// 	// if err := kl.containerManager.UpdateQOSCgroups(); err != nil {
// 	// 	glog.V(2).Infof("Failed to update QoS cgroups while killing assembly: %v", err)
// 	// }
// 	return nil
// }

// generateAPIAssemblyStatus creates the final API assembly status for a assembly, given the
// internal assembly status.
func (kl *Nodelet) generateAPIAssemblyStatus(assembly *v1.Assembly, assemblyStatus *virtruntime.AssemblyStatus) v1.AssemblyStatus {
	glog.V(3).Infof("Generating status for %q", format.Assembly(assembly))

	// // check if an internal module has requested the assembly is evicted.
	// for _, assemblySyncHandler := range kl.AssemblySyncHandlers {
	// 	if result := assemblySyncHandler.ShouldEvict(assembly); result.Evict {
	// 		return v1.AssemblyStatus{
	// 			Phase:   v1.AssemblyFailed,
	// 			Reason:  result.Reason,
	// 			Message: result.Message,
	// 		}
	// 	}
	// }

	s := kl.convertStatusToAPIAssemblyStatus(assembly, assemblyStatus)

	// Assume info is ready to process
	// spec := &assembly.Spec
	// allStatus := append(append([]v1.ContainerStatus{}, s.ContainerStatuses...), s.InitContainerStatuses...)
	// s.Phase = GetPhase(spec, allStatus)
	// kl.probeManager.UpdateAssemblyStatus(assembly.UID, s)
	// s.Conditions = append(s.Conditions, status.GenerateAssemblyInitializedCondition(spec, s.InitContainerStatuses, s.Phase))
	// s.Conditions = append(s.Conditions, status.GenerateAssemblyReadyCondition(spec, s.ContainerStatuses, s.Phase))
	// s (the AssemblyStatus we are creating) will not have a AssemblyScheduled condition yet, because converStatusToAPIStatus()
	// does not create one. If the existing AssemblyStatus has a AssemblyScheduled condition, then copy it into s and make sure
	// it is set to true. If the existing AssemblyStatus does not have a AssemblyScheduled condition, then create one that is set to true.
	// if _, oldAssemblyScheduled := assemblyutil.GetAssemblyCondition(assembly.Status, v1.AssemblyScheduled); oldAssemblyScheduled != nil {
	// 	s.Conditions = append(s.Conditions, *oldAssemblyScheduled)
	// }
	// assemblyutil.UpdateAssemblyCondition(assembly.Status, &v1.AssemblyCondition{
	// 	ConditionType: v1.AssemblyScheduled,
	// 	Status:        v1.ConditionTrue,
	// })

	if !kl.standaloneMode {
		hostIP, err := kl.getHostIPAnyWay()
		if err != nil {
			glog.V(4).Infof("Cannot get host IP: %v", err)
		} else {
			fmt.Println("Host IP :", hostIP.String())
			s.AssemblyIP = hostIP.String()
			// if riovirt.IsHostNetworkAssembly(assembly) && len(assembly.IPs) == 0 {
			// 	 s.AssemblyIP = hostIP.String()
			// }
		}
	}

	return *s
}

// convertStatusToAPIAssemblyStatus creates an api AssemblyStatus for the given assembly from
// the given internal assembly status.  It is purely transformative and does not
// alter the nodelet state at all.
func (kl *Nodelet) convertStatusToAPIAssemblyStatus(assembly *v1.Assembly, assemblyStatus *virtruntime.AssemblyStatus) *v1.AssemblyStatus {
	var apiAssemblyStatus v1.AssemblyStatus
	// apiAssemblyStatus.AssemblyIP = assemblyStatus.IP
	// // set status for Assemblys created on versions of rio older than 1.6
	// apiAssemblyStatus.QOSClass = v1qos.GetAssemblyQOS(assembly)
	//
	// apiAssemblyStatus.ContainerStatuses = kl.convertToAPIContainerStatuses(
	// 	assembly, assemblyStatus,
	// 	assembly.Status.ContainerStatuses,
	// 	assembly.Spec.Containers,
	// 	len(assembly.Spec.InitContainers) > 0,
	// 	false,
	// )
	// apiAssemblyStatus.InitContainerStatuses = kl.convertToAPIContainerStatuses(
	// 	assembly, assemblyStatus,
	// 	assembly.Status.InitContainerStatuses,
	// 	assembly.Spec.InitContainers,
	// 	len(assembly.Spec.InitContainers) > 0,
	// 	true,
	// )

	return &apiAssemblyStatus
}

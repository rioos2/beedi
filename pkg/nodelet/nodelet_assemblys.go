/* Copyright (c) 2017 The RioCorp. */

package nodelet

import (
	"fmt"
	"strings"
	"github.com/golang/glog"
	// assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	// kuberuntime "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	utilvalidation "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation"

	// riovirt "gitlab.com/rioos/beedi/pkg/nodelet/machines"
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
func (kl *Nodelet) generateAPIAssemblyStatus(assembly *v1.Assembly, assemblyStatus *rioruntime.AssemblyStatus) v1.AssemblyStatus {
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
		// hostIP, err := kl.getHostIPAnyWay()
		// if err != nil {
		// 	glog.V(4).Infof("Cannot get host IP: %v", err)
		// } else {
		// 	fmt.Println("Host IP :", hostIP.String())
		// 	s.AssemblyIP = hostIP.String()
		// 	// if riovirt.IsHostNetworkAssembly(assembly) && len(assembly.IPs) == 0 {
		// 	// 	 s.AssemblyIP = hostIP.String()
		// 	// }
		// }
	}

	return *s
}

// GetActiveAssemblys returns non-terminal assemblys
func (kl *Nodelet) GetActiveAssemblys() []*v1.Assembly {
	allAssemblys := kl.assemblyManager.GetAssemblys()
	activeAssemblys := kl.filterOutTerminatedAssemblys(allAssemblys)
	return activeAssemblys
}


// truncateAssemblyHostnameIfNeeded truncates the assembly hostname if it's longer than 63 chars.
func truncateAssemblyHostnameIfNeeded(asmName, hostname string) (string, error) {
	// Cap hostname at 63 chars (specification is 64bytes which is 63 chars and the null terminating char).
	const hostnameMaxLen = 63
	if len(hostname) <= hostnameMaxLen {
		return hostname, nil
	}
	truncated := hostname[:hostnameMaxLen]
	glog.Errorf("hostname for assembly:%q was longer than %d. Truncated hostname to :%q", asmName, hostnameMaxLen, truncated)
	// hostname should not end with '-' or '.'
	truncated = strings.TrimRight(truncated, "-.")
	if len(truncated) == 0 {
		// This should never happen.
		return "", fmt.Errorf("hostname for assembly %q was invalid: %q", asmName, hostname)
	}
	return truncated, nil
}


// GenerateAssemblyHostNameAndDomain creates a hostname and domain name for a assembly,
// given that assembly's spec and annotations or returns an error.
func (kl *Nodelet) GenerateAssemblyHostNameAndDomain(name, domain string) (string, string, error) {
	// TODO(vmarmol): Handle better.
	clusterDomain := kl.clusterDomain

	hostname := name
	if len(name) > 0 {
		if msgs := utilvalidation.IsDNS1123Label(name); len(msgs) != 0 {
			return "", "", fmt.Errorf("Assembly Hostname %q is not a valid DNS label: %s", name, strings.Join(msgs, ";"))
		}
		hostname = name
	}

	hostname, err := truncateAssemblyHostnameIfNeeded(name, hostname)
	if err != nil {
		return "", "", err
	}

	// hostDomain := assembly.Domain()
	// if len(assembly.Spec.Subdomain) > 0 {
	// 	if msgs := utilvalidation.IsDNS1123Label(assembly.Spec.Subdomain); len(msgs) != 0 {
	// 		return "", "", fmt.Errorf("Assembly Subdomain %q is not a valid DNS label: %s", assembly.Spec.Subdomain, strings.Join(msgs, ";"))
	// 	}
	hostDomain := fmt.Sprintf("%s.%s.svc.%s", name, domain, clusterDomain)
	// }

	return hostname, hostDomain, nil
}

// filterOutTerminatedAssemblys returns the given assemblys which the status manager
// does not consider failed or succeeded.
func (kl *Nodelet) filterOutTerminatedAssemblys(assemblys []*v1.Assembly) []*v1.Assembly {
	var filteredassemblys []*v1.Assembly
	for _, p := range assemblys {
		if kl.assemblyIsTerminated(p) {
			continue
		}
		filteredassemblys = append(filteredassemblys, p)
	}
	return filteredassemblys
}

// Returns true if assembly is in the terminated state ("Failed" or "Succeeded").
func (kl *Nodelet) assemblyIsTerminated(assembly *v1.Assembly) bool {
	var status *v1.AssemblyStatus
	// Check the cached assembly status which was set after the last sync.
	status, ok := kl.statusManager.GetAssemblyStatus(assembly.UID)
	if !ok {
		// If there is no cached status, use the status from the
		// apiserver. This is useful if nodelet has recently been
		// restarted.
		status = assembly.Status
	}
	return status.Phase == v1.AssemblyFailed || status.Phase == v1.AssemblySucceeded || (assembly.DeletionTimestamp != nil && notRunning(/*status.ContainerStatuses*/))
}

// assemblyResourcesAreReclaimed simply calls AssemblyResourcesAreReclaimed with the most up-to-date status.
func (kl *Nodelet) assemblyResourcesAreReclaimed(assembly *v1.Assembly) bool {
	status, ok := kl.statusManager.GetAssemblyStatus(assembly.UID)
	if !ok {
		status = assembly.Status
	}
	return kl.AssemblyResourcesAreReclaimed(assembly, status)
}


// AssemblyResourcesAreReclaimed returns true if all required node-level resources that a pod was consuming have
// been reclaimed by the nodelet.  Reclaiming resources is a prerequisite to deleting a pod from the API server.
func (kl *Nodelet) AssemblyResourcesAreReclaimed(pod *v1.Assembly, status *v1.AssemblyStatus) bool {
	// if !notRunning(status.ContainerStatuses) {
	// 	// We shouldnt delete pods that still have running containers
	// 	glog.V(3).Infof("Pod %q is terminated, but some containers are still running", format.Assembly(pod))
	// 	return false
	// }
	// if kl.assemblyVolumesExist(pod.UID) && !kl.nodeletConfiguration.KeepTerminatedPodVolumes {
	// 	// We shouldnt delete pods whose volumes have not been cleaned up if we are not keeping terminated pod volumes
	// 	glog.V(3).Infof("Pod %q is terminated, but some volumes have not been cleaned up", format.Pod(pod))
	// 	return false
	// }
	// if kl.nodeletConfiguration.CgroupsPerQOS {
	// 	pcm := kl.containerManager.NewPodContainerManager()
	// 	if pcm.Exists(pod) {
	// 		glog.V(3).Infof("Pod %q is terminated, but pod cgroup sandbox has not been cleaned up", format.Pod(pod))
	// 		return false
	// 	}
	// }
	return true
}




// convertStatusToAPIAssemblyStatus creates an api AssemblyStatus for the given assembly from
// the given internal assembly status.  It is purely transformative and does not
// alter the nodelet state at all.
func (kl *Nodelet) convertStatusToAPIAssemblyStatus(assembly *v1.Assembly, assemblyStatus *rioruntime.AssemblyStatus) *v1.AssemblyStatus {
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


// GenerateRunContainerOptions generates the RunContainerOptions, which can be used by
// the container runtime to set parameters for launching a container.
func (kl *Nodelet) GenerateRunContainerOptions(assemblyfactory *v1.AssemblyFactory, container *v1.Container, assemblyIP string) (*rioruntime.RunContainerOptions, bool, error) {
	var err error
	useClusterFirstPolicy := false
	// cgroupParent := kl.GetAssemblyCgroupParent(assemblyfactory)
	opts := &rioruntime.RunContainerOptions{} //CgroupParent: cgroupParent
	 /*hostDomainName*/
	// hostname,_, err := kl.GenerateAssemblyHostNameAndDomain(assemblyfactory.Name, assemblyfactory.Domain())
	// if err != nil {
	// 	return nil, false, err
	// }
	// opts.Hostname = hostname
	// assemblyName := volumehelper.GetUniqueAssemblyName(assembly)
	// volumes := kl.volumeManager.GetMountedVolumesForAssembly(assemblyName)
	//
	// opts.PortMappings = rioruntime.MakePortMappings(container)
	// // TODO(random-liu): Move following convert functions into pkg/nodelet/container
	// opts.Devices, err = kl.makeDevices(assembly, container)
	// if err != nil {
	// 	return nil, false, err
	// }
	//
	// opts.Mounts, err = makeMounts(assembly, kl.getAssemblyDir(assembly.UID), container, hostname, hostDomainName, assemblyIP, volumes)
	// if err != nil {
	// 	return nil, false, err
	// }
	// opts.Envs, err = kl.makeEnvironmentVariables(assembly, container, assemblyIP)
	// if err != nil {
	// 	return nil, false, err
	// }
	//
	// // Disabling adding TerminationMessagePath on Windows as these files would be mounted as docker volume and
	// // Docker for Windows has a bug where only directories can be mounted
	// if len(container.TerminationMessagePath) != 0 && runtime.GOOS != "windows" {
	// 	p := kl.getAssemblyContainerDir(assembly.UID, container.Name)
	// 	if err := os.MkdirAll(p, 0750); err != nil {
	// 		glog.Errorf("Error on creating %q: %v", p, err)
	// 	} else {
	// 		opts.AssemblyContainerDir = p
	// 	}
	// }
	//
	// opts.DNS, opts.DNSSearch, useClusterFirstPolicy, err = kl.GetClusterDNS(assembly)
	// if err != nil {
	// 	return nil, false, err
	// }
	//
	// // only do this check if the experimental behavior is enabled, otherwise allow it to default to false
	// if kl.experimentalHostUserNamespaceDefaulting {
	// 	opts.EnableHostUserNamespace = kl.enableHostUserNamespace(assembly)
	// }

	return opts, useClusterFirstPolicy, err
}


// notRunning returns true if every status is terminated or waiting, or the status list
// is empty.
func notRunning(/*statuses []v1.ContainerStatus*/) bool {
	// for _, status := range statuses {
	// 	if status.State.Terminated == nil && status.State.Waiting == nil {
	// 		return false
	// 	}
	// }
	return false
}

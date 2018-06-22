/* Copyright (c) 2018 Rio Advancement Inc. */

package nodelet

import (
	"bytes"
	"fmt"
	"io/ioutil"
	"path"
	"path/filepath"
	"runtime"
	"sort"
	"strings"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	v1helper "gitlab.com/rioos/beedi/pkg/apis/core/v1/helper"
	"gitlab.com/rioos/beedi/pkg/features"
	"gitlab.com/rioos/beedi/pkg/fieldpath"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/envvars"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	mountutil "gitlab.com/rioos/beedi/pkg/util/mount"
	"gitlab.com/rioos/beedi/pkg/volume"
	volumeutil "gitlab.com/rioos/beedi/pkg/volume/util"
	// "gitlab.com/rioos/beedi/pkg/volume/util/volumehelper"
	volumevalidation "gitlab.com/rioos/beedi/pkg/volume/validation"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/labels"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	utilvalidation "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation"
	utilfeature "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/util/feature"
	"gitlab.com/rioos/beedi/third_party/forked/golang/expansion"
)

const (
	managedHostsHeader                = "# Rioos-managed hosts file.\n"
	managedHostsHeaderWithHostNetwork = "# Rioos-managed hosts file (host network).\n"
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
	// kl.probeManager.UpdateAssemblyStatus(assembly.Id, s)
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
	status, ok := kl.statusManager.GetAssemblyStatus(assembly.Id)
	if !ok {
		// If there is no cached status, use the status from the
		// apiserver. This is useful if nodelet has recently been
		// restarted.
		status = assembly.Status
	}
	return status.Phase == v1.AssemblyFailed || status.Phase == v1.AssemblyTerminating || (assembly.DeletionTimestamp != nil && notRunning( /*status.ContainerStatuses*/ ))
}

// assemblyResourcesAreReclaimed simply calls AssemblyResourcesAreReclaimed with the most up-to-date status.
func (kl *Nodelet) assemblyResourcesAreReclaimed(assembly *v1.Assembly) bool {
	status, ok := kl.statusManager.GetAssemblyStatus(assembly.Id)
	if !ok {
		status = assembly.Status
	}
	return kl.AssemblyResourcesAreReclaimed(assembly, status)
}

// AssemblyResourcesAreReclaimed returns true if all required node-level resources that a assembly was consuming have
// been reclaimed by the nodelet.  Reclaiming resources is a prerequisite to deleting a assembly from the API server.
func (kl *Nodelet) AssemblyResourcesAreReclaimed(assembly *v1.Assembly, status *v1.AssemblyStatus) bool {
	// if !notRunning(status.ContainerStatuses) {
	// 	// We shouldnt delete assemblys that still have running containers
	// 	glog.V(3).Infof("Assembly %q is terminated, but some containers are still running", format.Assembly(assembly))
	// 	return false
	// }
	// if kl.assemblyVolumesExist(assembly.UID) && !kl.nodeletConfiguration.KeepTerminatedAssemblyVolumes {
	// 	// We shouldnt delete assemblys whose volumes have not been cleaned up if we are not keeping terminated assembly volumes
	// 	glog.V(3).Infof("Assembly %q is terminated, but some volumes have not been cleaned up", format.Assembly(assembly))
	// 	return false
	// }
	// if kl.nodeletConfiguration.CgroupsPerQOS {
	// 	pcm := kl.containerManager.NewAssemblyContainerManager()
	// 	if pcm.Exists(assembly) {
	// 		glog.V(3).Infof("Assembly %q is terminated, but assembly cgroup sandbox has not been cleaned up", format.Assembly(assembly))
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
func (kl *Nodelet) GenerateRunContainerOptions(assemblyfactory *v1.AssemblyFactory, assemblyUID string, container *v1.Container, assemblyIP string) (*rioruntime.RunContainerOptions, bool, error) {

	// var err error
	// assembly, ok := kl.GetAssemblyByUID(assemblyUID)
	// if !ok {
	// 	glog.V(4).Infof("Assembly %q has been deleted, no need to update readiness", string(assemblyUID))
	// 	return nil, ok, err
	// }
	useClusterFirstPolicy := false
	// cgroupParent := kl.GetAssemblyCgroupParent(assemblyfactory)
	opts := &rioruntime.RunContainerOptions{} //CgroupParent: cgroupParent

	/*hostDomainName*/
	hostname, _, err := kl.GenerateAssemblyHostNameAndDomain(container.Name, "")
	if err != nil {
		return nil, false, err
	}
	opts.Hostname = hostname
	/*
		assemblyName := volumehelper.GetUniqueAssemblyName(assembly)
		volumes := kl.volumeManager.GetMountedVolumesForAssembly(assemblyName)

		opts.PortMappings = rioruntime.MakePortMappings(container)
		// TODO(random-liu): Move following convert functions into pkg/nodelet/container
		// opts.Devices, err = kl.makeDevices(assembly, container)
		// if err != nil {
		// 	return nil, false, err
		// }

		envs, err := kl.makeEnvironmentVariables(assembly, container, assemblyIP)
		if err != nil {
			return nil, false, err
		}
		opts.Envs = append(opts.Envs, envs...)

		mounts, _, err := makeMounts(assembly, kl.getAssemblyDir(assembly.Id), container, hostname, hostDomainName, assemblyIP, volumes, kl.mounter, opts.Envs)
		if err != nil {
			return nil, false, err
		}
		opts.Mounts = append(opts.Mounts, mounts...)

		// // Disabling adding TerminationMessagePath on Windows as these files would be mounted as docker volume and
		// // Docker for Windows has a bug where only directories can be mounted
		// if len(container.TerminationMessagePath) != 0 && runtime.GOOS != "windows" {
		// 	p := kl.getAssemblyContainerDir(assembly.Id, container.Name)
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
	*/
	return opts, useClusterFirstPolicy, err
}

// notRunning returns true if every status is terminated or waiting, or the status list
// is empty.
func notRunning( /*statuses []v1.ContainerStatus*/ ) bool {
	// for _, status := range statuses {
	// 	if status.State.Terminated == nil && status.State.Waiting == nil {
	// 		return false
	// 	}
	// }
	return false
}

// makeMounts determines the mount points for the given container.
func makeMounts(assembly *v1.Assembly, assemblyDir string, container *v1.Container, hostName, hostDomain, assemblyIP string, assemblyVolumes rioruntime.VolumeMap, mounter mountutil.Interface, expandEnvs []rioruntime.EnvVar) ([]rioruntime.Mount, func(), error) {

	// Kubernetes only mounts on /etc/hosts if:
	// - container is not an infrastructure (pause) container
	// - container is not already mounting on /etc/hosts
	// - OS is not Windows
	// Kubernetes will not mount /etc/hosts if:
	// - when the Assembly sandbox is being created, its IP is still unknown. Hence, AssemblyIP will not have been set.
	mountEtcHostsFile := len(assemblyIP) > 0 && runtime.GOOS != "windows"
	glog.V(3).Infof("container: %v/%v/%v assemblyIP: %q creating hosts mount: %v", assembly.Namespace, assembly.Name, container.Name, assemblyIP, mountEtcHostsFile)
	mounts := []rioruntime.Mount{}
	var cleanupAction func() = nil
	for i, mount := range container.VolumeMounts {
		// do not mount /etc/hosts if container is already mounting on the path
		mountEtcHostsFile = mountEtcHostsFile && (mount.MountPath != etcHostsPath)
		vol, ok := assemblyVolumes[mount.Name]
		if !ok || vol.Mounter == nil {
			glog.Errorf("Mount cannot be satisfied for container %q, because the volume is missing or the volume mounter is nil: %+v", container.Name, mount)
			return nil, cleanupAction, fmt.Errorf("cannot find volume %q to mount into container %q", mount.Name, container.Name)
		}

		relabelVolume := false
		// If the volume supports SELinux and it has not been
		// relabeled already and it is not a read-only volume,
		// relabel it and mark it as labeled
		if vol.Mounter.GetAttributes().Managed && vol.Mounter.GetAttributes().SupportsSELinux && !vol.SELinuxLabeled {
			vol.SELinuxLabeled = true
			relabelVolume = true
		}
		hostPath, err := volume.GetVolumePath(vol.Mounter)
		if err != nil {
			return nil, cleanupAction, err
		}
		if mount.SubPath != "" {
			if !utilfeature.DefaultFeatureGate.Enabled(features.VolumeSubpath) {
				return nil, cleanupAction, fmt.Errorf("volume subpaths are disabled")
			}

			// Expand subpath variables
			if utilfeature.DefaultFeatureGate.Enabled(features.VolumeSubpathEnvExpansion) {
				mount.SubPath = rioruntime.ExpandContainerVolumeMounts(mount, expandEnvs)
			}

			if filepath.IsAbs(mount.SubPath) {
				return nil, cleanupAction, fmt.Errorf("error SubPath `%s` must not be an absolute path", mount.SubPath)
			}

			err = volumevalidation.ValidatePathNoBacksteps(mount.SubPath)
			if err != nil {
				return nil, cleanupAction, fmt.Errorf("unable to provision SubPath `%s`: %v", mount.SubPath, err)
			}

			volumePath := hostPath
			hostPath = filepath.Join(volumePath, mount.SubPath)

			if subPathExists, err := mounter.ExistsPath(hostPath); err != nil {
				glog.Errorf("Could not determine if subPath %s exists; will not attempt to change its permissions", hostPath)
			} else if !subPathExists {
				// Create the sub path now because if it's auto-created later when referenced, it may have an
				// incorrect ownership and mode. For example, the sub path directory must have at least g+rwx
				// when the assembly specifies an fsGroup, and if the directory is not created here, Docker will
				// later auto-create it with the incorrect mode 0750
				// Make extra care not to escape the volume!
				perm, err := mounter.GetMode(volumePath)
				if err != nil {
					return nil, cleanupAction, err
				}
				if err := mounter.SafeMakeDir(mount.SubPath, volumePath, perm); err != nil {
					// Don't pass detailed error back to the user because it could give information about host filesystem
					glog.Errorf("failed to create subPath directory for volumeMount %q of container %q: %v", mount.Name, container.Name, err)
					return nil, cleanupAction, fmt.Errorf("failed to create subPath directory for volumeMount %q of container %q", mount.Name, container.Name)
				}
			}
			hostPath, cleanupAction, err = mounter.PrepareSafeSubpath(mountutil.Subpath{
				VolumeMountIndex: i,
				Path:             hostPath,
				VolumeName:       vol.InnerVolumeSpecName,
				VolumePath:       volumePath,
				AssemblyDir:      assemblyDir,
				ContainerName:    container.Name,
			})
			if err != nil {
				// Don't pass detailed error back to the user because it could give information about host filesystem
				glog.Errorf("failed to prepare subPath for volumeMount %q of container %q: %v", mount.Name, container.Name, err)
				return nil, cleanupAction, fmt.Errorf("failed to prepare subPath for volumeMount %q of container %q", mount.Name, container.Name)
			}
		}

		// Docker Volume Mounts fail on Windows if it is not of the form C:/
		containerPath := mount.MountPath
		if runtime.GOOS == "windows" {
			if (strings.HasPrefix(hostPath, "/") || strings.HasPrefix(hostPath, "\\")) && !strings.Contains(hostPath, ":") {
				hostPath = "c:" + hostPath
			}
		}
		if !filepath.IsAbs(containerPath) {
			containerPath = volumeutil.MakeAbsolutePath(runtime.GOOS, containerPath)
		}

		propagation, err := translateMountPropagation(mount.MountPropagation)
		if err != nil {
			return nil, cleanupAction, err
		}
		glog.V(5).Infof("Assembly %q container %q mount %q has propagation %q", format.Assembly(assembly), container.Name, mount.Name, propagation)

		mustMountRO := vol.Mounter.GetAttributes().ReadOnly && utilfeature.DefaultFeatureGate.Enabled(features.ReadOnlyAPIDataVolumes)

		mounts = append(mounts, rioruntime.Mount{
			Name:           mount.Name,
			ContainerPath:  containerPath,
			HostPath:       hostPath,
			ReadOnly:       mount.ReadOnly || mustMountRO,
			SELinuxRelabel: relabelVolume,
			Propagation:    propagation,
		})
	}
	if mountEtcHostsFile {
		// hostAliases := assembly.Spec.HostAliases
		hostAliases := []v1.HostAlias{}
		hostNetwork := false
		hostsMount, err := makeHostsMount(assemblyDir, assemblyIP, hostName, hostDomain, hostAliases, hostNetwork)
		if err != nil {
			return nil, cleanupAction, err
		}
		mounts = append(mounts, *hostsMount)
	}
	return mounts, cleanupAction, nil
}

// makeHostsMount makes the mountpoint for the hosts file that the containers
// in a assembly are injected with.
func makeHostsMount(assemblyDir, assemblyIP, hostName, hostDomainName string, hostAliases []v1.HostAlias, useHostNetwork bool) (*rioruntime.Mount, error) {
	hostsFilePath := path.Join(assemblyDir, "etc-hosts")
	if err := ensureHostsFile(hostsFilePath, assemblyIP, hostName, hostDomainName, hostAliases, useHostNetwork); err != nil {
		return nil, err
	}
	return &rioruntime.Mount{
		Name:           "k8s-managed-etc-hosts",
		ContainerPath:  etcHostsPath,
		HostPath:       hostsFilePath,
		ReadOnly:       false,
		SELinuxRelabel: true,
	}, nil
}

// ensureHostsFile ensures that the given host file has an up-to-date ip, host
// name, and domain name.
func ensureHostsFile(fileName, hostIP, hostName, hostDomainName string, hostAliases []v1.HostAlias, useHostNetwork bool) error {
	var hostsFileContent []byte
	var err error

	if useHostNetwork {
		// if Assembly is using host network, read hosts file from the node's filesystem.
		// `etcHostsPath` references the location of the hosts file on the node.
		// `/etc/hosts` for *nix systems.
		hostsFileContent, err = nodeHostsFileContent(etcHostsPath, hostAliases)
		if err != nil {
			return err
		}
	} else {
		// if Assembly is not using host network, create a managed hosts file with Assembly IP and other information.
		hostsFileContent = managedHostsFileContent(hostIP, hostName, hostDomainName, hostAliases)
	}

	return ioutil.WriteFile(fileName, hostsFileContent, 0644)
}

// nodeHostsFileContent reads the content of node's hosts file.
func nodeHostsFileContent(hostsFilePath string, hostAliases []v1.HostAlias) ([]byte, error) {
	hostsFileContent, err := ioutil.ReadFile(hostsFilePath)
	if err != nil {
		return nil, err
	}
	var buffer bytes.Buffer
	buffer.WriteString(managedHostsHeaderWithHostNetwork)
	buffer.Write(hostsFileContent)
	buffer.Write(hostsEntriesFromHostAliases(hostAliases))
	return buffer.Bytes(), nil
}

func hostsEntriesFromHostAliases(hostAliases []v1.HostAlias) []byte {
	if len(hostAliases) == 0 {
		return []byte{}
	}

	var buffer bytes.Buffer
	buffer.WriteString("\n")
	buffer.WriteString("# Entries added by HostAliases.\n")
	// write each IP/hostname pair as an entry into hosts file
	for _, hostAlias := range hostAliases {
		for _, hostname := range hostAlias.Hostnames {
			buffer.WriteString(fmt.Sprintf("%s\t%s\n", hostAlias.IP, hostname))
		}
	}
	return buffer.Bytes()
}

// managedHostsFileContent generates the content of the managed etc hosts based on Assembly IP and other
// information.
func managedHostsFileContent(hostIP, hostName, hostDomainName string, hostAliases []v1.HostAlias) []byte {
	var buffer bytes.Buffer
	buffer.WriteString(managedHostsHeader)
	buffer.WriteString("127.0.0.1\tlocalhost\n")                      // ipv4 localhost
	buffer.WriteString("::1\tlocalhost ip6-localhost ip6-loopback\n") // ipv6 localhost
	buffer.WriteString("fe00::0\tip6-localnet\n")
	buffer.WriteString("fe00::0\tip6-mcastprefix\n")
	buffer.WriteString("fe00::1\tip6-allnodes\n")
	buffer.WriteString("fe00::2\tip6-allrouters\n")
	if len(hostDomainName) > 0 {
		buffer.WriteString(fmt.Sprintf("%s\t%s.%s\t%s\n", hostIP, hostName, hostDomainName, hostName))
	} else {
		buffer.WriteString(fmt.Sprintf("%s\t%s\n", hostIP, hostName))
	}
	buffer.Write(hostsEntriesFromHostAliases(hostAliases))
	return buffer.Bytes()
}

// translateMountPropagation transforms v1.MountPropagationMode to
// runtimeapi.MountPropagation.
func translateMountPropagation(mountMode *v1.MountPropagationMode) (runtimeapi.MountPropagation, error) {
	if runtime.GOOS == "windows" {
		// Windows containers doesn't support mount propagation, use private for it.
		// Refer https://docs.docker.com/storage/bind-mounts/#configure-bind-propagation.
		return runtimeapi.MountPropagation_PROPAGATION_PRIVATE, nil
	}

	if !utilfeature.DefaultFeatureGate.Enabled(features.MountPropagation) {
		// mount propagation is disabled, use private as in the old versions
		return runtimeapi.MountPropagation_PROPAGATION_PRIVATE, nil
	}
	switch {
	case mountMode == nil:
		// PRIVATE is the default
		return runtimeapi.MountPropagation_PROPAGATION_PRIVATE, nil
	case *mountMode == v1.MountPropagationHostToContainer:
		return runtimeapi.MountPropagation_PROPAGATION_HOST_TO_CONTAINER, nil
	case *mountMode == v1.MountPropagationBidirectional:
		return runtimeapi.MountPropagation_PROPAGATION_BIDIRECTIONAL, nil
	case *mountMode == v1.MountPropagationNone:
		return runtimeapi.MountPropagation_PROPAGATION_PRIVATE, nil
	default:
		return 0, fmt.Errorf("invalid MountPropagation mode: %q", mountMode)
	}
}

// Make the environment variables for a assembly in the given namespace.
func (kl *Nodelet) makeEnvironmentVariables(assembly *v1.Assembly, container *v1.Container, assemblyIP string) ([]rioruntime.EnvVar, error) {
	var result []rioruntime.EnvVar
	// Note:  These are added to the docker Config, but are not included in the checksum computed
	// by rioruntime.HashContainer(...).  That way, we can still determine whether an
	// v1.Container is already running by its hash. (We don't want to restart a container just
	// because some service changed.)
	//
	// Note that there is a race between Kubelet seeing the assembly and kubelet seeing the service.
	// To avoid this users can: (1) wait between starting a service and starting; or (2) detect
	// missing service env var and exit and be restarted; or (3) use DNS instead of env vars
	// and keep trying to resolve the DNS name of the service (recommended).
	serviceEnv, err := kl.getServiceEnvVarMap(assembly.Namespace)
	if err != nil {
		return result, err
	}

	var (
		settingMaps = make(map[string]*v1.SettingMap)
		secrets     = make(map[string]*v1.Secret)
		tmpEnv      = make(map[string]string)
	)

	// Env will override EnvFrom variables.
	// Process EnvFrom first then allow Env to replace existing values.
	for _, envFrom := range container.EnvFrom {
		switch {
		case envFrom.SettingMapRef != nil:
			cm := envFrom.SettingMapRef
			name := cm.Name
			settingMap, ok := settingMaps[name]
			if !ok {
				if kl.aranClient == nil {
					return result, fmt.Errorf("Couldn't get settingMap %v/%v, no aranClient defined", assembly.Namespace, name)
				}
				optional := cm.Optional != nil && *cm.Optional
				settingMap, err = kl.settingMapManager.GetSettingMap(assembly.Namespace, name)
				if err != nil {
					if errors.IsNotFound(err) && optional {
						// ignore error when marked optional
						continue
					}
					return result, err
				}
				settingMaps[name] = settingMap
			}

			invalidKeys := []string{}
			for k, v := range settingMap.Data {
				if len(envFrom.Prefix) > 0 {
					k = envFrom.Prefix + k
				}
				if errMsgs := utilvalidation.IsEnvVarName(k); len(errMsgs) != 0 {
					invalidKeys = append(invalidKeys, k)
					continue
				}
				tmpEnv[k] = v
			}
			if len(invalidKeys) > 0 {
				sort.Strings(invalidKeys)
				// kl.recorder.Eventf(assembly, nil v1.EventTypeWarning, "InvalidEnvironmentVariableNames", "Keys [%s] from the EnvFrom settingMap %s/%s were skipped since they are considered invalid environment variable names.", strings.Join(invalidKeys, ", "), assembly.Namespace, name)
			}
		case envFrom.SecretRef != nil:
			s := envFrom.SecretRef
			name := s.Name
			secret, ok := secrets[name]
			if !ok {
				if kl.aranClient == nil {
					return result, fmt.Errorf("Couldn't get secret %v/%v, no aranClient defined", assembly.Namespace, name)
				}
				optional := s.Optional != nil && *s.Optional
				secret, err = kl.secretManager.GetSecret(assembly.Namespace, name)
				if err != nil {
					if errors.IsNotFound(err) && optional {
						// ignore error when marked optional
						continue
					}
					return result, err
				}
				secrets[name] = secret
			}

			invalidKeys := []string{}
			for k, v := range secret.Data {
				if len(envFrom.Prefix) > 0 {
					k = envFrom.Prefix + k
				}
				if errMsgs := utilvalidation.IsEnvVarName(k); len(errMsgs) != 0 {
					invalidKeys = append(invalidKeys, k)
					continue
				}
				tmpEnv[k] = string(v)
			}
			if len(invalidKeys) > 0 {
				sort.Strings(invalidKeys)
				// kl.recorder.Eventf(assembly, v1.EventTypeWarning, "InvalidEnvironmentVariableNames", "Keys [%s] from the EnvFrom secret %s/%s were skipped since they are considered invalid environment variable names.", strings.Join(invalidKeys, ", "), assembly.Namespace, name)
			}
		}
	}

	// Determine the final values of variables:
	//
	// 1.  Determine the final value of each variable:
	//     a.  If the variable's Value is set, expand the `$(var)` references to other
	//         variables in the .Value field; the sources of variables are the declared
	//         variables of the container and the service environment variables
	//     b.  If a source is defined for an environment variable, resolve the source
	// 2.  Create the container's environment in the order variables are declared
	// 3.  Add remaining service environment vars
	var (
		mappingFunc = expansion.MappingFuncFor(tmpEnv, serviceEnv)
	)
	for _, envVar := range container.Env {
		runtimeVal := envVar.Value
		if runtimeVal != "" {
			// Step 1a: expand variable references
			runtimeVal = expansion.Expand(runtimeVal, mappingFunc)
		} else if envVar.ValueFrom != nil {
			// Step 1b: resolve alternate env var sources
			switch {
			case envVar.ValueFrom.FieldRef != nil:
				runtimeVal, err = kl.assemblyFieldSelectorRuntimeValue(envVar.ValueFrom.FieldRef, assembly, assemblyIP)
				if err != nil {
					return result, err
				}
			case envVar.ValueFrom.ResourceFieldRef != nil:
				// defaultedAssembly, defaultedContainer, err := kl.defaultAssemblyLimitsForDownwardAPI(assembly, container)
				// if err != nil {
				// 	return result, err
				// }
				// runtimeVal, err = containerResourceRuntimeValue(envVar.ValueFrom.ResourceFieldRef, defaultedAssembly, defaultedContainer)
				// if err != nil {
				// 	return result, err
				// }
			case envVar.ValueFrom.SettingMapKeyRef != nil:
				cm := envVar.ValueFrom.SettingMapKeyRef
				name := cm.Name
				key := cm.Key
				optional := cm.Optional != nil && *cm.Optional
				settingMap, ok := settingMaps[name]
				if !ok {
					if kl.aranClient == nil {
						return result, fmt.Errorf("Couldn't get settingMap %v/%v, no aranClient defined", assembly.Namespace, name)
					}
					settingMap, err = kl.settingMapManager.GetSettingMap(assembly.Namespace, name)
					if err != nil {
						if errors.IsNotFound(err) && optional {
							// ignore error when marked optional
							continue
						}
						return result, err
					}
					settingMaps[name] = settingMap
				}
				runtimeVal, ok = settingMap.Data[key]
				if !ok {
					if optional {
						continue
					}
					return result, fmt.Errorf("Couldn't find key %v in SettingMap %v/%v", key, assembly.Namespace, name)
				}
			case envVar.ValueFrom.SecretKeyRef != nil:
				s := envVar.ValueFrom.SecretKeyRef
				name := s.Name
				key := s.Key
				optional := s.Optional != nil && *s.Optional
				secret, ok := secrets[name]
				if !ok {
					if kl.aranClient == nil {
						return result, fmt.Errorf("Couldn't get secret %v/%v, no aranClient defined", assembly.Namespace, name)
					}
					secret, err = kl.secretManager.GetSecret(assembly.Namespace, name)
					if err != nil {
						if errors.IsNotFound(err) && optional {
							// ignore error when marked optional
							continue
						}
						return result, err
					}
					secrets[name] = secret
				}
				runtimeValBytes, ok := secret.Data[key]
				if !ok {
					if optional {
						continue
					}
					return result, fmt.Errorf("Couldn't find key %v in Secret %v/%v", key, assembly.Namespace, name)
				}
				runtimeVal = string(runtimeValBytes)
			}
		}
		// Accesses apiserver+Assemblys.
		// So, the master may set service env vars, or kubelet may.  In case both are doing
		// it, we delete the key from the kubelet-generated ones so we don't have duplicate
		// env vars.
		// TODO: remove this next line once all platforms use apiserver+Assemblys.
		delete(serviceEnv, envVar.Name)

		tmpEnv[envVar.Name] = runtimeVal
	}

	// Append the env vars
	for k, v := range tmpEnv {
		result = append(result, rioruntime.EnvVar{Name: k, Value: v})
	}

	// Append remaining service env vars.
	for k, v := range serviceEnv {
		// Accesses apiserver+Assemblys.
		// So, the master may set service env vars, or kubelet may.  In case both are doing
		// it, we skip the key from the kubelet-generated ones so we don't have duplicate
		// env vars.
		// TODO: remove this next line once all platforms use apiserver+Assemblys.
		if _, present := tmpEnv[k]; !present {
			result = append(result, rioruntime.EnvVar{Name: k, Value: v})
		}
	}
	return result, nil
}

var masterServices = sets.NewString("rioos")

// getServiceEnvVarMap makes a map[string]string of env vars for services a
// assembly in namespace ns should see.
func (kl *Nodelet) getServiceEnvVarMap(ns string) (map[string]string, error) {
	var (
		serviceMap = make(map[string]*v1.Service)
		m          = make(map[string]string)
	)

	// Get all service resources from the master (via a cache),
	// and populate them into service environment variables.
	if kl.serviceLister == nil {
		// Kubelets without masters (e.g. plain GCE ContainerVM) don't set env vars.
		return m, nil
	}
	services, err := kl.serviceLister.List(labels.Everything())
	if err != nil {
		return m, fmt.Errorf("failed to list services when setting up env vars")
	}

	// project the services in namespace ns onto the master services
	for i := range services {
		service := services[i]
		// ignore services where ClusterIP is "None" or empty
		if !v1helper.IsServiceIPSet(service) {
			continue
		}
		serviceName := service.Name

		switch service.Namespace {
		// for the case whether the master service namespace is the namespace the assembly
		// is in, the assembly should receive all the services in the namespace.
		//
		// ordering of the case clauses below enforces this
		case ns:
			serviceMap[serviceName] = service
		case kl.masterServiceNamespace:
			if masterServices.Has(serviceName) {
				if _, exists := serviceMap[serviceName]; !exists {
					serviceMap[serviceName] = service
				}
			}
		}
	}

	mappedServices := []*v1.Service{}
	for key := range serviceMap {
		mappedServices = append(mappedServices, serviceMap[key])
	}

	for _, e := range envvars.FromServices(mappedServices) {
		m[e.Name] = e.Value
	}
	return m, nil
}

// AssemblyFieldSelectorRuntimeValue returns the runtime value of the given
// selector for a assembly.
func (kl *Nodelet) assemblyFieldSelectorRuntimeValue(fs *v1.ObjectFieldSelector, assembly *v1.Assembly, assemblyIP string) (string, error) {
	internalFieldPath, _, err := v1helper.ConvertDownwardAPIFieldLabel(fs.APIVersion, fs.FieldPath, "")
	if err != nil {
		return "", err
	}
	switch internalFieldPath {
	// case "spec.nodeName":
	// 	return assembly.Spec.NodeName, nil
	// case "spec.serviceAccountName":
	// 	return assembly.Spec.ServiceAccountName, nil
	case "status.hostIP":
		hostIP, err := kl.getHostIPAnyWay()
		if err != nil {
			return "", err
		}
		return hostIP.String(), nil
	case "status.assemblyIP":
		return assemblyIP, nil
	}
	return fieldpath.ExtractFieldPathAsString(assembly, internalFieldPath)
}

// containerResourceRuntimeValue returns the value of the provided container resource
// func containerResourceRuntimeValue(fs *v1.ResourceFieldSelector, assembly *v1.Assembly, container *v1.Container) (string, error) {
// 	containerName := fs.ContainerName
// 	if len(containerName) == 0 {
// 		return resource.ExtractContainerResourceValue(fs, container)
// 	}
// 	return resource.ExtractResourceValueByContainerName(fs, assembly, containerName)
// }

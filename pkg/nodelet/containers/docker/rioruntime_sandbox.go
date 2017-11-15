/*
Copyright 2016 The Rioos Authors.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package docker

import (
	"fmt"
	"net"
	"net/url"
	"sort"

	"github.com/golang/glog"
	runtimeapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	riotypes "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
)

// createAssemblySandbox creates a assembly sandbox and returns (assemblySandBoxID, message, error).
func (m *rioGenericRuntimeManager) createAssemblySandbox(assembly *v1.Assembly, attempt uint32) (string, string, error) {
	assemblySandboxConfig, err := m.generateAssemblySandboxConfig(assembly, attempt)
	if err != nil {
		message := fmt.Sprintf("GenerateAssemblySandboxConfig for assembly %q failed: %v", format.Assembly(assembly), err)
		glog.Error(message)
		return "", message, err
	}

	// Create assembly logs directory
	err = m.osInterface.MkdirAll(assemblySandboxConfig.LogDirectory, 0755)
	if err != nil {
		message := fmt.Sprintf("Create assembly log directory for assembly %q failed: %v", format.Assembly(assembly), err)
		glog.Errorf(message)
		return "", message, err
	}

	assemblySandBoxID, err := m.runtimeService.RunPodSandbox(assemblySandboxConfig)
	if err != nil {
		message := fmt.Sprintf("CreateAssemblySandbox for assembly %q failed: %v", format.Assembly(assembly), err)
		glog.Error(message)
		return "", message, err
	}

	return assemblySandBoxID, "", nil
}

// // generateAssemblySandboxConfig generates assembly sandbox config from v1.Assembly.
// func (m *rioGenericRuntimeManager) generateAssemblySandboxConfig(assembly *v1.Assembly, attempt uint32) (*runtimeapi.PodSandboxConfig, error) {
// 	asc := &runtimeapi.PodSandboxConfig{
// 		Metadata: &runtimeapi.PodSandboxMetadata{
// 			Name:      assembly.Name,
// 			Namespace: assembly.Namespace,
// 			Uid:       assembly.Id,
// 			Attempt:   attempt,
// 		},
// 		Labels:      newAssemblyLabels(assembly),
// 		Annotations: newAssemblyAnnotations(assembly),
// 	}
// 	return asc, nil
// }

// generateAssemblySandboxConfig generates assembly sandbox config from v1.Assembly.
func (m *rioGenericRuntimeManager) generateAssemblySandboxConfig(assembly *v1.Assembly, attempt uint32) (*runtimeapi.PodSandboxConfig, error) {
	// TODO: deprecating assemblysandbox resource requirements in favor of the assembly level cgroup
	// Refer https://github.com/rioos/rioos/issues/29871
	assemblyUID := string(assembly.UID)
	assemblySandboxConfig := &runtimeapi.PodSandboxConfig{
		Metadata: &runtimeapi.PodSandboxMetadata{
			Name:      assembly.Name,
			Namespace: assembly.Namespace,
			Uid:       assemblyUID,
			Attempt:   attempt,
		},
		Labels:      newAssemblyLabels(assembly),
		Annotations: newAssemblyAnnotations(assembly),
	}

	dnsServers, dnsSearches, useClusterFirstPolicy, err := m.runtimeHelper.GetClusterDNS(&v1.Assembly{})
	if err != nil {
		return nil, err
	}
	assemblySandboxConfig.DnsConfig = &runtimeapi.DNSConfig{
		Servers:  dnsServers,
		Searches: dnsSearches,
	}
	if useClusterFirstPolicy {
		assemblySandboxConfig.DnsConfig.Options = defaultDNSOptions
	}

	if !riocontainer.IsHostNetworkAssembly(assembly) {
		// TODO: Add domain support in new runtime interface
		// hostname, _, err := m.runtimeHelper.GenerateAssemblyHostNameAndDomain(assembly)
		hostname := "testassembly"
		if err != nil {
			return nil, err
		}
		assemblySandboxConfig.Hostname = hostname
	}

	logDir := buildAssemblyLogsDirectory(assembly.UID)
	assemblySandboxConfig.LogDirectory = logDir

	portMappings := []*runtimeapi.PortMapping{}
	// for _, c := range assembly.Spec.Containers {
	// 	containerPortMappings := riocontainer.MakePortMappings(&c)
	//
	// 	for idx := range containerPortMappings {
	// 		port := containerPortMappings[idx]
	// 		hostPort := int32(port.HostPort)
	// 		containerPort := int32(port.ContainerPort)
	// 		protocol := toRuntimeProtocol(port.Protocol)
	// 		portMappings = append(portMappings, &runtimeapi.PortMapping{
	// 			HostIp:        port.HostIP,
	// 			HostPort:      hostPort,
	// 			ContainerPort: containerPort,
	// 			Protocol:      protocol,
	// 		})
	// 	}
	//
	// }
	if len(portMappings) > 0 {
		assemblySandboxConfig.PortMappings = portMappings
	}

	lc, err := m.generateAssemblySandboxLinuxConfig(assembly)
	if err != nil {
		return nil, err
	}
	assemblySandboxConfig.Linux = lc

	return assemblySandboxConfig, nil
}

// generateAssemblySandboxLinuxConfig generates LinuxAssemblySandboxConfig from v1.Assembly.
func (m *rioGenericRuntimeManager) generateAssemblySandboxLinuxConfig(assembly *v1.Assembly) (*runtimeapi.LinuxPodSandboxConfig, error) {
	cgroupParent := "" //m.runtimeHelper.GetAssemblyCgroupParent(assembly)
	lc := &runtimeapi.LinuxPodSandboxConfig{
		CgroupParent: cgroupParent,
		SecurityContext: &runtimeapi.LinuxSandboxSecurityContext{
			Privileged: riocontainer.HasPrivilegedContainer(assembly),
		},
	}

	sysctls, err := getSysctlsFromAnnotations(assembly.Annotations)
	if err != nil {
		return nil, fmt.Errorf("failed to get sysctls from annotations %v for assembly %q: %v", assembly.Annotations, format.Assembly(assembly), err)
	}
	lc.Sysctls = sysctls

	if assembly.Spec != nil {
		sc := &v1.PodSecurityContext{}
		if sc.RunAsUser != nil {
			lc.SecurityContext.RunAsUser = &runtimeapi.Int64Value{Value: int64(*sc.RunAsUser)}
		}
		lc.SecurityContext.NamespaceOptions = &runtimeapi.NamespaceOption{
			// HostNetwork: assembly.Spec.HostNetwork,
			// HostIpc:     assembly.Spec.HostIPC,
			// HostPid:     assembly.Spec.HostPID,
		}

		if sc.FSGroup != nil {
			lc.SecurityContext.SupplementalGroups = append(lc.SecurityContext.SupplementalGroups, int64(*sc.FSGroup))
		}
		// if groups := m.runtimeHelper.GetExtraSupplementalGroupsForAssembly(assembly); len(groups) > 0 {
		// 	lc.SecurityContext.SupplementalGroups = append(lc.SecurityContext.SupplementalGroups, groups...)
		// }
		if sc.SupplementalGroups != nil {
			for _, sg := range sc.SupplementalGroups {
				lc.SecurityContext.SupplementalGroups = append(lc.SecurityContext.SupplementalGroups, int64(sg))
			}
		}
		if sc.SELinuxOptions != nil {
			lc.SecurityContext.SelinuxOptions = &runtimeapi.SELinuxOption{
				User:  sc.SELinuxOptions.User,
				Role:  sc.SELinuxOptions.Role,
				Type:  sc.SELinuxOptions.Type,
				Level: sc.SELinuxOptions.Level,
			}
		}
	}

	return lc, nil
}

// getNodeletSandboxes lists all (or just the running) sandboxes managed by nodelet.
func (m *rioGenericRuntimeManager) getNodeletSandboxes(all bool) ([]*runtimeapi.PodSandbox, error) {
	var filter *runtimeapi.PodSandboxFilter
	if !all {
		readyState := runtimeapi.PodSandboxState_SANDBOX_READY
		filter = &runtimeapi.PodSandboxFilter{
			State: &runtimeapi.PodSandboxStateValue{
				State: readyState,
			},
		}
	}

	resp, err := m.runtimeService.ListPodSandbox(filter)
	if err != nil {
		glog.Errorf("ListAssemblySandbox failed: %v", err)
		return nil, err
	}

	return resp, nil
}

// determineAssemblySandboxIP determines the IP address of the given assembly sandbox.
func (m *rioGenericRuntimeManager) determineAssemblySandboxIP(assemblyNamespace, assemblyName string, assemblySandbox *runtimeapi.PodSandboxStatus) string {
	if assemblySandbox.Network == nil {
		glog.Warningf("Assembly Sandbox status doesn't have network information, cannot report IP")
		return ""
	}
	ip := assemblySandbox.Network.Ip
	if len(ip) != 0 && net.ParseIP(ip) == nil {
		// ip could be an empty string if runtime is not responsible for the
		// IP (e.g., host networking).
		glog.Warningf("Assembly Sandbox reported an unparseable IP %v", ip)
		return ""
	}
	return ip
}

// getAssemblySandboxID gets the sandbox id by assemblyUID and returns ([]sandboxID, error).
// Param state could be nil in order to get all sandboxes belonging to same assembly.
func (m *rioGenericRuntimeManager) getSandboxIDByAssemblyUID(assemblyUID riotypes.UID, state *runtimeapi.PodSandboxState) ([]string, error) {
	filter := &runtimeapi.PodSandboxFilter{
		LabelSelector: map[string]string{types.RioosAssemblyUIDLabel: string(assemblyUID)},
	}
	if state != nil {
		filter.State = &runtimeapi.PodSandboxStateValue{
			State: *state,
		}
	}
	sandboxes, err := m.runtimeService.ListPodSandbox(filter)
	if err != nil {
		glog.Errorf("ListAssemblySandbox with assembly UID %q failed: %v", assemblyUID, err)
		return nil, err
	}

	if len(sandboxes) == 0 {
		return nil, nil
	}

	// Sort with newest first.
	sandboxIDs := make([]string, len(sandboxes))
	sort.Sort(assemblySandboxByCreated(sandboxes))
	for i, s := range sandboxes {
		sandboxIDs[i] = s.Id
	}

	return sandboxIDs, nil
}

// GetPortForward gets the endpoint the runtime will serve the port-forward request from.
func (m *rioGenericRuntimeManager) GetPortForward(assemblyName, assemblyNamespace string, assemblyUID riotypes.UID, ports []int32) (*url.URL, error) {
	sandboxIDs, err := m.getSandboxIDByAssemblyUID(assemblyUID, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to find sandboxID for assembly %s: %v", format.AssemblyDesc(assemblyName, assemblyNamespace, assemblyUID), err)
	}
	if len(sandboxIDs) == 0 {
		return nil, fmt.Errorf("failed to find sandboxID for assembly %s", format.AssemblyDesc(assemblyName, assemblyNamespace, assemblyUID))
	}
	req := &runtimeapi.PortForwardRequest{
		PodSandboxId: sandboxIDs[0],
		Port:         ports,
	}
	resp, err := m.runtimeService.PortForward(req)
	if err != nil {
		return nil, err
	}
	return url.Parse(resp.Url)
}

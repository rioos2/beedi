/*Copyright 2017 The Rioos Authors.*/

package rkt

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"io/ioutil"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	// "sync"
	"syscall"
	"time"

	appcschema "github.com/appc/spec/schema"
	appctypes "github.com/appc/spec/schema/types"
	"github.com/coreos/go-systemd/unit"
	rktapi "github.com/coreos/rkt/api/v1alpha"
	"github.com/docker/docker/pkg/term"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/credentialprovider"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/images"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/leaky"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/lifecycle"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/network/hairpin"
	proberesults "gitlab.com/rioos/beedi/pkg/nodelet/container/prober/results"
	"gitlab.com/rioos/beedi/pkg/nodelet/events"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/securitycontext"
	utilexec "gitlab.com/rioos/beedi/pkg/util/exec"
	"gitlab.com/rioos/beedi/pkg/util/selinux"
	utilstrings "gitlab.com/rioos/beedi/pkg/util/strings"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//riotypes "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/uuid"
	utilwait "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/remotecommand"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/flowcontrol"
	"golang.org/x/net/context"
	"google.golang.org/grpc"
)

const (
	RktType                      = "rkt"
	DefaultRktAPIServiceEndpoint = "localhost:15441"

	minimumRktBinVersion = "1.13.0"

	minimumRktApiVersion  = "1.0.0-alpha"
	minimumSystemdVersion = "219"

	systemdServiceDir = "/run/systemd/system"
	rktDataDir        = "/var/lib/rkt"
	rktLocalConfigDir = "/etc/rkt"

	rioosUnitPrefix              = "k8s_"
	unitRioosSection             = "X-Rioos"
	unitAssemblyUID              = "AssemblyUID"
	unitAssemblyName             = "AssemblyName"
	unitAssemblyNamespace        = "AssemblyNamespace"
	unitAssemblyHostNetwork      = "AssemblyHostNetwork"
	unitAssemblyNetworkNamespace = "AssemblyNetworkNamespace"

	k8sRktNodeletAnno                = "rkt.rioos.io/managed-by-nodelet"
	k8sRktNodeletAnnoValue           = "true"
	k8sRktContainerHashAnno          = "rkt.rioos.io/container-hash"
	k8sRktRestartCountAnno           = "rkt.rioos.io/restart-count"
	k8sRktTerminationMessagePathAnno = "rkt.rioos.io/termination-message-path"

	k8sRktLimitNoFileAnno = "systemd-unit-option.rkt.rioos.io/LimitNOFILE"

	// TODO(euank): This has significant security concerns as a stage1 image is
	// effectively root.
	// Furthermore, this (using an annotation) is a hack to pass an extra
	// non-portable argument in. It should not be relied on to be stable.
	// In the future, this might be subsumed by a first-class api object, or by a
	// kitchen-sink params object (#17064).
	// See discussion in #23944
	// Also, do we want more granularity than path-at-the-nodelet-level and
	// image/name-at-the-assembly-level?
	k8sRktStage1NameAnno = "rkt.alpha.rioos.io/stage1-name-override"
	dockerPrefix         = "docker://"

	authDir            = "auth.d"
	dockerAuthTemplate = `{"rktKind":"dockerAuth","rktVersion":"v1","registries":[%q],"credentials":{"user":%q,"password":%q}}`

	defaultRktAPIServiceAddr = "localhost:15441"

	// ndots specifies the minimum number of dots that a domain name must contain for the resolver to consider it as FQDN (fully-qualified)
	// we want to able to consider SRV lookup names like _dns._udp.rio-dns.default.svc to be considered relative.
	// hence, setting ndots to be 5.
	// TODO(yifan): Move this and dockertools.ndotsDNSOption to a common package.
	defaultDNSOption = "ndots:5"

	// Annotations for the ENTRYPOINT and CMD for an ACI that's converted from Docker image.
	// Taken from https://github.com/appc/docker2aci/blob/v0.12.3/lib/common/common.go#L33
	appcDockerEntrypoint  = "appc.io/docker/entrypoint"
	appcDockerCmd         = "appc.io/docker/cmd"
	appcDockerRegistryURL = "appc.io/docker/registryurl"
	appcDockerRepository  = "appc.io/docker/repository"

	// TODO(yifan): Reuse this const with Docker runtime.
	minimumGracePeriodInSeconds = 2

	// The network name of the network when no-op plugin is being used.
	// TODO(yifan): This is not ideal since today we cannot make the rkt's 'net.d' dir point to the
	// CNI directory specified by nodelet. Once that is fixed, we can just use the network config
	// under the CNI directory directly.
	// See https://github.com/coreos/rkt/pull/2312#issuecomment-200068370.
	defaultNetworkName = "rkt.rioos.io"

	// defaultRequestTimeout is the default timeout of rkt requests.
	// Value is slightly offset from 2 minutes to make timeouts due to this
	// constant recognizable.
	defaultRequestTimeout = 2*time.Minute - 1*time.Second

	etcHostsPath      = "/etc/hosts"
	etcResolvConfPath = "/etc/resolv.conf"
)

// Runtime implements the Containerruntime for rkt. The implementation
// uses systemd, so in order to run this runtime, systemd must be installed
// on the machine.
type Runtime struct {
	cli     cliInterface
	systemd systemdInterface
	// The grpc client for rkt api-service.
	apisvcConn *grpc.ClientConn
	apisvc     rktapi.PublicAPIClient
	config     *Config
	// TODO(yifan): Refactor this to be generic keyring.
	dockerKeyring credentialprovider.DockerKeyring

	containerRefManager *rioruntime.RefManager
	assemblyGetter      assemblyGetter
	runtimeHelper       rioruntime.RuntimeHelper
	recorder            record.EventRecorder
	livenessManager     proberesults.Manager
	imagePuller         images.ImageManager
	runner              rioruntime.HandlerRunner
	execer              utilexec.Interface
	os                  rioruntime.OSInterface

	// Network plugin manager.
	network *network.PluginManager

	// If true, the "hairpin mode" flag is set on container interfaces.
	// A false value means the nodelet just backs off from setting it,
	// it might already be true.
	configureHairpinMode bool

	// used for a systemd Exec, which requires the full path.
	touchPath   string
	nsenterPath string

	versions versions

	// requestTimeout is the timeout of rkt requests.
	requestTimeout time.Duration

	unitGetter unitServiceGetter
}

// Field of the X-Rioos directive of a systemd service file
type assemblyServiceDirective struct {
	id               string
	name             string
	namespace        string
	hostNetwork      bool
	networkNamespace rioruntime.InstanceID
}

var _ rioruntime.Containers = &Runtime{}
var _ rioruntime.DirectStreamingRuntime = &Runtime{}

// TODO(yifan): This duplicates the assemblyGetter in dockertools.
type assemblyGetter interface {
	GetAssemblyByUID(string) (*v1.Assembly, bool)
}

// cliInterface wrapps the command line calls for testing purpose.
type cliInterface interface {
	// RunCommand creates rkt commands and runs it with the given config.
	// If the config is nil, it will use the one inferred from rkt API service.
	RunCommand(config *Config, args ...string) (result []string, err error)
}

// unitServiceGetter wrapps the systemd open files for testing purpose
type unitServiceGetter interface {
	getRioosDirective(string) (assemblyServiceDirective, error)
	getNetworkNamespace(string, *rktapi.Pod) (rioruntime.InstanceID, error)
}

// New creates the rkt container runtime which implements the container runtime interface.
// It will test if the rkt binary is in the $PATH, and whether we can get the
// version of it. If so, creates the rkt container runtime, otherwise returns an error.
func New(
	config *Config,
	runtimeHelper rioruntime.RuntimeHelper,
	recorder record.EventRecorder,
	containerRefManager *rioruntime.RefManager,
	assemblyGetter assemblyGetter,
	livenessManager proberesults.Manager,
	httpClient types.HttpGetter,
	networkPlugin network.NetworkPlugin,
	hairpinMode bool,
	execer utilexec.Interface,
	os rioruntime.OSInterface,
	imageBackOff *flowcontrol.Backoff,
	serializeImagePulls bool,
	imagePullQPS float32,
	imagePullBurst int,
	requestTimeout time.Duration,
) (*Runtime, error) {

	// Create dbus connection.
	systemd, err := newSystemd()
	if err != nil {
		return nil, fmt.Errorf("rkt: cannot create systemd interface: %v", err)
	}

	// TODO(yifan): Use secure connection.
	apisvcConn, err := grpc.Dial(config.RktApiEndpoint, grpc.WithInsecure())
	if err != nil {
		return nil, fmt.Errorf("rkt: cannot connect to rkt api service: %v", err)
	}

	// TODO(yifan): Get the rkt path from API service.
	if config.Path == "" {
		// No default rkt path was set, so try to find one in $PATH.
		var err error
		config.Path, err = execer.LookPath("rkt")
		if err != nil {
			return nil, fmt.Errorf("cannot find rkt binary: %v", err)
		}
	}

	touchPath, err := execer.LookPath("touch")
	if err != nil {
		return nil, fmt.Errorf("cannot find touch binary: %v", err)
	}

	nsenterPath, err := execer.LookPath("nsenter")
	if err != nil {
		return nil, fmt.Errorf("cannot find nsenter binary: %v", err)
	}

	if requestTimeout == 0 {
		requestTimeout = defaultRequestTimeout
	}

	rkt := &Runtime{
		os:                  rioruntime.RealOS{},
		systemd:             systemd,
		apisvcConn:          apisvcConn,
		apisvc:              rktapi.NewPublicAPIClient(apisvcConn),
		config:              config,
		dockerKeyring:       credentialprovider.NewDockerKeyring(),
		containerRefManager: containerRefManager,
		assemblyGetter:      assemblyGetter,
		runtimeHelper:       runtimeHelper,
		recorder:            recorder,
		livenessManager:     livenessManager,
		network:             network.NewPluginManager(networkPlugin),
		execer:              execer,
		touchPath:           touchPath,
		nsenterPath:         nsenterPath,
		requestTimeout:      requestTimeout,
	}

	rkt.config, err = rkt.getConfig(rkt.config)
	if err != nil {
		return nil, fmt.Errorf("rkt: cannot get config from rkt api service: %v", err)
	}

	cmdRunner := rioruntime.DirectStreamingRunner(rkt)
	rkt.runner = lifecycle.NewHandlerRunner(httpClient, cmdRunner, rkt)

	// rkt.imagePuller = images.NewImageManager(recorder, rkt, imageBackOff, serializeImagePulls, imagePullQPS, imagePullBurst)

	if err := rkt.getVersions(); err != nil {
		return nil, fmt.Errorf("rkt: error getting version info: %v", err)
	}

	rkt.cli = rkt
	rkt.unitGetter = rkt

	return rkt, nil
}

func buildCommand(config *Config, args ...string) *exec.Cmd {
	cmd := exec.Command(config.Path)
	cmd.Args = append(cmd.Args, config.buildGlobalOptions()...)
	cmd.Args = append(cmd.Args, args...)
	return cmd
}

// convertToACName converts a string into ACName.
func convertToACName(name string) appctypes.ACName {
	// Note that as the 'name' already matches 'DNS_LABEL'
	// defined in pkg/api/types.go, there shouldn't be error or panic.
	acname, _ := appctypes.SanitizeACName(name)
	return *appctypes.MustACName(acname)
}

// RunCommand invokes rkt binary with arguments and returns the result
// from stdout in a list of strings. Each string in the list is a line.
// If config is non-nil, it will use the given config instead of the config
// inferred from rkt API service.
func (r *Runtime) RunCommand(config *Config, args ...string) ([]string, error) {
	if config == nil {
		config = r.config
	}
	glog.V(4).Infof("rkt: Run command: %q with config: %#v", args, config)

	var stdout, stderr bytes.Buffer

	cmd := buildCommand(config, args...)
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("failed to run %v: %v\nstdout: %v\nstderr: %v", args, err, stdout.String(), stderr.String())
	}
	return strings.Split(strings.TrimSpace(stdout.String()), "\n"), nil
}

// makeAssemblyServiceFileName constructs the unit file name for a assembly using its rkt assembly uuid.
func makeAssemblyServiceFileName(uuid string) string {
	// TODO(yifan): Add name for readability? We need to consider the
	// limit of the length.
	return fmt.Sprintf("%s%s.service", rioosUnitPrefix, uuid)
}

func getRktUUIDFromServiceFileName(filename string) string {
	return strings.TrimPrefix(strings.TrimSuffix(filename, path.Ext(filename)), rioosUnitPrefix)
}

// setIsolators sets the apps' isolators according to the security context and resource spec.
func setIsolators(app *appctypes.App, c *v1.Container, ctx *v1.SecurityContext) error {
	var isolators []appctypes.Isolator

	// Capabilities isolators.
	if ctx != nil {
		var addCaps, dropCaps []string

		if ctx.Capabilities != nil {
			addCaps, dropCaps = rioruntime.MakeCapabilities(ctx.Capabilities.Add, ctx.Capabilities.Drop)
		}
		if ctx.Privileged != nil && *ctx.Privileged {
			addCaps, dropCaps = allCapabilities(), []string{}
		}
		if len(addCaps) > 0 {
			set, err := appctypes.NewLinuxCapabilitiesRetainSet(addCaps...)
			if err != nil {
				return err
			}
			isolator, err := set.AsIsolator()
			if err != nil {
				return err
			}
			isolators = append(isolators, *isolator)
		}
		if len(dropCaps) > 0 {
			set, err := appctypes.NewLinuxCapabilitiesRevokeSet(dropCaps...)
			if err != nil {
				return err
			}
			isolator, err := set.AsIsolator()
			if err != nil {
				return err
			}
			isolators = append(isolators, *isolator)
		}
	}

	// Resources isolators.
	type resource struct {
		limit   string
		request string
	}

	// If limit is empty, populate it with request and vice versa.
	resources := make(map[v1.ResourceName]*resource)
	for name, quantity := range c.Resources.Limits {
		resources[name] = &resource{limit: quantity.String(), request: quantity.String()}
	}
	for name, quantity := range c.Resources.Requests {
		r, ok := resources[name]
		if ok {
			r.request = quantity.String()
			continue
		}
		resources[name] = &resource{limit: quantity.String(), request: quantity.String()}
	}

	for name, res := range resources {
		switch name {
		case v1.ResourceCPU:
			cpu, err := appctypes.NewResourceCPUIsolator(res.request, res.limit)
			if err != nil {
				return err
			}
			isolators = append(isolators, cpu.AsIsolator())
		case v1.ResourceMemory:
			memory, err := appctypes.NewResourceMemoryIsolator(res.request, res.limit)
			if err != nil {
				return err
			}
			isolators = append(isolators, memory.AsIsolator())
		default:
			return fmt.Errorf("resource type not supported: %v", name)
		}
	}

	mergeIsolators(app, isolators)
	return nil
}

// mergeIsolators replaces the app.Isolators with isolators.
func mergeIsolators(app *appctypes.App, isolators []appctypes.Isolator) {
	for _, is := range isolators {
		found := false
		for j, js := range app.Isolators {
			if is.Name.Equals(js.Name) {
				switch is.Name {
				case appctypes.LinuxCapabilitiesRetainSetName:
					// TODO(yifan): More fine grain merge for capability set instead of override.
					fallthrough
				case appctypes.LinuxCapabilitiesRevokeSetName:
					fallthrough
				case appctypes.ResourceCPUName:
					fallthrough
				case appctypes.ResourceMemoryName:
					app.Isolators[j] = is
				default:
					panic(fmt.Sprintf("unexpected isolator name: %v", is.Name))
				}
				found = true
				break
			}
		}
		if !found {
			app.Isolators = append(app.Isolators, is)
		}
	}
}

// mergeEnv merges the optEnv with the image's environments.
// The environments defined in the image will be overridden by
// the ones with the same name in optEnv.
func mergeEnv(app *appctypes.App, optEnv []rioruntime.EnvVar) {
	envMap := make(map[string]string)
	for _, e := range app.Environment {
		envMap[e.Name] = e.Value
	}
	for _, e := range optEnv {
		envMap[e.Name] = e.Value
	}
	app.Environment = nil
	for name, value := range envMap {
		app.Environment = append(app.Environment, appctypes.EnvironmentVariable{
			Name:  name,
			Value: value,
		})
	}
}

// mergeMounts merges the mountPoints with the image's mount points.
// The mount points defined in the image will be overridden by the ones
// with the same container path.
func mergeMounts(app *appctypes.App, mountPoints []appctypes.MountPoint) {
	mountMap := make(map[string]appctypes.MountPoint)
	for _, m := range app.MountPoints {
		mountMap[m.Path] = m
	}
	for _, m := range mountPoints {
		mountMap[m.Path] = m
	}
	app.MountPoints = nil
	for _, mount := range mountMap {
		app.MountPoints = append(app.MountPoints, mount)
	}
}

// mergePortMappings merges the containerPorts with the image's container ports.
// The port mappings defined in the image will be overridden by the ones
// with the same name in optPortMappings.
func mergePortMappings(app *appctypes.App, containerPorts []appctypes.Port) {
	portMap := make(map[appctypes.ACName]appctypes.Port)
	for _, p := range app.Ports {
		portMap[p.Name] = p
	}
	for _, p := range containerPorts {
		portMap[p.Name] = p
	}
	app.Ports = nil
	for _, port := range portMap {
		app.Ports = append(app.Ports, port)
	}
}

func verifyNonRoot(app *appctypes.App, ctx *v1.SecurityContext) error {
	if ctx != nil && ctx.RunAsNonRoot != nil && *ctx.RunAsNonRoot {
		if ctx.RunAsUser != nil && *ctx.RunAsUser == 0 {
			return fmt.Errorf("container's runAsUser breaks non-root policy")
		}
		if ctx.RunAsUser == nil && app.User == "0" {
			return fmt.Errorf("container has no runAsUser and image will run as root")
		}
	}
	return nil
}

func setSupplementalGIDs(app *appctypes.App, assemblyCtx *v1.PodSecurityContext, supplementalGids []int64) {
	if assemblyCtx != nil || len(supplementalGids) != 0 {
		app.SupplementaryGIDs = app.SupplementaryGIDs[:0]
	}
	if assemblyCtx != nil {
		for _, v := range assemblyCtx.SupplementalGroups {
			app.SupplementaryGIDs = append(app.SupplementaryGIDs, int(v))
		}
		if assemblyCtx.FSGroup != nil {
			app.SupplementaryGIDs = append(app.SupplementaryGIDs, int(*assemblyCtx.FSGroup))
		}
	}
	for _, v := range supplementalGids {
		app.SupplementaryGIDs = append(app.SupplementaryGIDs, int(v))
	}
}

// setApp merges the container spec with the image's manifest.
func setApp(imgManifest *appcschema.ImageManifest, c *v1.Container,
	mountPoints []appctypes.MountPoint, containerPorts []appctypes.Port, envs []rioruntime.EnvVar,
	ctx *v1.SecurityContext, assemblyCtx *v1.PodSecurityContext, supplementalGids []int64) error {

	app := imgManifest.App

	// Set up Exec.
	var command, args []string
	cmd, ok := imgManifest.Annotations.Get(appcDockerEntrypoint)
	if ok {
		err := json.Unmarshal([]byte(cmd), &command)
		if err != nil {
			return fmt.Errorf("cannot unmarshal ENTRYPOINT %q: %v", cmd, err)
		}
	}
	ag, ok := imgManifest.Annotations.Get(appcDockerCmd)
	if ok {
		err := json.Unmarshal([]byte(ag), &args)
		if err != nil {
			return fmt.Errorf("cannot unmarshal CMD %q: %v", ag, err)
		}
	}
	userCommand, userArgs := rioruntime.ExpandContainerCommandAndArgs(c, envs)

	if len(userCommand) > 0 {
		command = userCommand
		args = nil // If 'command' is specified, then drop the default args.
	}
	if len(userArgs) > 0 {
		args = userArgs
	}

	exec := append(command, args...)
	if len(exec) > 0 {
		app.Exec = exec
	}

	// Set UID and GIDs.
	if err := verifyNonRoot(app, ctx); err != nil {
		return err
	}
	if ctx != nil && ctx.RunAsUser != nil {
		app.User = strconv.Itoa(int(*ctx.RunAsUser))
	}
	setSupplementalGIDs(app, assemblyCtx, supplementalGids)

	// If 'User' or 'Group' are still empty at this point,
	// then apply the root UID and GID.
	// TODO(yifan): If only the GID is empty, rkt should be able to determine the GID
	// using the /etc/passwd file in the image.
	// See https://github.com/appc/docker2aci/issues/175.
	// Maybe we can remove this check in the future.
	if app.User == "" {
		app.User = "0"
		app.Group = "0"
	}
	if app.Group == "" {
		return fmt.Errorf("cannot determine the GID of the app %q", imgManifest.Name)
	}

	// Set working directory.
	if len(c.WorkingDir) > 0 {
		app.WorkingDirectory = c.WorkingDir
	}

	// Notes that we don't create Mounts section in the assembly manifest here,
	// as Mounts will be automatically generated by rkt.
	mergeMounts(app, mountPoints)
	mergeEnv(app, envs)
	mergePortMappings(app, containerPorts)

	return setIsolators(app, c, ctx)
}

// makePodManifest transforms a nodelet assembly spec to the rkt assembly manifest.
func (r *Runtime) makePodManifest(assembly *v1.Assembly, assemblyIP string, pullSecrets []v1.Secret) (*appcschema.PodManifest, error) {
	manifest := appcschema.BlankPodManifest()

	ctx, cancel := context.WithTimeout(context.Background(), r.requestTimeout)
	defer cancel()
	listResp, err := r.apisvc.ListPods(ctx, &rktapi.ListPodsRequest{
		Detail:  true,
		Filters: rioosAssemblyFilters(assembly.UID),
	})
	if err != nil {
		return nil, fmt.Errorf("couldn't list assemblys: %v", err)
	}

	restartCount := 0
	for _, assembly := range listResp.Pods {
		manifest := &appcschema.PodManifest{}
		err = json.Unmarshal(assembly.Manifest, manifest)
		if err != nil {
			glog.Warningf("rkt: error unmatshaling assembly manifest: %v", err)
			continue
		}

		if countString, ok := manifest.Annotations.Get(k8sRktRestartCountAnno); ok {
			num, err := strconv.Atoi(countString)
			if err != nil {
				glog.Warningf("rkt: error reading restart count on assembly: %v", err)
				continue
			}
			if num+1 > restartCount {
				restartCount = num + 1
			}
		}
	}

	// requiresPrivileged := false
	manifest.Annotations.Set(*appctypes.MustACIdentifier(k8sRktNodeletAnno), k8sRktNodeletAnnoValue)
	manifest.Annotations.Set(*appctypes.MustACIdentifier(types.RioosAssemblyUIDLabel), string(assembly.UID))
	manifest.Annotations.Set(*appctypes.MustACIdentifier(types.RioosAssemblyNameLabel), assembly.Name)
	manifest.Annotations.Set(*appctypes.MustACIdentifier(types.RioosAssemblyNamespaceLabel), assembly.Namespace)
	manifest.Annotations.Set(*appctypes.MustACIdentifier(types.RioosContainerNameLabel), leaky.AssemblyInfraContainerName)
	manifest.Annotations.Set(*appctypes.MustACIdentifier(k8sRktRestartCountAnno), strconv.Itoa(restartCount))
	if stage1Name, ok := assembly.Annotations[k8sRktStage1NameAnno]; ok {
		// requiresPrivileged = true
		manifest.Annotations.Set(*appctypes.MustACIdentifier(k8sRktStage1NameAnno), stage1Name)
	}

	// for _, c := range assembly. Spec.Containers {
	// 	err := r.newAppcRuntimeApp(assembly, assemblyIP, c, requiresPrivileged, pullSecrets, manifest)
	// 	if err != nil {
	// 		return nil, err
	// 	}
	// }

	// TODO(yifan): Set assembly-level isolators once it's supported in rioos.
	return manifest, nil
}

func copyfile(src, dst string) error {
	data, err := ioutil.ReadFile(src)
	if err != nil {
		return err
	}
	return ioutil.WriteFile(dst, data, 0644)
}

// TODO(yifan): Can make rkt handle this when '--net=host'. See https://github.com/coreos/rkt/issues/2430.
func makeHostNetworkMount(opts *rioruntime.RunContainerOptions) (*rioruntime.Mount, *rioruntime.Mount, error) {
	mountHosts, mountResolvConf := true, true
	for _, mnt := range opts.Mounts {
		switch mnt.ContainerPath {
		case etcHostsPath:
			mountHosts = false
		case etcResolvConfPath:
			mountResolvConf = false
		}
	}

	var hostsMount, resolvMount rioruntime.Mount
	if mountHosts {
		hostsPath := filepath.Join(opts.AssemblyContainerDir, "etc-hosts")
		if err := copyfile(etcHostsPath, hostsPath); err != nil {
			return nil, nil, err
		}
		hostsMount = rioruntime.Mount{
			Name:          "rioos-hostnetwork-hosts-conf",
			ContainerPath: etcHostsPath,
			HostPath:      hostsPath,
		}
		opts.Mounts = append(opts.Mounts, hostsMount)
	}

	if mountResolvConf {
		resolvPath := filepath.Join(opts.AssemblyContainerDir, "etc-resolv-conf")
		if err := copyfile(etcResolvConfPath, resolvPath); err != nil {
			return nil, nil, err
		}
		resolvMount = rioruntime.Mount{
			Name:          "rioos-hostnetwork-resolv-conf",
			ContainerPath: etcResolvConfPath,
			HostPath:      resolvPath,
		}
		opts.Mounts = append(opts.Mounts, resolvMount)
	}
	return &hostsMount, &resolvMount, nil
}

// assemblyFinishedMarkerPath returns the path to a file which should be used to
// indicate the assembly exiting, and the time thereof.
// If the file at the path does not exist, the assembly should not be exited. If it
// does exist, then the ctime of the file should indicate the time the assembly
// exited.
func assemblyFinishedMarkerPath(assemblyDir string, rktUID string) string {
	return filepath.Join(assemblyDir, "finished-"+rktUID)
}

func assemblyFinishedMarkCommand(touchPath, assemblyDir, rktUID string) string {
	// TODO, if the path has a `'` character in it, this breaks.
	return touchPath + " " + assemblyFinishedMarkerPath(assemblyDir, rktUID)
}

// assemblyFinishedAt returns the time that a assembly exited, or a zero time if it has
// not.
func (r *Runtime) assemblyFinishedAt(assemblyUID string, rktUID string) time.Time {
	markerFile := assemblyFinishedMarkerPath("r.runtimeHelper.GetAssemblyDir(assemblyUID)", rktUID)
	stat, err := r.os.Stat(markerFile)
	if err != nil {
		if !os.IsNotExist(err) {
			glog.Warningf("rkt: unexpected fs error checking assembly finished marker: %v", err)
		}
		return time.Time{}
	}
	return stat.ModTime()
}

func (r *Runtime) makeContainerLogMount(opts *rioruntime.RunContainerOptions, container *v1.Container) (*rioruntime.Mount, error) {
	if opts.AssemblyContainerDir == "" || container.TerminationMessagePath == "" {
		return nil, nil
	}

	// In docker runtime, the container log path contains the container ID.
	// However, for rkt runtime, we cannot get the container ID before the
	// the container is launched, so here we generate a random uuid to enable
	// us to map a container's termination message path to a unique log file
	// on the disk.
	randomUID := uuid.NewUUID()
	containerLogPath := path.Join(opts.AssemblyContainerDir, string(randomUID))
	fs, err := r.os.Create(containerLogPath)
	if err != nil {
		return nil, err
	}

	if err := fs.Close(); err != nil {
		return nil, err
	}

	mnt := rioruntime.Mount{
		// Use a random name for the termination message mount, so that
		// when a container restarts, it will not overwrite the old termination
		// message.
		Name:          fmt.Sprintf("termination-message-%s", randomUID),
		ContainerPath: container.TerminationMessagePath,
		HostPath:      containerLogPath,
		ReadOnly:      false,
	}
	opts.Mounts = append(opts.Mounts, mnt)

	return &mnt, nil
}

func (r *Runtime) newAppcRuntimeApp(assembly *v1.Assembly, assemblyIP string, c v1.Container, requiresPrivileged bool, pullSecrets []v1.Secret, manifest *appcschema.PodManifest) error {
	var annotations appctypes.Annotations = []appctypes.Annotation{
		{
			Name:  *appctypes.MustACIdentifier(k8sRktContainerHashAnno),
			Value: strconv.FormatUint(rioruntime.HashContainerLegacy(&c), 10),
		},
		{
			Name:  *appctypes.MustACIdentifier(types.RioosContainerNameLabel),
			Value: c.Name,
		},
	}

	if requiresPrivileged && !securitycontext.HasPrivilegedRequest(&c) {
		return fmt.Errorf("cannot make %q: running a custom stage1 requires a privileged security context", format.Assembly(assembly))
	}
	// imageRef, _, err := r.imagePuller.EnsureImageExists(assembly, &c, pullSecrets)
	// if err != nil {
	// 	return err
	// }
	imageRef := ""
	imgManifest, err := r.getImageManifest(c.Image)
	if err != nil {
		return err
	}

	if imgManifest.App == nil {
		imgManifest.App = new(appctypes.App)
	}

	hash, err := appctypes.NewHash(imageRef)
	if err != nil {
		return err
	}

	// TODO: determine how this should be handled for rkt
	opts, _, err := r.runtimeHelper.GenerateRunContainerOptions(&v1.AssemblyFactory{}, &c, assemblyIP)
	if err != nil {
		return err
	}

	// Create additional mount for termintation message path.
	mount, err := r.makeContainerLogMount(opts, &c)
	if err != nil {
		return err
	}
	mounts := append(opts.Mounts, *mount)
	annotations = append(annotations, appctypes.Annotation{
		Name:  *appctypes.MustACIdentifier(k8sRktTerminationMessagePathAnno),
		Value: mount.HostPath,
	})

	// If run in 'hostnetwork' mode, then copy the host's /etc/resolv.conf and /etc/hosts,
	// and add mounts.
	if rioruntime.IsHostNetworkAssembly(assembly) {
		hostsMount, resolvMount, err := makeHostNetworkMount(opts)
		if err != nil {
			return err
		}
		mounts = append(mounts, *hostsMount, *resolvMount)
	}

	supplementalGids := []int64{} // r.runtimeHelper.GetExtraSupplementalGroupsForAssembly(assembly)
	ctx := securitycontext.DetermineEffectiveSecurityContext(&v1.AssemblyFactory{}, &c)

	volumes, mountPoints := convertRioMounts(mounts)
	containerPorts, hostPorts := convertRioPortMappings(opts.PortMappings)

	if err := setApp(imgManifest, &c, mountPoints, containerPorts, opts.Envs, ctx, &v1.PodSecurityContext{}, supplementalGids); err != nil {
		return err
	}

	ra := appcschema.RuntimeApp{
		Name:        convertToACName(c.Name),
		Image:       appcschema.RuntimeImage{ID: *hash},
		App:         imgManifest.App,
		Annotations: annotations,
	}

	if c.SecurityContext != nil && c.SecurityContext.ReadOnlyRootFilesystem != nil {
		ra.ReadOnlyRootFS = *c.SecurityContext.ReadOnlyRootFilesystem
	}

	manifest.Apps = append(manifest.Apps, ra)
	manifest.Volumes = append(manifest.Volumes, volumes...)
	manifest.Ports = append(manifest.Ports, hostPorts...)

	return nil
}

func runningRioosAssemblyFilters(uid string) []*rktapi.PodFilter {
	return []*rktapi.PodFilter{
		{
			States: []rktapi.PodState{
				rktapi.PodState_POD_STATE_RUNNING,
			},
			Annotations: []*rktapi.KeyValue{
				{
					Key:   k8sRktNodeletAnno,
					Value: k8sRktNodeletAnnoValue,
				},
				{
					Key:   types.RioosAssemblyUIDLabel,
					Value: string(uid),
				},
			},
		},
	}
}

func rioosAssemblyFilters(uid string) []*rktapi.PodFilter {
	return []*rktapi.PodFilter{
		{
			Annotations: []*rktapi.KeyValue{
				{
					Key:   k8sRktNodeletAnno,
					Value: k8sRktNodeletAnnoValue,
				},
				{
					Key:   types.RioosAssemblyUIDLabel,
					Value: string(uid),
				},
			},
		},
	}
}

func rioosAssemblysFilters() []*rktapi.PodFilter {
	return []*rktapi.PodFilter{
		{
			Annotations: []*rktapi.KeyValue{
				{
					Key:   k8sRktNodeletAnno,
					Value: k8sRktNodeletAnnoValue,
				},
			},
		},
	}
}

func newUnitOption(section, name, value string) *unit.UnitOption {
	return &unit.UnitOption{Section: section, Name: name, Value: value}
}

// apiAssemblyToruntimeAssembly converts an v1.Assembly to nodelet/container.Assembly.
func apiAssemblyToruntimeAssembly(uuid string, assembly *v1.Assembly) *rioruntime.Assembly {
	p := &rioruntime.Assembly{
		ID:        assembly.UID,
		Name:      assembly.Name,
		Namespace: assembly.Namespace,
	}
	// for i := range assembly. Spec.Containers {
	// 	c := &assembly. Spec.Containers[i]
	// 	p.Containers = append(p.Containers, &rioruntime.Container{
	// 		ID:    buildInstanceID(&containerID{uuid, c.Name}),
	// 		Name:  c.Name,
	// 		Image: c.Image,
	// 		Hash:  rioruntime.HashContainerLegacy(c),
	// 	})
	// }
	return p
}

// serviceFilePath returns the absolute path of the service file.
func serviceFilePath(serviceName string) string {
	return path.Join(systemdServiceDir, serviceName)
}

// shouldCreateNetns returns true if:
// The assembly does not run in host network. And
// The assembly runs inside a netns created outside of rkt.
func (r *Runtime) shouldCreateNetns(assembly *v1.Assembly) bool {
	return !rioruntime.IsHostNetworkAssembly(assembly) && r.network.PluginName() != network.DefaultPluginName
}

// usesRktHostNetwork returns true if:
// The assembly runs in the host network. Or
// The assembly runs inside a netns created outside of rkt.
func (r *Runtime) usesRktHostNetwork(assembly *v1.Assembly) bool {
	return rioruntime.IsHostNetworkAssembly(assembly) || r.shouldCreateNetns(assembly)
}

// generateRunCommand crafts a 'rkt run-prepared' command with necessary parameters.
func (r *Runtime) generateRunCommand(assembly *v1.Assembly, uuid, networkNamespaceID string) (string, error) {
	config := *r.config
	privileged := true

	// for _, c := range assembly. Spec.Containers {
	// 	ctx := securitycontext.DetermineEffectiveSecurityContext(&v1.AssemblyFactory{}, &c)
	// 	if ctx == nil || ctx.Privileged == nil || *ctx.Privileged == false {
	// 		privileged = false
	// 		break
	// 	}
	// }

	// Use "all-run" insecure option (https://github.com/coreos/rkt/pull/2983) to take care
	// of privileged assembly.
	// TODO(yifan): Have more granular app-level control of the insecure options.
	// See: https://github.com/coreos/rkt/issues/2996.
	if privileged {
		config.InsecureOptions = fmt.Sprintf("%s,%s", config.InsecureOptions, "all-run")
	}

	runPrepared := buildCommand(&config, "run-prepared").Args

	var hostname string
	var err error

	osInfos, err := getOSReleaseInfo()
	if err != nil {
		glog.Warningf("rkt: Failed to read the os release info: %v", err)
	} else {
		// Overlay fs is not supported for SELinux yet on many distros.
		// See https://github.com/coreos/rkt/issues/1727#issuecomment-173203129.
		// For now, coreos carries a patch to support it: https://github.com/coreos/coreos-overlay/pull/1703
		if osInfos["ID"] != "coreos" { // && assembly. Spec.SecurityContext != nil && assembly. Spec.SecurityContext.SELinuxOptions != nil
			runPrepared = append(runPrepared, "--no-overlay=true")
		}
	}

	// Apply '--net=host' to assembly that is running on host network or inside a network namespace.
	if r.usesRktHostNetwork(assembly) {
		runPrepared = append(runPrepared, "--net=host")
	} else {
		runPrepared = append(runPrepared, fmt.Sprintf("--net=%s", defaultNetworkName))
	}

	if rioruntime.IsHostNetworkAssembly(assembly) {
		// TODO(yifan): Let runtimeHelper.GenerateAssemblyHostNameAndDomain() to handle this.
		hostname, err = r.os.Hostname()
		if err != nil {
			return "", err
		}
	} else {
		// Setup DNS.
		dnsServers, dnsSearches, _, err := r.runtimeHelper.GetClusterDNS(&v1.AssemblyFactory{})
		if err != nil {
			return "", err
		}
		for _, server := range dnsServers {
			runPrepared = append(runPrepared, fmt.Sprintf("--dns=%s", server))
		}
		for _, search := range dnsSearches {
			runPrepared = append(runPrepared, fmt.Sprintf("--dns-search=%s", search))
		}
		if len(dnsServers) > 0 || len(dnsSearches) > 0 {
			runPrepared = append(runPrepared, fmt.Sprintf("--dns-opt=%s", defaultDNSOption))
		}

		// TODO(yifan): host domain is not being used.
		// hostname, _, err = r.runtimeHelper.GenerateAssemblyHostNameAndDomain(assembly)
		hostname = "testassembly"
		if err != nil {
			return "", err
		}
	}

	runPrepared = append(runPrepared, fmt.Sprintf("--hostname=%s", hostname))
	runPrepared = append(runPrepared, uuid)

	if r.shouldCreateNetns(assembly) {
		// Drop the `rkt run-prepared` into the network namespace we
		// created.
		// TODO: switch to 'ip netns exec' once we can depend on a new
		// enough version that doesn't have bugs like
		// https://bugzilla.redhat.com/show_bug.cgi?id=882047
		nsenterExec := []string{r.nsenterPath, "--net=" + netnsPathFromName(networkNamespaceID), "--"}
		runPrepared = append(nsenterExec, runPrepared...)
	}

	return strings.Join(runPrepared, " "), nil
}

func (r *Runtime) cleanupAssemblyNetwork(assembly *v1.Assembly, networkNamespace rioruntime.InstanceID) error {
	// No-op if the assembly is not running in a created netns.
	if !r.shouldCreateNetns(assembly) {
		return nil
	}

	glog.V(3).Infof("Calling network plugin %s to tear down assembly for %s", r.network.PluginName(), format.Assembly(assembly))
	// teardownErr := r.network.TearDownPod(assembly.Namespace, assembly.Name, networkNamespace)
	// if teardownErr != nil {
	// 	glog.Error(teardownErr)
	// }

	if _, err := r.execer.Command("ip", "netns", "del", networkNamespace.ID).Output(); err != nil {
		return fmt.Errorf("rkt: Failed to remove network namespace for assembly %s: %v", format.Assembly(assembly), err)
	}

	return nil
}

func (r *Runtime) prepareAssemblyArgs(manifest *appcschema.PodManifest, manifestFileName string) []string {
	// Order of precedence for the stage1:
	// 1) assembly annotation (stage1 name)
	// 2) nodelet configured stage1 (stage1 path)
	// 3) empty; whatever rkt's compiled to default to
	stage1ImageCmd := ""
	if r.config.Stage1Image != "" {
		stage1ImageCmd = "--stage1-name=" + r.config.Stage1Image
	}
	if stage1Name, ok := manifest.Annotations.Get(k8sRktStage1NameAnno); ok {
		stage1ImageCmd = "--stage1-name=" + stage1Name
	}

	// Run 'rkt prepare' to get the rkt UUID.
	cmds := []string{"prepare", "--quiet", "--assembly-manifest", manifestFileName}
	if stage1ImageCmd != "" {
		cmds = append(cmds, stage1ImageCmd)
	}
	return cmds
}

func (r *Runtime) getSelinuxContext(opt *v1.SELinuxOptions) (string, error) {
	selinuxRunner := selinux.NewSELinuxRunner()
	str, err := selinuxRunner.Getfilecon(r.config.Dir)
	if err != nil {
		return "", err
	}

	ctx := strings.SplitN(str, ":", 4)
	if len(ctx) != 4 {
		return "", fmt.Errorf("malformated selinux context")
	}

	if opt.User != "" {
		ctx[0] = opt.User
	}
	if opt.Role != "" {
		ctx[1] = opt.Role
	}
	if opt.Type != "" {
		ctx[2] = opt.Type
	}
	if opt.Level != "" {
		ctx[3] = opt.Level
	}

	return strings.Join(ctx, ":"), nil
}

// From the generateName or the assemblyName return a basename for improving the logging with the Journal
// journalctl -t assemblyBaseName
func constructSyslogIdentifier(generateName string, assemblyName string) string {
	if len(generateName) > 1 && generateName[len(generateName)-1] == '-' {
		return generateName[0 : len(generateName)-1]
	}
	if len(generateName) > 0 {
		return generateName
	}
	return assemblyName
}

// Setup additional systemd field specified in the Assembly Annotation
func setupSystemdCustomFields(annotations map[string]string, unitOptionArray []*unit.UnitOption) ([]*unit.UnitOption, error) {
	// LimitNOFILE
	if strSize := annotations[k8sRktLimitNoFileAnno]; strSize != "" {
		size, err := strconv.Atoi(strSize)
		if err != nil {
			return unitOptionArray, err
		}
		if size < 1 {
			return unitOptionArray, fmt.Errorf("invalid value for %s: %s", k8sRktLimitNoFileAnno, strSize)
		}
		unitOptionArray = append(unitOptionArray, newUnitOption("Service", "LimitNOFILE", strSize))
	}

	return unitOptionArray, nil
}

// prepareAssembly will:
//
// 1. Invoke 'rkt prepare' to prepare the assembly, and get the rkt assembly uuid.
// 2. Create the unit file and save it under systemdUnitDir.
//
// On success, it will return a string that represents name of the unit file
// and the runtime assembly.
func (r *Runtime) prepareAssembly(assembly *v1.Assembly, assemblyIP string, pullSecrets []v1.Secret, networkNamespaceID string) (string, *rioruntime.Assembly, error) {
	// Generate the appc assembly manifest from the k8s assembly spec.
	manifest, err := r.makePodManifest(assembly, assemblyIP, pullSecrets)
	if err != nil {
		return "", nil, err
	}
	manifestFile, err := ioutil.TempFile("", fmt.Sprintf("manifest-%s-", assembly.Name))
	if err != nil {
		return "", nil, err
	}
	defer func() {
		manifestFile.Close()
		if err := r.os.Remove(manifestFile.Name()); err != nil {
			glog.Warningf("rkt: Cannot remove temp manifest file %q: %v", manifestFile.Name(), err)
		}
	}()

	data, err := json.Marshal(manifest)
	if err != nil {
		return "", nil, err
	}

	glog.V(4).Infof("Generating assembly manifest for assembly %q: %v", format.Assembly(assembly), string(data))
	// Since File.Write returns error if the written length is less than len(data),
	// so check error is enough for us.
	if _, err := manifestFile.Write(data); err != nil {
		return "", nil, err
	}

	prepareCmd := r.prepareAssemblyArgs(manifest, manifestFile.Name())
	output, err := r.cli.RunCommand(nil, prepareCmd...)
	if err != nil {
		return "", nil, err
	}
	if len(output) != 1 {
		return "", nil, fmt.Errorf("invalid output from 'rkt prepare': %v", output)
	}
	uuid := output[0]
	glog.V(4).Infof("'rkt prepare' returns %q", uuid)

	// Create systemd service file for the rkt assembly.
	runPrepared, err := r.generateRunCommand(assembly, uuid, networkNamespaceID)
	if err != nil {
		return "", nil, fmt.Errorf("failed to generate 'rkt run-prepared' command: %v", err)
	}

	// TODO handle assembly.Spec.HostPID
	// TODO handle assembly.Spec.HostIPC

	// TODO per container finishedAt, not just per assembly
	markAssemblyFinished := assemblyFinishedMarkCommand(r.touchPath, "r.runtimeHelper.GetAssemblyDir(assembly.UID)", uuid)

	hostNetwork := rioruntime.IsHostNetworkAssembly(assembly)
	units := []*unit.UnitOption{
		newUnitOption("Service", "ExecStart", runPrepared),
		newUnitOption("Service", "ExecStopPost", markAssemblyFinished),
		// This enables graceful stop.
		newUnitOption("Service", "KillMode", "mixed"),
		newUnitOption("Service", "TimeoutStopSec", fmt.Sprintf("%ds", getAssemblyTerminationGracePeriodInSecond(assembly))),
		// Ops helpers
		newUnitOption("Unit", "Description", assembly.Name),
		newUnitOption("Service", "SyslogIdentifier", constructSyslogIdentifier(assembly.GenerateName, assembly.Name)),
		// Track assembly info for garbage collection
		newUnitOption(unitRioosSection, unitAssemblyUID, string(assembly.UID)),
		newUnitOption(unitRioosSection, unitAssemblyName, assembly.Name),
		newUnitOption(unitRioosSection, unitAssemblyNamespace, assembly.Namespace),
		newUnitOption(unitRioosSection, unitAssemblyHostNetwork, fmt.Sprintf("%v", hostNetwork)),
		newUnitOption(unitRioosSection, unitAssemblyNetworkNamespace, networkNamespaceID),
	}

	// if assembly.Spec.SecurityContext != nil && assembly.Spec.SecurityContext.SELinuxOptions != nil {
	// 	opt := assembly.Spec.SecurityContext.SELinuxOptions
	// 	selinuxContext, err := r.getSelinuxContext(opt)
	// 	if err != nil {
	// 		glog.Errorf("rkt: Failed to construct selinux context with selinux option %q: %v", opt, err)
	// 		return "", nil, err
	// 	}
	// 	units = append(units, newUnitOption("Service", "SELinuxContext", selinuxContext))
	// }

	units, err = setupSystemdCustomFields(assembly.Annotations, units)
	if err != nil {
		glog.Warningf("fail to add custom systemd fields provided by assembly Annotations: %q", err)
	}

	serviceName := makeAssemblyServiceFileName(uuid)
	glog.V(4).Infof("rkt: Creating service file %q for assembly %q", serviceName, format.Assembly(assembly))
	serviceFile, err := r.os.Create(serviceFilePath(serviceName))
	if err != nil {
		return "", nil, err
	}
	if _, err := io.Copy(serviceFile, unit.Serialize(units)); err != nil {
		return "", nil, err
	}
	serviceFile.Close()

	return serviceName, apiAssemblyToruntimeAssembly(uuid, assembly), nil
}

// generateEvents is a helper function that generates some container
// life cycle events for containers in a assembly.
func (r *Runtime) generateEvents(runtimeAssembly *rioruntime.Assembly, reason string, failure error) {
	// Set up container references.
	for _, c := range runtimeAssembly.Containers {
		containerID := c.ID
		id, err := parseInstanceID(containerID)
		if err != nil {
			glog.Warningf("Invalid container ID %q", containerID)
			continue
		}

		ref, ok := r.containerRefManager.GetRef(containerID)
		if !ok {
			glog.Warningf("No ref for container %q", containerID)
			continue
		}

		// Note that 'rkt id' is the assembly id.
		uuid := utilstrings.ShortenString(id.uuid, 8)
		switch reason {
		case "Created":
			r.recorder.Eventf(events.ToObjectReference(ref), v1.EventTypeNormal, events.CreatedContainer, "Created with rkt id %v", uuid)
		case "Started":
			r.recorder.Eventf(events.ToObjectReference(ref), v1.EventTypeNormal, events.StartedContainer, "Started with rkt id %v", uuid)
		case "Failed":
			r.recorder.Eventf(events.ToObjectReference(ref), v1.EventTypeWarning, events.FailedToStartContainer, "Failed to start with rkt id %v with error %v", uuid, failure)
		case "Killing":
			r.recorder.Eventf(events.ToObjectReference(ref), v1.EventTypeNormal, events.KillingContainer, "Killing with rkt id %v", uuid)
		default:
			glog.Errorf("rkt: Unexpected event %q", reason)
		}
	}
	return
}

// Generate a Network Namespace based on a New UUID
// to run the Assembly and all of its containers inside a dedicated unique namespace
func generateNetworkNamespaceUUID() rioruntime.InstanceID {
	return rioruntime.InstanceID{ID: fmt.Sprintf("%s%s", rioosUnitPrefix, uuid.NewUUID())}
}

func netnsPathFromName(netnsName string) string {
	return fmt.Sprintf("/var/run/netns/%s", netnsName)
}

// setupAssemblyNetwork creates a network namespace for the given assembly and calls
// configured NetworkPlugin's setup function on it.
// It returns the namespace name, configured IP (if available), and an error if
// one occurred.
//
// If the assembly is running in host network or is running using the no-op plugin, then nothing will be done.
func (r *Runtime) setupAssemblyNetwork(assembly *v1.Assembly) (rioruntime.InstanceID, string, error) {
	glog.V(3).Infof("Calling network plugin %s to set up assembly for %s", r.network.PluginName(), format.Assembly(assembly))

	var networkNamespace rioruntime.InstanceID

	// No-op if the assembly is not running in a created netns.
	if !r.shouldCreateNetns(assembly) {
		return networkNamespace, "", nil
	}

	networkNamespace = generateNetworkNamespaceUUID()
	glog.V(5).Infof("New network namespace %q generated for assembly %s", networkNamespace.ID, format.Assembly(assembly))

	// Create the network namespace for the assembly
	_, err := r.execer.Command("ip", "netns", "add", networkNamespace.ID).Output()
	if err != nil {
		return networkNamespace, "", fmt.Errorf("failed to create assembly network namespace: %v", err)
	}

	// Set up networking with the network plugin
	// err = r.network.SetUpPod(assembly.Namespace, assembly.Name, networkNamespace, assembly.Annotations)
	// if err != nil {
	// 	return networkNamespace, "", err
	// }
	// status, err := r.network.GetPodNetworkStatus(assembly.Namespace, assembly.Name, networkNamespace)
	// if err != nil {
	// 	return networkNamespace, "", err
	// }

	if r.configureHairpinMode {
		if err = hairpin.SetUpContainerPath(netnsPathFromName(networkNamespace.ID), network.DefaultInterfaceName); err != nil {
			glog.Warningf("Hairpin setup failed for assembly %q: %v", format.Assembly(assembly), err)
		}
	}

	return networkNamespace, "status.IP.String()", nil
}

// For a hostPath volume: rkt doesn't create any missing volume on the node/host so we need to create it
func createHostPathVolumes(assembly *v1.Assembly) (err error) {
	// for _, v := range assembly.Spec.Volumes {
	// 	if v.VolumeSource.HostPath != nil {
	// 		_, err = os.Stat(v.HostPath.Path)
	// 		if os.IsNotExist(err) {
	// 			if err = os.MkdirAll(v.HostPath.Path, os.ModePerm); err != nil {
	// 				glog.Errorf("Create volume HostPath %q for Assembly %q failed: %q", v.HostPath.Path, format.Assembly(assembly), err.Error())
	// 				return err
	// 			}
	// 			glog.V(4).Infof("Created volume HostPath %q for Assembly %q", v.HostPath.Path, format.Assembly(assembly))
	// 		}
	// 	}
	// }
	return nil
}

// RunAssembly first creates the unit file for a assembly, and then
// starts the unit over d-bus.
func (r *Runtime) RunAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret) error {
	glog.V(4).Infof("Rkt starts to run assembly: name %q.", format.Assembly(assembly))

	var err error
	var networkNamespace rioruntime.InstanceID
	var assemblyIP string

	err = createHostPathVolumes(assembly)
	if err != nil {
		return err
	}

	networkNamespace, assemblyIP, err = r.setupAssemblyNetwork(assembly)
	if err != nil {
		r.cleanupAssemblyNetwork(assembly, networkNamespace)
		return err
	}

	name, runtimeAssembly, prepareErr := r.prepareAssembly(assembly, assemblyIP, pullSecrets, networkNamespace.ID)

	// Set container references and generate events.
	// If preparedAssembly fails, then send out 'failed' events for each container.
	// Otherwise, store the container references so we can use them later to send events.
	/** RioOS  have change as assembly **/
	// for i, c := range assembly. Spec.Containers {
	// 	ref, err := rioassemblycontainer.GenerateContainerRef(assembly, &c)
	// 	if err != nil {
	// 		glog.Errorf("Couldn't make a ref to assembly %q, container %v: '%v'", format.Assembly(assembly), c.Name, err)
	// 		continue
	// 	}
	// 	if prepareErr != nil {
	// 		r.recorder.Eventf(ref, v1.EventTypeWarning, events.FailedToCreateContainer, "Failed to create rkt container with error: %v", prepareErr)
	// 		continue
	// 	}
	// 	containerID := runtimeAssembly.Containers[i].ID
	// 	r.containerRefManager.SetRef(containerID, ref)
	// }

	if prepareErr != nil {
		r.cleanupAssemblyNetwork(assembly, networkNamespace)
		return prepareErr
	}

	r.generateEvents(runtimeAssembly, "Created", nil)

	// RestartUnit has the same effect as StartUnit if the unit is not running, besides it can restart
	// a unit if the unit file is changed and reloaded.
	reschan := make(chan string)
	_, err = r.systemd.RestartUnit(name, "replace", reschan)
	if err != nil {
		r.generateEvents(runtimeAssembly, "Failed", err)
		r.cleanupAssemblyNetwork(assembly, networkNamespace)
		return err
	}

	res := <-reschan
	if res != "done" {
		err := fmt.Errorf("Failed to restart unit %q: %s", name, res)
		r.generateEvents(runtimeAssembly, "Failed", err)
		r.cleanupAssemblyNetwork(assembly, networkNamespace)
		return err
	}

	r.generateEvents(runtimeAssembly, "Started", nil)

	// This is a temporary solution until we have a clean design on how
	// nodelet handles events. See https://github.com/rioos/rioos/issues/23084.
	if err := r.runLifecycleHooks(assembly, runtimeAssembly, lifecyclePostStartHook); err != nil {
		if errKill := r.KillAssembly(assembly, *runtimeAssembly, nil); errKill != nil {
			return errors.NewAggregate([]error{err, errKill})
		}
		r.cleanupAssemblyNetwork(assembly, networkNamespace)
		return err
	}

	return nil
}

func (r *Runtime) runPreStopHook(containerID rioruntime.InstanceID, assembly *v1.Assembly, container *v1.Container) error {
	glog.V(4).Infof("rkt: Running pre-stop hook for container %q of assembly %q", container.Name, format.Assembly(assembly))
	msg, err := r.runner.Run(containerID, &v1.Assembly{}, container, container.Lifecycle.PreStop)
	if err != nil {
		ref, ok := r.containerRefManager.GetRef(containerID)
		if !ok {
			glog.Warningf("No ref for container %q", containerID)
		} else {
			r.recorder.Eventf(ref, v1.EventTypeWarning, events.FailedPreStopHook, msg)
		}
	}
	return err
}

func (r *Runtime) runPostStartHook(containerID rioruntime.InstanceID, assembly *v1.Assembly, container *v1.Container) error {
	glog.V(4).Infof("rkt: Running post-start hook for container %q of assembly %q", container.Name, format.Assembly(assembly))
	cid, err := parseInstanceID(containerID)
	if err != nil {
		return fmt.Errorf("cannot parse container ID %v", containerID)
	}

	isContainerRunning := func() (done bool, err error) {
		ctx, cancel := context.WithTimeout(context.Background(), r.requestTimeout)
		defer cancel()
		resp, err := r.apisvc.InspectPod(ctx, &rktapi.InspectPodRequest{Id: cid.uuid})
		if err != nil {
			return false, fmt.Errorf("failed to inspect rkt assembly %q for assembly %q", cid.uuid, format.Assembly(assembly))
		}
		fmt.Println(resp)
		// for _, app := range resp.Assembly.Apps {
		// 	if app.Name == cid.appName {
		// 		return app.State == rktapi.AppState_APP_STATE_RUNNING, nil
		// 	}
		// }
		return false, fmt.Errorf("failed to find container %q in rkt assembly %q", cid.appName, cid.uuid)
	}

	// TODO(yifan): Polling the assembly's state for now.
	timeout := time.Second * 5
	pollInterval := time.Millisecond * 500
	if err := utilwait.Poll(pollInterval, timeout, isContainerRunning); err != nil {
		return fmt.Errorf("rkt: Assembly %q doesn't become running in %v: %v", format.Assembly(assembly), timeout, err)
	}

	msg, err := r.runner.Run(containerID, &v1.Assembly{}, container, container.Lifecycle.PostStart)
	if err != nil {
		ref, ok := r.containerRefManager.GetRef(containerID)
		if !ok {
			glog.Warningf("No ref for container %q", containerID)
		} else {
			r.recorder.Eventf(ref, v1.EventTypeWarning, events.FailedPostStartHook, msg)
		}
	}
	return err
}

type lifecycleHookType string

const (
	lifecyclePostStartHook lifecycleHookType = "post-start"
	lifecyclePreStopHook   lifecycleHookType = "pre-stop"
)

func (r *Runtime) runLifecycleHooks(assembly *v1.Assembly, runtimeAssembly *rioruntime.Assembly, typ lifecycleHookType) error {
	// var wg sync.WaitGroup
	// var errlist []error
	// // errCh := make(chan error, len(assembly. Spec.Containers))
	//
	// // wg.Add(len(assembly. Spec.Containers))
	//
	// for i, c := range assembly. Spec.Containers {
	// 	var hookFunc func(rioruntime.InstanceID, *v1.Assembly, *v1.Container) error
	//
	// 	switch typ {
	// 	case lifecyclePostStartHook:
	// 		if c.Lifecycle != nil && c.Lifecycle.PostStart != nil {
	// 			hookFunc = r.runPostStartHook
	// 		}
	// 	case lifecyclePreStopHook:
	// 		if c.Lifecycle != nil && c.Lifecycle.PreStop != nil {
	// 			hookFunc = r.runPreStopHook
	// 		}
	// 	default:
	// 		errCh <- fmt.Errorf("Unrecognized lifecycle hook type %q for container %q in assembly %q", typ, c.Name, format.Assembly(assembly))
	// 	}
	//
	// 	if hookFunc == nil {
	// 		wg.Done()
	// 		continue
	// 	}
	//
	// 	container := &assembly. Spec.Containers[i]
	// 	runtimeContainer := runtimeAssembly.FindContainerByName(container.Name)
	// 	if runtimeContainer == nil {
	// 		// Container already gone.
	// 		wg.Done()
	// 		continue
	// 	}
	// 	containerID := runtimeContainer.ID
	//
	// 	go func() {
	// 		defer wg.Done()
	// 		if err := hookFunc(containerID, assembly, container); err != nil {
	// 			glog.Errorf("rkt: Failed to run %s hook for container %q of assembly %q: %v", typ, container.Name, format.Assembly(assembly), err)
	// 			errCh <- err
	// 		} else {
	// 			glog.V(4).Infof("rkt: %s hook completed successfully for container %q of assembly %q", typ, container.Name, format.Assembly(assembly))
	// 		}
	// 	}()
	// }
	//
	// wg.Wait()
	// close(errCh)
	//
	// for err := range errCh {
	// 	errlist = append(errlist, err)
	// }
	// return errors.NewAggregate(errlist)
	return nil
}


func (r *Runtime) Start(in rioruntime.InstanceID) error {

	return nil
}

func (r *Runtime) Reboot(in rioruntime.InstanceID) error {

	serviceName := makeAssemblyServiceFileName(in.ID)
	serviceFile := serviceFilePath(serviceName)

	reschan := make(chan string)
	if _, err := r.systemd.RestartUnit(serviceName, "replace", reschan); err != nil {
		glog.Errorf("rkt: Failed to stop unit %q: %v", serviceName, err)
		return err
	}

	res := <-reschan
	if res != "done" {
		err := fmt.Errorf("invalid result: %s", res)
		glog.Errorf("rkt: Failed to stop unit %q: %v", serviceName, err)
		return err
	}

	if err := r.cleanupAssemblyNetworkFromServiceFile(serviceFile); err != nil {
		glog.Errorf("rkt: failed to tear down network for unit %q: %v", serviceName, err)
		return err
	}

	return nil
}

func (r *Runtime) Stop(in rioruntime.InstanceID) error {

	serviceName := makeAssemblyServiceFileName(in.ID)

	reschan := make(chan string)
	if _, err := r.systemd.StopUnit(serviceName, "replace", reschan); err != nil {
		glog.Errorf("rkt: Failed to stop unit %q: %v", serviceName, err)
		return err
	}

	res := <-reschan
	if res != "done" {
		err := fmt.Errorf("invalid result: %s", res)
		glog.Errorf("rkt: Failed to stop unit %q: %v", serviceName, err)
		return err
	}

	return nil
}

func (r *Runtime) ForceStop(in rioruntime.InstanceID) error {

	return nil
}


// convertRktAssembly will convert a rktapi.Pod to a rioruntime.Assembly
func (r *Runtime) convertRktAssembly(rktassembly *rktapi.Pod) (*rioruntime.Assembly, error) {
	manifest := &appcschema.PodManifest{}
	err := json.Unmarshal(rktassembly.Manifest, manifest)
	if err != nil {
		return nil, err
	}

	assemblyUID, ok := manifest.Annotations.Get(types.RioosAssemblyUIDLabel)
	if !ok {
		return nil, fmt.Errorf("assembly is missing annotation %s", types.RioosAssemblyUIDLabel)
	}
	assemblyName, ok := manifest.Annotations.Get(types.RioosAssemblyNameLabel)
	if !ok {
		return nil, fmt.Errorf("assembly is missing annotation %s", types.RioosAssemblyNameLabel)
	}
	assemblyNamespace, ok := manifest.Annotations.Get(types.RioosAssemblyNamespaceLabel)
	if !ok {
		return nil, fmt.Errorf("assembly is missing annotation %s", types.RioosAssemblyNamespaceLabel)
	}

	rioassembly := &rioruntime.Assembly{
		ID:        assemblyUID,
		Name:      assemblyName,
		Namespace: assemblyNamespace,
	}

	for i, app := range rktassembly.Apps {
		// The order of the apps is determined by the rkt assembly manifest.
		// TODO(yifan): Let the server to unmarshal the annotations? https://github.com/coreos/rkt/issues/1872
		hashStr, ok := manifest.Apps[i].Annotations.Get(k8sRktContainerHashAnno)
		if !ok {
			return nil, fmt.Errorf("app %q is missing annotation %s", app.Name, k8sRktContainerHashAnno)
		}
		containerHash, err := strconv.ParseUint(hashStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("couldn't parse container's hash %q: %v", hashStr, err)
		}

		rioassembly.Containers = append(rioassembly.Containers, &rioruntime.Container{
			ID:   buildInstanceID(&containerID{rktassembly.Id, app.Name}),
			Name: app.Name,
			// By default, the version returned by rkt API service will be "latest" if not specified.
			Image:   fmt.Sprintf("%s:%s", app.Image.Name, app.Image.Version),
			ImageID: app.Image.Id,
			Hash:    containerHash,
			State:   appStateToContainerState(app.State),
		})
	}

	return rioassembly, nil
}

// GetAssemblys runs 'rkt list' to get the list of rkt assemblys.
// Then it will use the result to construct a list of container runtime assemblys.
// If all is false, then only running assemblys will be returned, otherwise all assemblys will be
// returned.
func (r *Runtime) GetAssemblys(all bool) ([]*rioruntime.Assembly, error) {
	glog.V(4).Infof("Rkt getting assemblys")

	listReq := &rktapi.ListPodsRequest{
		Detail: true,
		Filters: []*rktapi.PodFilter{
			{
				Annotations: []*rktapi.KeyValue{
					{
						Key:   k8sRktNodeletAnno,
						Value: k8sRktNodeletAnnoValue,
					},
				},
			},
		},
	}
	if !all {
		listReq.Filters[0].States = []rktapi.PodState{rktapi.PodState_POD_STATE_RUNNING}
	}
	ctx, cancel := context.WithTimeout(context.Background(), r.requestTimeout)
	defer cancel()
	// listResp, err := r.apisvc.ListPods(ctx, listReq)
	// if err != nil {
	// 	return nil, fmt.Errorf("couldn't list assemblys: %v", err)
	// }
	//
	fmt.Println(ctx)
	assemblys := make(map[string]*rioruntime.Assembly)
	var assemblyIDs []string
	// for _, assembly := range listResp.Pods {
	// 	assembly, err := r.convertRktAssembly(assembly)
	// 	if err != nil {
	// 		glog.Warningf("rkt: Cannot construct assembly from unit file: %v.", err)
	// 		continue
	// 	}
	//
	// 	// Group assemblys together.
	// 	oldAssembly, found := assemblys[assembly.ID]
	// 	if !found {
	// 		assemblys[assembly.ID] = assembly
	// 		assemblyIDs = append(assemblyIDs, assembly.ID)
	// 		continue
	// 	}
	//
	// 	oldAssembly.Containers = append(oldAssembly.Containers, assembly.Containers...)
	// }

	// Convert map to list, using the consistent order from the assemblyIDs array.
	var result []*rioruntime.Assembly
	for _, id := range assemblyIDs {
		result = append(result, assemblys[id])
	}

	return result, nil
}

func getAssemblyTerminationGracePeriodInSecond(assembly *v1.Assembly) int64 {
	var gracePeriod int64 = 10
	// switch {
	// case assembly.DeletionGracePeriodSeconds != nil:
	// 	gracePeriod = *assembly.DeletionGracePeriodSeconds
	// case assembly.Spec.TerminationGracePeriodSeconds != nil:
	// 	gracePeriod = *assembly.Spec.TerminationGracePeriodSeconds
	// }
	// if gracePeriod < minimumGracePeriodInSeconds {
	// 	gracePeriod = minimumGracePeriodInSeconds
	// }
	return gracePeriod
}

func (r *Runtime) waitPreStopHooks(assembly *v1.Assembly, runningAssembly *rioruntime.Assembly) {
	gracePeriod := getAssemblyTerminationGracePeriodInSecond(assembly)

	done := make(chan struct{})
	go func() {
		if err := r.runLifecycleHooks(assembly, runningAssembly, lifecyclePreStopHook); err != nil {
			glog.Errorf("rkt: Some pre-stop hooks failed for assembly %q: %v", format.Assembly(assembly), err)
		}
		close(done)
	}()

	select {
	case <-time.After(time.Duration(gracePeriod) * time.Second):
		glog.V(2).Infof("rkt: Some pre-stop hooks did not complete in %d seconds for assembly %q", gracePeriod, format.Assembly(assembly))
	case <-done:
	}
}

// KillAssembly invokes 'systemctl kill' to kill the unit that runs the assembly.
// TODO: add support for gracePeriodOverride which is used in eviction scenarios
func (r *Runtime) KillAssembly(assembly *v1.Assembly, runningAssembly rioruntime.Assembly, gracePeriodOverride *int64) error {
	glog.V(4).Infof("Rkt is killing assembly: name %q.", runningAssembly.Name)

	if len(runningAssembly.Containers) == 0 {
		glog.V(4).Infof("rkt: Assembly %q is already being killed, no action will be taken", runningAssembly.Name)
		return nil
	}

	if assembly != nil {
		r.waitPreStopHooks(assembly, &runningAssembly)
	}

	containerID, err := parseInstanceID(runningAssembly.Containers[0].ID)
	if err != nil {
		glog.Errorf("rkt: Failed to get rkt uuid of the assembly %q: %v", runningAssembly.Name, err)
		return err
	}
	serviceName := makeAssemblyServiceFileName(containerID.uuid)
	serviceFile := serviceFilePath(serviceName)

	r.generateEvents(&runningAssembly, "Killing", nil)
	for _, c := range runningAssembly.Containers {
		r.containerRefManager.ClearRef(c.ID)
	}

	// Since all service file have 'KillMode=mixed', the processes in
	// the unit's cgroup will receive a SIGKILL if the normal stop timeouts.
	reschan := make(chan string)
	if _, err = r.systemd.StopUnit(serviceName, "replace", reschan); err != nil {
		glog.Errorf("rkt: Failed to stop unit %q: %v", serviceName, err)
		return err
	}

	res := <-reschan
	if res != "done" {
		err := fmt.Errorf("invalid result: %s", res)
		glog.Errorf("rkt: Failed to stop unit %q: %v", serviceName, err)
		return err
	}

	// Clean up networking. Use the service file to get assembly details since 'assembly' can be nil.
	if err := r.cleanupAssemblyNetworkFromServiceFile(serviceFile); err != nil {
		glog.Errorf("rkt: failed to tear down network for unit %q: %v", serviceName, err)
		return err
	}

	return nil
}

func (r *Runtime) Type() string {
	return RktType
}

func (r *Runtime) Version() (rioruntime.Version, error) {
	r.versions.RLock()
	defer r.versions.RUnlock()
	return r.versions.binVersion, nil
}

func (r *Runtime) APIVersion() (rioruntime.Version, error) {
	r.versions.RLock()
	defer r.versions.RUnlock()
	return r.versions.api_version, nil
}

// Status returns error if rkt is unhealthy, nil otherwise.
func (r *Runtime) Status() (*rioruntime.RuntimeStatus, error) {
	return nil, r.checkVersion(minimumRktBinVersion, minimumRktApiVersion, minimumSystemdVersion)
}

func (r *Runtime) CreateContainer(config *rioruntime.ContainerConfig) (rioruntime.InstanceID, error) {

	instanceID := rioruntime.InstanceID{
		Type: "rkt:container",
	}

	return instanceID, nil
}

// SyncAssembly syncs the running assembly to match the specified desired assembly.
func (r *Runtime) SyncAssembly(assembly *v1.Assembly, assemblyStatus *rioruntime.AssemblyStatus, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) (result rioruntime.AssemblySyncResult) {
	var err error
	defer func() {
		if err != nil {
			result.Fail(err)
		}
	}()
	// TODO: (random-liu) Stop using running assembly in SyncAssembly()
	runningAssembly := rioruntime.ConvertAssemblyStatusToRunningAssembly(r.Type(), assemblyStatus)
	// Add references to all containers.
	unidentifiedContainers := make(map[rioruntime.InstanceID]*rioruntime.Container)
	// for _, c := range runningAssembly.Containers {
	// 	unidentifiedContainers[c.ID] = c
	// }

	restartAssembly := false
	// for _, container := range assembly. Spec.Containers {
	// 	expectedHash := rioruntime.HashContainerLegacy(&container)
	//
	// 	c := runningAssembly.FindContainerByName(container.Name)
	// 	if c == nil {
	// 		if rioruntime.ShouldContainerBeRestarted(&container, assembly, assemblyStatus) {
	// 			glog.V(3).Infof("Container %+v is dead, but RestartPolicy says that we should restart it.", container)
	// 			// TODO(yifan): Containers in one assembly are fate-sharing at this moment, see:
	// 			// https://github.com/appc/spec/issues/276.
	// 			restartAssembly = true
	// 			break
	// 		}
	// 		continue
	// 	}
	//
	// 	// TODO: check for non-root image directives.  See ../docker/manager.go#SyncAssembly
	//
	// 	// TODO(yifan): Take care of host network change.
	// 	containerChanged := c.Hash != 0 && c.Hash != expectedHash
	// 	if containerChanged {
	// 		glog.Infof("Assembly %q container %q hash changed (%d vs %d), it will be killed and re-created.", format.Assembly(assembly), container.Name, c.Hash, expectedHash)
	// 		restartAssembly = true
	// 		break
	// 	}
	//
	// 	liveness, found := r.livenessManager.Get(c.ID)
	// 	if found && liveness != proberesults.Success && assembly.Spec.RestartPolicy != v1.RestartPolicyNever {
	// 		glog.Infof("Assembly %q container %q is unhealthy, it will be killed and re-created.", format.Assembly(assembly), container.Name)
	// 		restartAssembly = true
	// 		break
	// 	}
	//
	// 	delete(unidentifiedContainers, c.ID)
	// }

	// If there is any unidentified containers, restart the assembly.
	if len(unidentifiedContainers) > 0 {
		restartAssembly = true
	}

	if restartAssembly {
		// Kill the assembly only if the assembly is actually running.
		if len(runningAssembly.Containers) > 0 {
			if err = r.KillAssembly(assembly, runningAssembly, nil); err != nil {
				return
			}
		}
		if err = r.RunAssembly(assembly, pullSecrets); err != nil {
			return
		}
	}
	return
}

// Sort rkt assemblys by creation time.
type assemblysByCreatedAt []*rktapi.Pod

func (s assemblysByCreatedAt) Len() int           { return len(s) }
func (s assemblysByCreatedAt) Swap(i, j int)      { s[i], s[j] = s[j], s[i] }
func (s assemblysByCreatedAt) Less(i, j int) bool { return s[i].CreatedAt < s[j].CreatedAt }

// getAssemblyUID returns the assembly's API UID, it returns
// empty UID if the UID cannot be determined.
func getAssemblyUID(assembly *rktapi.Pod) string {
	for _, anno := range assembly.Annotations {
		if anno.Key == types.RioosAssemblyUIDLabel {
			return string(anno.Value)
		}
	}
	return string("")
}

// assemblyIsActive returns true if the assembly is embryo, preparing or running.
// If a assembly is prepared, it is not guaranteed to be active (e.g. the systemd
// service might fail).
func assemblyIsActive(assembly *rktapi.Pod) bool {
	return assembly.State == rktapi.PodState_POD_STATE_EMBRYO ||
		assembly.State == rktapi.PodState_POD_STATE_PREPARING ||
		assembly.State == rktapi.PodState_POD_STATE_RUNNING
}

// GetNetNS returns the network namespace path for the given container
func (r *Runtime) GetNetNS(containerID rioruntime.InstanceID) (string, error) {
	// Currently the containerID is a UUID for a network namespace
	// This hack is a way to create an unique network namespace for each new starting/restarting Assembly
	// We can do this because we played the same trick in
	// `networkPlugin.SetUpAssembly` and `networkPlugin.TearDownAssembly`.
	// See https://github.com/rioos/rioos/issues/45149
	return netnsPathFromName(containerID.ID), nil
}

func (r *Runtime) GetAssemblyInstanceID(assembly *rioruntime.Assembly) (rioruntime.InstanceID, error) {
	return rioruntime.InstanceID{ID: string(assembly.ID)}, nil
}

func (r *Runtime) getRioosDirective(serviceFilePath string) (assemblyService assemblyServiceDirective, err error) {
	f, err := os.Open(serviceFilePath)
	if err != nil {
		return assemblyService, err
	}
	defer f.Close()

	opts, err := unit.Deserialize(f)
	if err != nil {
		return assemblyService, err
	}

	var hostnetwork, networkNamespace string
	for _, o := range opts {
		if o.Section != unitRioosSection {
			continue
		}
		switch o.Name {
		case unitAssemblyUID:
			assemblyService.id = o.Value
		case unitAssemblyName:
			assemblyService.name = o.Value
		case unitAssemblyNamespace:
			assemblyService.namespace = o.Value
		case unitAssemblyHostNetwork:
			hostnetwork = o.Value
		case unitAssemblyNetworkNamespace:
			networkNamespace = o.Value
		}

		if assemblyService.id != "" && assemblyService.name != "" && assemblyService.namespace != "" && hostnetwork != "" && networkNamespace != "" {
			assemblyService.hostNetwork, err = strconv.ParseBool(hostnetwork)
			assemblyService.networkNamespace = rioruntime.InstanceID{ID: networkNamespace}
			if err != nil {
				return assemblyService, err
			}
			return assemblyService, nil
		}
	}

	return assemblyService, fmt.Errorf("failed to parse assembly from file %s", serviceFilePath)
}

func (r *Runtime) DeleteContainer(containerID rioruntime.InstanceID) error {
	return fmt.Errorf("unimplemented")
}

// Collects all the systemd units for k8s Assemblys
func (r *Runtime) getAssemblySystemdServiceFiles() ([]os.FileInfo, error) {
	// Get all the current units
	files, err := r.os.ReadDir(systemdServiceDir)
	if err != nil {
		glog.Errorf("rkt: Failed to read the systemd service directory: %v", err)
		return files, err
	}

	// Keep only k8s unit files
	k8sSystemdServiceFiles := files[:0]
	for _, f := range files {
		if strings.HasPrefix(f.Name(), rioosUnitPrefix) {
			k8sSystemdServiceFiles = append(k8sSystemdServiceFiles, f)
		}
	}
	return k8sSystemdServiceFiles, err
}

// GarbageCollect collects the assemblys/containers.
// After one GC iteration:
// - The deleted assemblys will be removed.
// - If the number of containers exceeds gcPolicy.MaxContainers,
//   then containers whose ages are older than gcPolicy.minAge will
//   be removed.
func (r *Runtime) GarbageCollect(gcPolicy rioruntime.ContainerGCPolicy, allSourcesReady bool, _ bool) error {
	var errlist []error
	var totalInactiveContainers int
	var inactiveAssemblys []*rktapi.Pod
	var removeCandidates []*rktapi.Pod
	var allAssemblys = map[string]*rktapi.Pod{}

	glog.V(4).Infof("rkt: Garbage collecting triggered with policy %v", gcPolicy)

	// GC all inactive systemd service files and assemblys.
	files, err := r.getAssemblySystemdServiceFiles()
	if err != nil {
		return err
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.requestTimeout)
	defer cancel()
	resp, err := r.apisvc.ListPods(ctx, &rktapi.ListPodsRequest{Filters: rioosAssemblysFilters()})
	if err != nil {
		glog.Errorf("rkt: Failed to list assemblys: %v", err)
		return err
	}

	// Mark inactive assemblys.
	for _, assembly := range resp.Pods {
		allAssemblys[assembly.Id] = assembly
		if !assemblyIsActive(assembly) {
			uid := getAssemblyUID(assembly)
			if uid == string("") {
				glog.Errorf("rkt: Cannot get the UID of assembly %q, assembly is broken, will remove it", assembly.Id)
				removeCandidates = append(removeCandidates, assembly)
				continue
			}
			_, found := r.assemblyGetter.GetAssemblyByUID(uid)
			if !found && allSourcesReady {
				removeCandidates = append(removeCandidates, assembly)
				continue
			}

			inactiveAssemblys = append(inactiveAssemblys, assembly)
			totalInactiveContainers = totalInactiveContainers + len(assembly.Apps)
		}
	}

	// Remove any orphan service files.
	for _, f := range files {
		serviceName := f.Name()
		rktUUID := getRktUUIDFromServiceFileName(serviceName)
		if _, ok := allAssemblys[rktUUID]; !ok {
			glog.V(4).Infof("rkt: No rkt assembly found for service file %q, will remove it", serviceName)

			if err := r.cleanupByAssemblyId(rktUUID); err != nil {
				errlist = append(errlist, fmt.Errorf("rkt: Failed to clean up rkt assembly %q: %v", rktUUID, err))
			}
		}
	}

	sort.Sort(assemblysByCreatedAt(inactiveAssemblys))

	// Enforce GCPolicy.MaxContainers.
	for _, assembly := range inactiveAssemblys {
		if totalInactiveContainers <= gcPolicy.MaxContainers {
			break
		}
		creationTime := time.Unix(0, assembly.CreatedAt)
		if creationTime.Add(gcPolicy.MinAge).Before(time.Now()) {
			// The assembly is old and we are exceeding the MaxContainers limit.
			// Delete the assembly.
			removeCandidates = append(removeCandidates, assembly)
			totalInactiveContainers = totalInactiveContainers - len(assembly.Apps)
		}
	}

	// Remove assemblys and their service files.
	for _, assembly := range removeCandidates {
		if err := r.removeAssembly(assembly); err != nil {
			errlist = append(errlist, fmt.Errorf("rkt: Failed to clean up rkt assembly %q: %v", assembly.Id, err))
		}
	}

	return errors.NewAggregate(errlist)
}

// Read rioos assembly UUID, namespace, netns and name from systemd service file and
// use that to clean up any assembly network that may still exist.
func (r *Runtime) cleanupAssemblyNetworkFromServiceFile(serviceFilePath string) error {
	assemblyService, err := r.unitGetter.getRioosDirective(serviceFilePath)
	if err != nil {
		return err
	}
	return r.cleanupAssemblyNetwork(&v1.Assembly{
		ObjectMeta: metav1.ObjectMeta{
			UID:       string(assemblyService.id),
			Name:      assemblyService.name,
			Namespace: assemblyService.namespace,
		},
		Spec: &v1.AssemblySpec{
		// HostNetwork: assemblyService.hostNetwork,
		},
	}, assemblyService.networkNamespace)
}

// Remove the touched file created by ExecStartPost in the systemd service file
func (r *Runtime) removeFinishedMarkerFile(serviceName string) error {
	// serviceFile := serviceFilePath(serviceName)
	// assemblyDetail, err := r.unitGetter.getRioosDirective(serviceFile)
	// if err != nil {
	// 	return err
	// }
	// assemblyDir := "/tmp/" //r.runtimeHelper.GetAssemblyDir(string(assemblyDetail.id))
	// finishedFile := assemblyFinishedMarkerPath(assemblyDir, getRktUUIDFromServiceFileName(serviceName))
	// return r.os.Remove(finishedFile)
	return nil
}

// Iter over each container in the assembly to delete its termination log file
func (r *Runtime) removeTerminationFiles(assembly *rktapi.Pod) (errlist []error) {
	// container == app
	for _, app := range assembly.Apps {
		for _, annotation := range app.Annotations {
			if annotation.GetKey() == k8sRktTerminationMessagePathAnno {
				if err := r.os.Remove(annotation.GetValue()); err != nil {
					errlist = append(errlist, fmt.Errorf("rkt: Failed to remove for assembly %q container file %v", assembly.Id, err))
				}
			}
		}
	}
	return errlist
}

func (r *Runtime) cleanupByAssemblyId(assemblyID string) (errlist []error) {
	serviceName := makeAssemblyServiceFileName(assemblyID)
	serviceFile := serviceFilePath(serviceName)

	if err := r.cleanupAssemblyNetworkFromServiceFile(serviceFile); err != nil {
		errlist = append(errlist, fmt.Errorf("rkt: Failed to clean up assembly network from service %q: %v, the network may not be around already", serviceName, err))
	}

	// GC finished marker, termination-log file, systemd service files as well.
	if err := r.systemd.ResetFailedUnit(serviceName); err != nil {
		errlist = append(errlist, fmt.Errorf("rkt: Failed to reset the failed systemd service %q: %v", serviceName, err))
	}
	if err := r.removeFinishedMarkerFile(serviceName); err != nil {
		errlist = append(errlist, fmt.Errorf("rkt: Failed to remove finished file %q for unit %q: %v", serviceName, assemblyID, err))
	}
	if err := r.os.Remove(serviceFile); err != nil {
		errlist = append(errlist, fmt.Errorf("rkt: Failed to remove service file %q for assembly %q: %v", serviceFile, assemblyID, err))
	}
	return errlist
}

// removeAssembly calls 'rkt rm $UUID' to delete a rkt assembly,
// it also remove the systemd service file,
// the finished-* marker and the termination-log files
// related to the assembly.
func (r *Runtime) removeAssembly(assembly *rktapi.Pod) error {
	var errlist []error
	glog.V(4).Infof("rkt: GC is removing assembly %q", assembly)

	if err := r.cleanupByAssemblyId(assembly.Id); err != nil {
		errlist = append(errlist, fmt.Errorf("rkt: Failed to remove assembly %q: %v", assembly.Id, err))
	}
	if err := r.removeTerminationFiles(assembly); err != nil {
		errlist = append(errlist, fmt.Errorf("rkt: Failed to clean up assembly TerminationMessageFile %q: %v", assembly.Id, err))
	}

	if _, err := r.cli.RunCommand(nil, "rm", assembly.Id); err != nil {
		errlist = append(errlist, fmt.Errorf("rkt: Failed to remove assembly %q: %v", assembly.Id, err))
	}

	return errors.NewAggregate(errlist)
}

// rktExitError implements /pkg/util/exec.ExitError interface.
type rktExitError struct{ *exec.ExitError }

var _ utilexec.ExitError = &rktExitError{}

func (r *rktExitError) ExitStatus() int {
	if status, ok := r.Sys().(syscall.WaitStatus); ok {
		return status.ExitStatus()
	}
	return 0
}

func newRktExitError(e error) error {
	if exitErr, ok := e.(*exec.ExitError); ok {
		return &rktExitError{exitErr}
	}
	return e
}

func (r *Runtime) AttachContainer(containerID rioruntime.InstanceID, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize) error {
	return fmt.Errorf("unimplemented")
}

// Note: In rkt, the container ID is in the form of "UUID:appName", where UUID is
// the rkt UUID, and appName is the container name.
// TODO(yifan): If the rkt is using lkvm as the stage1 image, then this function will fail.
func (r *Runtime) ExecInContainer(containerID rioruntime.InstanceID, cmd []string, stdin io.Reader, stdout, stderr io.WriteCloser, tty bool, resize <-chan remotecommand.TerminalSize, timeout time.Duration) error {
	glog.V(4).Infof("Rkt execing in container.")

	id, err := parseInstanceID(containerID)
	if err != nil {
		return err
	}
	args := []string{"enter", fmt.Sprintf("--app=%s", id.appName), id.uuid}
	args = append(args, cmd...)
	command := buildCommand(r.config, args...)

	if tty {
		p, err := rioruntime.StartPty(command)
		if err != nil {
			return err
		}
		defer p.Close()

		// make sure to close the stdout stream
		defer stdout.Close()

		rioruntime.HandleResizing(resize, func(size remotecommand.TerminalSize) {
			term.SetWinsize(p.Fd(), &term.Winsize{Height: size.Height, Width: size.Width})
		})

		if stdin != nil {
			go io.Copy(p, stdin)
		}
		if stdout != nil {
			go io.Copy(stdout, p)
		}
		return newRktExitError(command.Wait())
	}
	if stdin != nil {
		// Use an os.Pipe here as it returns true *os.File objects.
		// This way, if you run 'rioctl exec <assembly> -i bash' (no tty) and type 'exit',
		// the call below to command.Run() can unblock because its Stdin is the read half
		// of the pipe.
		r, w, err := r.os.Pipe()
		if err != nil {
			return newRktExitError(err)
		}
		go io.Copy(w, stdin)

		command.Stdin = r
	}
	if stdout != nil {
		command.Stdout = stdout
	}
	if stderr != nil {
		command.Stderr = stderr
	}
	return newRktExitError(command.Run())
}

// PortForward executes socat in the assembly's network namespace and copies
// data between stream (representing the user's local connection on their
// computer) and the specified port in the container.
//
// TODO:
//  - match cgroups of container
//  - should we support nsenter + socat on the host? (current impl)
//  - should we support nsenter + socat in a container, running with elevated privs and --pid=host?
//
// TODO(yifan): Merge with the same function in dockertools.
func (r *Runtime) PortForward(assembly *rioruntime.Assembly, port int32, stream io.ReadWriteCloser) error {
	glog.V(4).Infof("Rkt port forwarding in container.")

	ctx, cancel := context.WithTimeout(context.Background(), r.requestTimeout)
	defer cancel()
	listResp, err := r.apisvc.ListPods(ctx, &rktapi.ListPodsRequest{
		Detail:  true,
		Filters: runningRioosAssemblyFilters(assembly.ID),
	})
	if err != nil {
		return fmt.Errorf("couldn't list assemblys: %v", err)
	}

	if len(listResp.Pods) != 1 {
		var assemblylist []string
		for _, p := range listResp.Pods {
			assemblylist = append(assemblylist, p.Id)
		}
		return fmt.Errorf("more than one running rkt assembly for the rioos assembly [%s]", strings.Join(assemblylist, ", "))
	}
	listAssembly := listResp.Pods[0]

	socatPath, lookupErr := exec.LookPath("socat")
	if lookupErr != nil {
		return fmt.Errorf("unable to do port forwarding: socat not found.")
	}

	// Check in config and in annotations if we're running kvm flavor
	isKvm := strings.Contains(r.config.Stage1Image, "kvm")
	for _, anno := range listAssembly.Annotations {
		if anno.Key == k8sRktStage1NameAnno {
			isKvm = strings.Contains(anno.Value, "kvm")
			break
		}
	}

	var args []string
	var fwCaller string
	if isKvm {
		assemblyNetworks := listAssembly.GetNetworks()
		if assemblyNetworks == nil {
			return fmt.Errorf("unable to get networks")
		}
		args = []string{"-", fmt.Sprintf("TCP4:%s:%d", assemblyNetworks[0].Ipv4, port)}
		fwCaller = socatPath
	} else {
		args = []string{"-t", fmt.Sprintf("%d", listAssembly.Pid), "-n", socatPath, "-", fmt.Sprintf("TCP4:localhost:%d", port)}
		nsenterPath, lookupErr := exec.LookPath("nsenter")
		if lookupErr != nil {
			return fmt.Errorf("unable to do port forwarding: nsenter not found")
		}
		fwCaller = nsenterPath
	}

	command := exec.Command(fwCaller, args...)
	command.Stdout = stream

	// If we use Stdin, command.Run() won't return until the goroutine that's copying
	// from stream finishes. Unfortunately, if you have a client like telnet connected
	// via port forwarding, as long as the user's telnet client is connected to the user's
	// local listener that port forwarding sets up, the telnet session never exits. This
	// means that even if socat has finished running, command.Run() won't ever return
	// (because the client still has the connection and stream open).
	//
	// The work around is to use StdinPipe(), as Wait() (called by Run()) closes the pipe
	// when the command (socat) exits.
	inPipe, err := command.StdinPipe()
	if err != nil {
		return fmt.Errorf("unable to do port forwarding: error creating stdin pipe: %v", err)
	}
	go func() {
		io.Copy(inPipe, stream)
		inPipe.Close()
	}()

	return command.Run()
}

// UpdateAssemblyCIDR updates the runtimeconfig with the assemblyCIDR.
// Currently no-ops, just implemented to satisfy the cri.
func (r *Runtime) UpdateAssemblyCIDR(assemblyCIDR string) error {
	return nil
}

// appStateToContainerState converts rktapi.AppState to rioruntime.InstanceState.
func appStateToContainerState(state rktapi.AppState) rioruntime.InstanceState {
	switch state {
	case rktapi.AppState_APP_STATE_RUNNING:
		return rioruntime.InstanceStateRunning
	case rktapi.AppState_APP_STATE_EXITED:
		return rioruntime.InstanceStateExited
	}
	return rioruntime.InstanceStateUnknown
}

// getAssemblyInfo returns the assembly manifest, creation time and restart count of the assembly.
func getAssemblyInfo(assembly *rktapi.Pod) (assemblyManifest *appcschema.PodManifest, restartCount int, err error) {
	// TODO(yifan): The manifest is only used for getting the annotations.
	// Consider to let the server to unmarshal the annotations.
	var manifest appcschema.PodManifest
	if err = json.Unmarshal(assembly.Manifest, &manifest); err != nil {
		return
	}

	if countString, ok := manifest.Annotations.Get(k8sRktRestartCountAnno); ok {
		restartCount, err = strconv.Atoi(countString)
		if err != nil {
			return
		}
	}

	return &manifest, restartCount, nil
}

// populateContainerStatus fills the container status according to the app's information.
func populateContainerStatus(assembly rktapi.Pod, app rktapi.App, runtimeApp appcschema.RuntimeApp, restartCount int, finishedTime time.Time) (*rioruntime.InstanceStatus, error) {
	hashStr, ok := runtimeApp.Annotations.Get(k8sRktContainerHashAnno)
	if !ok {
		return nil, fmt.Errorf("No container hash in assembly manifest")
	}

	hashNum, err := strconv.ParseUint(hashStr, 10, 64)
	if err != nil {
		return nil, err
	}

	var reason, message string
	if app.State == rktapi.AppState_APP_STATE_EXITED {
		if app.ExitCode == 0 {
			reason = "Completed"
		} else {
			reason = "Error"
		}
	}

	terminationMessagePath, ok := runtimeApp.Annotations.Get(k8sRktTerminationMessagePathAnno)
	if ok {
		if data, err := ioutil.ReadFile(terminationMessagePath); err != nil {
			message = fmt.Sprintf("Error on reading termination-log %s: %v", terminationMessagePath, err)
		} else {
			message = string(data)
		}
	}

	createdTime := time.Unix(0, assembly.CreatedAt)
	startedTime := time.Unix(0, assembly.StartedAt)

	return &rioruntime.InstanceStatus{
		ID:         buildInstanceID(&containerID{uuid: assembly.Id, appName: app.Name}),
		Name:       app.Name,
		State:      appStateToContainerState(app.State),
		CreatedAt:  createdTime,
		StartedAt:  startedTime,
		FinishedAt: finishedTime,
		ExitCode:   int(app.ExitCode),
		// By default, the version returned by rkt API service will be "latest" if not specified.
		Image:   fmt.Sprintf("%s:%s", app.Image.Name, app.Image.Version),
		ImageID: "rkt://" + app.Image.Id, // TODO(yifan): Add the prefix only in v1.AssemblyStatus.
		Hash:    hashNum,
		// TODO(yifan): Note that now all apps share the same restart count, this might
		// change once apps don't share the same lifecycle.
		// See https://github.com/appc/spec/pull/547.
		RestartCount: restartCount,
		Reason:       reason,
		Message:      message,
	}, nil
}

// from a running systemd unit, return the network namespace of a Assembly
// this field is inside the X-Rioos directive
func (r *Runtime) getNetworkNamespace(uid string, latestAssembly *rktapi.Pod) (networkNamespace rioruntime.InstanceID, err error) {
	serviceFiles, err := r.getAssemblySystemdServiceFiles()
	if err != nil {
		return networkNamespace, err
	}

	for _, f := range serviceFiles {
		fileName := f.Name()
		if latestAssembly.Id == getRktUUIDFromServiceFileName(fileName) {
			assemblyService, err := r.unitGetter.getRioosDirective(serviceFilePath(fileName))
			if err != nil {
				return networkNamespace, err
			}
			return assemblyService.networkNamespace, nil
		}
	}

	return networkNamespace, fmt.Errorf("Assembly %q containing rktAssembly %q haven't find a corresponding NetworkNamespace in %d systemd units", uid, latestAssembly.Id, len(serviceFiles))
}

// GetAssemblyStatus returns the status for a assembly specified by a given UID, name,
// and namespace.  It will attempt to find assembly's information via a request to
// the rkt api server.
// An error will be returned if the api server returns an error. If the api
// server doesn't error, but doesn't provide meaningful information about the
// assembly, a status with no information (other than the passed in arguments) is
// returned anyways.
func (r *Runtime) GetAssemblyStatus(uid string, name, namespace string) (*rioruntime.AssemblyStatus, error) {
	assemblyStatus := &rioruntime.AssemblyStatus{
		ID:        uid,
		Name:      name,
		Namespace: namespace,
	}

	ctx, cancel := context.WithTimeout(context.Background(), r.requestTimeout)
	defer cancel()
	listResp, err := r.apisvc.ListPods(ctx, &rktapi.ListPodsRequest{
		Detail:  true,
		Filters: rioosAssemblyFilters(uid),
	})
	if err != nil {
		return nil, fmt.Errorf("couldn't list assemblys: %v", err)
	}

	var latestAssembly *rktapi.Pod
	var latestRestartCount int = -1

	// In this loop, we group all containers from all assemblys together,
	// also we try to find the latest assembly, so we can fill other info of the assembly below.
	for _, assembly := range listResp.Pods {
		manifest, restartCount, err := getAssemblyInfo(assembly)
		if err != nil {
			glog.Warningf("rkt: Couldn't get necessary info from the rkt assembly, (uuid %q): %v", assembly.Id, err)
			continue
		}

		if restartCount > latestRestartCount {
			latestAssembly = assembly
			latestRestartCount = restartCount
		}

		finishedTime := r.assemblyFinishedAt(uid, assembly.Id)
		for i, app := range assembly.Apps {
			// The order of the apps is determined by the rkt assembly manifest.
			cs, err := populateContainerStatus(*assembly, *app, manifest.Apps[i], restartCount, finishedTime)
			if err != nil {
				glog.Warningf("rkt: Failed to populate container status(uuid %q, app %q): %v", assembly.Id, app.Name, err)
				continue
			}
			assemblyStatus.InstanceStatuses = append(assemblyStatus.InstanceStatuses, cs)
		}
	}

	if latestAssembly == nil {
		glog.Warningf("No latestAssembly: rkt api-svc returns [%d]rktAssemblys, cannot fill assemblyStatus.IP", len(listResp.Pods))
		return assemblyStatus, nil
	}

	// If we are running no-op network plugin, then get the assembly IP from the rkt assembly status.
	if r.network.PluginName() == network.DefaultPluginName {
		for _, n := range latestAssembly.Networks {
			if n.Name == defaultNetworkName {
				assemblyStatus.IP = n.Ipv4
				break
			}
		}
		return assemblyStatus, nil
	}

	networkNamespace, err := r.unitGetter.getNetworkNamespace(uid, latestAssembly)
	if err != nil {
		glog.Warningf("networkNamespace  %v: %v", networkNamespace, err)
	}
	// status, err := r.network.GetPodNetworkStatus(namespace, name, networkNamespace)
	// if err != nil {
	// 	glog.Warningf("rkt: %v", err)
	// } else if status != nil {
	// 	// status can be nil when the assembly is running on the host network,
	// 	// in which case the assembly IP will be populated by the upper layer.
	// 	assemblyStatus.IP = status.IP.String()
	// }

	return assemblyStatus, nil
}

// getOSReleaseInfo reads /etc/os-release and returns a map
// that contains the key value pairs in that file.
func getOSReleaseInfo() (map[string]string, error) {
	result := make(map[string]string)

	path := "/etc/os-release"
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := scanner.Text()
		if len(strings.TrimSpace(line)) == 0 {
			// Skips empty lines
			continue
		}

		info := strings.SplitN(line, "=", 2)
		if len(info) != 2 {
			glog.Warningf("Unexpected entry in os-release %q", line)
			continue
		}
		result[info[0]] = info[1]
	}
	if err := scanner.Err(); err != nil {
		return nil, err
	}
	return result, nil
}

// convertRioMounts creates appc volumes and mount points according to the given mounts.
// Only one volume will be created for every unique host path.
// Only one mount point will be created for every unique container path.
func convertRioMounts(mounts []rioruntime.Mount) ([]appctypes.Volume, []appctypes.MountPoint) {
	volumeMap := make(map[string]*appctypes.Volume)
	mountPointMap := make(map[string]*appctypes.MountPoint)

	for _, mnt := range mounts {
		readOnly := mnt.ReadOnly

		if _, existed := volumeMap[mnt.HostPath]; !existed {
			volumeMap[mnt.HostPath] = &appctypes.Volume{
				Name:     *appctypes.MustACName(string(uuid.NewUUID())),
				Kind:     "host",
				Source:   mnt.HostPath,
				ReadOnly: &readOnly,
			}
		}

		if _, existed := mountPointMap[mnt.ContainerPath]; existed {
			glog.Warningf("Multiple mount points with the same container path %v, ignore it", mnt)
			continue
		}

		mountPointMap[mnt.ContainerPath] = &appctypes.MountPoint{
			Name:     volumeMap[mnt.HostPath].Name,
			Path:     mnt.ContainerPath,
			ReadOnly: readOnly,
		}
	}

	volumes := make([]appctypes.Volume, 0, len(volumeMap))
	mountPoints := make([]appctypes.MountPoint, 0, len(mountPointMap))

	for _, vol := range volumeMap {
		volumes = append(volumes, *vol)
	}
	for _, mnt := range mountPointMap {
		mountPoints = append(mountPoints, *mnt)
	}

	return volumes, mountPoints
}

// convertRioPortMappings creates appc container ports and host ports according to the given port mappings.
// The container ports and host ports are mapped by PortMapping.Name.
func convertRioPortMappings(portMappings []rioruntime.PortMapping) ([]appctypes.Port, []appctypes.ExposedPort) {
	containerPorts := make([]appctypes.Port, 0, len(portMappings))
	hostPorts := make([]appctypes.ExposedPort, 0, len(portMappings))

	for _, p := range portMappings {
		// This matches the docker code's behaviour.
		if p.HostPort == 0 {
			continue
		}

		portName := convertToACName(p.Name)
		containerPorts = append(containerPorts, appctypes.Port{
			Name:     portName,
			Protocol: string(p.Protocol),
			Port:     uint(p.ContainerPort),
		})

		hostPorts = append(hostPorts, appctypes.ExposedPort{
			Name:     portName,
			HostPort: uint(p.HostPort),
		})
	}

	return containerPorts, hostPorts
}

func (r *Runtime) DeployAssembly(assembly *v1.Assembly, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {
}

func (r *Runtime) DeployService(service *v1.Service, pullSecrets []v1.Secret, backOff *flowcontrol.Backoff) {
}

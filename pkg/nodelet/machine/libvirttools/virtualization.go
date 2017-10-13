package libvirttools

/* Copyright (c) 2017 RioCorp Inc. */

import (
	"fmt"
	"github.com/golang/glog"
	"github.com/jonboulle/clockwork"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	rioapi "gitlab.com/rioos/beedi/pkg/nodelet/apis/cri/v1alpha1/runtime"
	riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"k8s.io/apimachinery/pkg/fields"
	"os"
	"os/exec"
	"io/ioutil"
	"path/filepath"
	"strings"
	"strconv"
	"time"
	utilio "gitlab.com/rioos/beedi/pkg/util/io"

	// "gitlab.com/rioos/beedi/pkg/nodelet/machine/metadata"
	"gitlab.com/rioos/beedi/pkg/nodelet/machine/utils"
	"gitlab.com/rioos/beedi/pkg/nodelet/machine/virt"
)

const (
	defaultMemory     = 1024
	defaultMemoryUnit = "MiB"
	defaultDomainType = "kvm"
	defaultEmulator   = "/usr/bin/kvm"
	noKvmDomainType   = "qemu"
	noKvmEmulator     = "/usr/bin/qemu-system-x86_64"

	domainStartCheckInterval      = 250 * time.Millisecond
	domainStartTimeout            = 10 * time.Second
	domainShutdownRetryInterval   = 5 * time.Second
	domainShutdownOnRemoveTimeout = 60 * time.Second
	domainDestroyCheckInterval    = 500 * time.Millisecond
	domainDestroyTimeout          = 5 * time.Second

	ContainerNsUuid       = "67b7fb47-7735-4b64-86d2-6d062d121966"
	defaultNodeletRootDir = "/var/lib/nodelet/assemblys"
	vmLogLocationPty      = "pty"
)

// VMVolumeSource is a function that provides `VMVolume`s for VMs
type domainFunc func(config *VMConfig, libvirt *libvirtxml.Domain) error

type domainSettings struct {
	useKvm           bool
	domainName       string
	domainUUID       string
	memory           int
	memoryUnit       string
	vcpuNum          int
	cpuShares        uint
	cpuPeriod        uint64
	cpuQuota         int64
	rootDiskFilepath string
	netFdKey         string
	cniConfig        string
	vmLogLocation    string
	domainFuncs      []domainFunc
}

func (ds *domainSettings) init() {
	ds.domainFuncs = []domainFunc{
		ds.setupGraphics,
		ds.setupInputsVideo,
		ds.setupInterfaces,
		ds.setupControllers,
		ds.setupOtherParams,
	}
}


func (ds *domainSettings) defaultDomain() *libvirtxml.Domain {
	domainType := defaultDomainType
	emulator := defaultEmulator
	if !ds.useKvm {
		domainType = noKvmDomainType
		emulator = noKvmEmulator
	}

	scsiControllerIndex := uint(0)
	return &libvirtxml.Domain{
		Devices: &libvirtxml.DomainDeviceList{
			Inputs: []libvirtxml.DomainInput{
				{Type: "tablet", Bus: "usb"},
			},
			Controllers: []libvirtxml.DomainController{
				{Type: "scsi", Index: &scsiControllerIndex, Model: "virtio-scsi"},
			},
		},

		OS: &libvirtxml.DomainOS{
			Type: &libvirtxml.DomainOSType{Type: "hvm"},
			BootDevices: []libvirtxml.DomainBootDevice{
				{Dev: "hd"},
			},
		},

		// The following enables nested virtualization.
		// The plan is to enable it via an annotation at some point.
		// It commonly requires kvm_intel module to be loaded like this:
		// modprobe kvm_intel nested=1
		// CPU: &libvirtxml.DomainCPU{
		// 	Mode: "host-model",
		// 	Model: &libvirtxml.DomainCPUModel{
		// 		Fallback: "forbid",
		// 	},
		// 	Features: []libvirtxml.DomainCPUFeature{
		// 		{
		// 			Policy: "require",
		// 			Name:   "vmx",
		// 		},
		// 	},
		// },

		Features: &libvirtxml.DomainFeatureList{ACPI: &libvirtxml.DomainFeature{}},

		OnPoweroff: "destroy",
		OnReboot:   "restart",
		OnCrash:    "restart",

		Type: domainType,

		Name:   ds.domainName,
		UUID:   ds.domainUUID,
		Memory: &libvirtxml.DomainMemory{Value: uint(ds.memory), Unit: ds.memoryUnit},
		VCPU:   &libvirtxml.DomainVCPU{Value: ds.vcpuNum},
		// CPUTune: &libvirtxml.DomainCPUTune{
		// 	Shares: &libvirtxml.DomainCPUTuneShares{Value: ds.cpuShares},
		// 	Period: &libvirtxml.DomainCPUTunePeriod{Value: ds.cpuPeriod},
		// 	Quota:  &libvirtxml.DomainCPUTuneQuota{Value: ds.cpuQuota},
		// },
		// This causes '"qemu: qemu_thread_create: Resource temporarily unavailable"' QEMU errors
		// when Virtlet is run as a non-privileged user.
		// Under strace, it looks like a bunch of mmap()s failing with EAGAIN
		// which happens due to mlockall() call somewhere above that.
		// This could be worked around using setrlimit() but really
		// swap handling is not needed here because it's incorrect
		// to have swap enabled on the nodes of a real Rioos cluster.

		// MemoryBacking: &libvirtxml.DomainMemoryBacking{Locked: &libvirtxml.DomainMemoryBackingLocked{}},

		QEMUCommandline: &libvirtxml.DomainQEMUCommandline{
			Envs: []libvirtxml.DomainQEMUCommandlineEnv{
				libvirtxml.DomainQEMUCommandlineEnv{Name: "VIRTLET_EMULATOR", Value: emulator},
				libvirtxml.DomainQEMUCommandlineEnv{Name: "VIRTLET_NET_KEY", Value: ds.netFdKey},
			},
		},
	}
}

func (ds *domainSettings) createDomain(config *VMConfig) *libvirtxml.Domain {
	libDom := ds.defaultDomain()
	for _, f := range ds.domainFuncs {
		_ = f(config, libDom)
	}

	return libDom
}


// Emulator    string             `xml:"emulator,omitempty"`
// Controllers []DomainController `xml:"controller"`
// Disks       []DomainDisk       `xml:"disk"`
// Filesystems []DomainFilesystem `xml:"filesystem"`
// Interfaces  []DomainInterface  `xml:"interface"`
// Serials     []DomainSerial     `xml:"serial"`
// Consoles    []DomainConsole    `xml:"console"`
// Inputs      []DomainInput      `xml:"input"`
// Graphics    []DomainGraphic    `xml:"graphics"`
// Videos      []DomainVideo      `xml:"video"`
// Channels    []DomainChannel    `xml:"channel"`
// MemBalloon  *DomainMemBalloon  `xml:"memballoon"`
// Sounds      []DomainSound      `xml:"sound"`
// RNGs        []DomainRNG        `xml:"rng"`

// MAC         *DomainInterfaceMAC         `xml:"mac"`
// Model       *DomainInterfaceModel       `xml:"model"`
// Source      *DomainInterfaceSource      `xml:"source"`
// Target      *DomainInterfaceTarget      `xml:"target"`
// Alias       *DomainInterfaceAlias       `xml:"alias"`
// Link        *DomainInterfaceLink        `xml:"link"`
// Boot        *DomainDeviceBoot           `xml:"boot"`
// Script      *DomainInterfaceScript      `xml:"script"`
// Driver      *DomainInterfaceDriver      `xml:"driver"`
// Virtualport *DomainInterfaceVirtualport `xml:"virtualport"`
// Bandwidth   *DomainInterfaceBandwidth   `xml:"bandwidth"`
// Address     *DomainAddress              `xml:"address"`

func (ds *domainSettings) setupInterfaces(config *VMConfig, domainDef *libvirtxml.Domain) error {
      // <address type='pci' domain='0x0000' bus='0x00' slot='0x03' function='0x0'/>
		mac := config.ContainerLabels["mac"]
		bridge := config.ContainerLabels["bridge_name"]
		bridge_type := config.ContainerLabels["bridge_type"]
		iface := libvirtxml.DomainInterface{
			Type: "bridge",
			MAC: &libvirtxml.DomainInterfaceMAC{Address: mac},
			Source: &libvirtxml.DomainInterfaceSource{Bridge: bridge},
			Model: &libvirtxml.DomainInterfaceModel{Type: "rtl8139"},
			Target: &libvirtxml.DomainInterfaceTarget{Dev: "rio"},
			Alias: &libvirtxml.DomainInterfaceAlias{Name: "net0"},
			Address: &libvirtxml.DomainAddress{Type: "pci"},
		}
		if bridge_type != "" {
			iface.Virtualport = &libvirtxml.DomainInterfaceVirtualport{Type: bridge_type}
		}
		devIface := domainDef.Devices.Interfaces
		if devIface != nil {
			devIface = append(devIface, iface)
			domainDef.Devices.Interfaces = devIface
		}
  return nil
}

func (ds *domainSettings) setupControllers(config *VMConfig, domainDef *libvirtxml.Domain) error {
	return nil
}

func (ds *domainSettings) setupGraphics(config *VMConfig, domainDef *libvirtxml.Domain) error {
	//    <graphics type='vnc' port='5902' autoport='yes' listen='0.0.0.0'>
  //      <listen type='address' address='0.0.0.0'/>
  //    </graphics>
	port, _ := strconv.Atoi(config.ContainerLabels["vnc_port"])
	grp :=	 libvirtxml.DomainGraphic{
		Type: "vnc",
		Port: port,
		AutoPort: "yes",
		Listen: "0.0.0.0",
		Listeners: []libvirtxml.DomainGraphicListener{ libvirtxml.DomainGraphicListener{Type: "address", Address: "0.0.0.0"}},
	}
	devGrp := domainDef.Devices.Graphics
	if devGrp != nil {
		devGrp = append(devGrp, grp)
		domainDef.Devices.Graphics = devGrp
	}
  return nil
}

func (ds *domainSettings) setupInputsVideo(config *VMConfig, domainDef *libvirtxml.Domain) error {
	// `   <input type='mouse' bus='ps2'>
  //      <alias name='input0'/>
  //    </input>
  //    <input type='keyboard' bus='ps2'>
  //      <alias name='input1'/>
  //    </input>

  //    <video>
  //      <model type='cirrus' vram='16384' heads='1' primary='yes'/>
  //      <alias name='video0'/>
  //      <address type='pci' domain='0x0000' bus='0x00' slot='0x02' function='0x0'/>
  //    </video>
  //    <memballoon model='virtio'>
  //      <alias name='balloon0'/>
  //      <address type='pci' domain='0x0000' bus='0x00' slot='0x06' function='0x0'/>
  //    </memballoon>`

	dvideo := libvirtxml.DomainVideo{
		Model: libvirtxml.DomainVideoModel{Type: "cirrus"},
		Address: &libvirtxml.DomainAddress{Type: "pci"},
	}

	dInputs := []libvirtxml.DomainInput{
		{Type: "keyboard",	Bus: "ps2"},
		{Type: "mouse",	Bus: "ps2"},
	}

	devInputs := domainDef.Devices.Inputs
	if devInputs != nil {
		devInputs = append(devInputs, dInputs...)
		domainDef.Devices.Inputs = devInputs
	}
	devVideos := domainDef.Devices.Videos
	if devVideos != nil {
		devVideos = append(devVideos, dvideo)
		domainDef.Devices.Videos = devVideos
	}

	return nil
}


func (ds *domainSettings) setupOtherParams(config *VMConfig, domainDef *libvirtxml.Domain) error {
	// `   <seclabel type='dynamic' model='apparmor' relabel='yes'>
  //    <label>libvirt-81b77229-3955-42a5-8431-9bbfe573a578</label>
  //    <imagelabel>libvirt-81b77229-3955-42a5-8431-9bbfe573a578</imagelabel>
  //  </seclabel>
  //  <seclabel type='dynamic' model='dac' relabel='yes'>
  //    <label>+0:+0</label>
  //    <imagelabel>+0:+0</imagelabel>
  //  </seclabel>`
	 return nil
}


func canUseKvm() bool {
	if os.Getenv("VIRTLET_DISABLE_KVM") != "" {
		glog.V(0).Infof("VIRTLET_DISABLE_KVM env var not empty, using plain qemu")
		return false
	}
	return true
}

type VirtualizationTool struct {
	domainConn   virt.VirtDomainConnection
	volumePool   virt.VirtStoragePool
	imageManager ImageManager
	// metadataStore  metadata.MetadataStore

	clock          clockwork.Clock
	forceKVM       bool
	nodeletRootDir string
	contextDir     string
	rawDevices     []string
	volumeSource   VMVolumeSource
}

var _ VolumeOwner = &VirtualizationTool{}

func NewVirtualizationTool(domainConn virt.VirtDomainConnection, storageConn virt.VirtStorageConnection, imageManager ImageManager,
	volumePoolName, rawDevices,contextDir string, volumeSource VMVolumeSource) (*VirtualizationTool, error) {

	volumePool, err := ensureStoragePool(storageConn, volumePoolName)
	if err != nil {
		return nil, err
	}
	return &VirtualizationTool{
		domainConn: domainConn,
	  volumePool:    volumePool,
		imageManager: imageManager,
		clock:        clockwork.NewRealClock(),
		// FIXME: nodelet's --root-dir may be something other than /var/lib/nodelet
		// Need to remove it from daemonset mounts (both dev and non-dev)
		// Use 'nsenter -t 1 -m -- tar ...' or something to grab the path
		// from root namespace
		contextDir: contextDir,
		nodeletRootDir: defaultNodeletRootDir,
		rawDevices:     strings.Split(rawDevices, ","),
		volumeSource:   volumeSource,
	}, nil
}

func (v *VirtualizationTool) SetForceKVM(forceKVM bool) {
	v.forceKVM = forceKVM
}

func (v *VirtualizationTool) SetClock(clock clockwork.Clock) {
	v.clock = clock
}

func (v *VirtualizationTool) SetNodeletRootDir(nodeletRootDir string) {
	v.nodeletRootDir = nodeletRootDir
}

func (v *VirtualizationTool) getVMVolumes(config *VMConfig) ([]VMVolume, error) {
	return v.volumeSource(config, v)
}



func (v *VirtualizationTool) setupVolumes(config *VMConfig, domainDef *libvirtxml.Domain) error {
	vmVols, err := v.getVMVolumes(config)
	if err != nil {
		return err
	}
	glog.V(4).Infof("************setup Volumes******************")
	diskDriverFactory, err := getDiskDriverFactory(DiskDriverVirtio) // config.ParsedAnnotations.DiskDriver
	if err != nil {
		glog.V(4).Infof("************getDiskDriverFactory******err************ %s", err.Error())
		return err
	}
	glog.V(4).Infof("************getDiskDriverFactory***done***************")
	volumeMap := make(map[string]string)
	var diskDrivers []diskDriver
	for n, vmVol := range vmVols {
		driver, err := diskDriverFactory(n)
		if err != nil {
			glog.V(4).Infof("************diskDriverFactory***err*************** %s", err.Error())
			return err
		}
		diskDrivers = append(diskDrivers, driver)
		uuid := vmVol.Uuid()
		if uuid != "" {
			volumeMap[uuid] = driver.devPath()
		}
	}
	glog.V(4).Infof("************diskDriverFactory***done*************** %#v", vmVols)
	for n, vmVol := range vmVols {
		glog.V(4).Infof("************Setup******************%#v   %v ", vmVol, n)
		diskDef, err := vmVol.Setup(volumeMap)
		if err != nil {
			// try to tear down volumes that were already set up
			for _, vmVol := range vmVols[:n] {
				if err := vmVol.Teardown(); err != nil {
					glog.V(4).Infof("************vmVol.Setup************err******%s", err.Error())
					glog.Warningf("Failed to tear down a volume on error: %v", err)
				}
			}

			glog.V(4).Infof("*******after tear*****Setup*************err*****  %s ", err.Error())

			return err
		}
		glog.V(4).Infof("******target*      diskDef*****  %v ", diskDef)
		diskDef.Target = diskDrivers[n].target()
		diskDef.Address = diskDrivers[n].address()
		domainDef.Devices.Disks = append(domainDef.Devices.Disks, *diskDef)
	}
	glog.V(4).Infof("************vmVol.Setup***done***************")
	return nil
}

func (v *VirtualizationTool) teardownVolumes(config *VMConfig) error {
	vmVols, err := v.getVMVolumes(config)
	if err != nil {
		return err
	}
	var errs []string
	for _, vmVol := range vmVols {
		if err := vmVol.Teardown(); err != nil {
			errs = append(errs, err.Error())
		}
	}
	if errs != nil {
		return fmt.Errorf("failed to tear down some of the volumes:\n%s", strings.Join(errs, "\n"))
	}
	return nil
}

func vmLogLocation() string {
	logLocation := os.Getenv("VIRTLET_VM_LOG_LOCATION")
	if logLocation == "" {
		return vmLogLocationPty
	}
	return logLocation
}

func (v *VirtualizationTool) RemoveLibvirtSandboxLog(sandboxId string) error {
	logLocation := vmLogLocation()
	if logLocation == vmLogLocationPty {
		return nil
	}
	return os.RemoveAll(filepath.Join(logLocation, sandboxId))
}

func (v *VirtualizationTool) addSerialDevicesToDomain(sandboxId, containerName string, containerAttempt uint32, domain *libvirtxml.Domain, settings domainSettings) error {
	port := uint(0)
	if settings.vmLogLocation != vmLogLocationPty {
		logDir := filepath.Join(settings.vmLogLocation, sandboxId)
		logPath := filepath.Join(logDir, fmt.Sprintf("%s_%d.log", containerName, containerAttempt))

		// Prepare directory where libvirt will store log file to.
		if _, err := os.Stat(logDir); os.IsNotExist(err) {
			if err := os.Mkdir(logDir, 0755); err != nil {
				return fmt.Errorf("failed to create vmLogDir %q: %v", logDir, err)
			}
			if err := ChownForEmulator(logDir); err != nil {
				return fmt.Errorf("failed to chown vmLogDir %q: %v", err)
			}
		}

		domain.Devices.Serials = []libvirtxml.DomainSerial{
			{
				Type:   "file",
				Target: &libvirtxml.DomainSerialTarget{Port: &port},
				Source: &libvirtxml.DomainChardevSource{Path: logPath},
			},
		}
		domain.Devices.Consoles = []libvirtxml.DomainConsole{
			{
				Type:   "file",
				Target: &libvirtxml.DomainConsoleTarget{Type: "serial", Port: &port},
				Source: &libvirtxml.DomainChardevSource{Path: logPath},
			},
		}
	} else {
		domain.Devices.Serials = []libvirtxml.DomainSerial{
			{
				Type:   "pty",
				Target: &libvirtxml.DomainSerialTarget{Port: &port},
			},
		}
		domain.Devices.Consoles = []libvirtxml.DomainConsole{
			{
				Type:   "pty",
				Target: &libvirtxml.DomainConsoleTarget{Type: "serial", Port: &port},
			},
		}
	}
	return nil
}

func (v *VirtualizationTool) setupvolumes(isoPath string, config *VMConfig, domainConf *libvirtxml.Domain) error {
	diskDef := &libvirtxml.DomainDisk{
		Type:   "file",
		Device: "disk",
		Driver: &libvirtxml.DomainDiskDriver{Name: "qemu", Type: "raw"},
		Source: &libvirtxml.DomainDiskSource{File: config.Image},
	}

	isoDef := &libvirtxml.DomainDisk{
		Type:   "file",
		Device: "cdrom",
		Driver: &libvirtxml.DomainDiskDriver{Name: "qemu", Type: "iso"},
		Source: &libvirtxml.DomainDiskSource{File: isoPath},
	}

	diskDriverFactory, err := getDiskDriverFactory(DiskDriverVirtio) // config.ParsedAnnotations.DiskDriver
	if err != nil {
		glog.V(4).Infof("************getDiskDriverFactory******err************ %s", err.Error())
		return  err
	}
	driver, err := diskDriverFactory(0)
	if err != nil {
		glog.V(4).Infof("************diskDriverFactory***err*************** %s", err.Error())
		return  err
	}

	diskDef.Target = driver.target()
	diskDef.Address = driver.address()
	domainConf.Devices.Disks = append(domainConf.Devices.Disks, *diskDef)
	driver, err = diskDriverFactory(1)
	if err != nil {
		glog.V(4).Infof("************diskDriverFactory***err***3************ %s", err.Error())
		return  err
	}

	isoDef.Target = driver.target()
	isoDef.Address = driver.address()
	domainConf.Devices.Disks = append(domainConf.Devices.Disks, *isoDef)
	return nil
}

func (v *VirtualizationTool) writeContext(contextPath string, labels map[string]string) error {
	lines := []string{}
	for key, value := range labels {
    lines = append(lines,fmt.Sprintf(`%s="%s\n"`,key, value))
	}
  return utilio.WriteLines(lines, contextPath)
}

func (v *VirtualizationTool) mkdir(path string) error {
	app := "mkdir"
	arg0 := "-p"
	arg1 := path
	cmd := exec.Command(app, arg0, arg1)
	glog.V(4).Infof("************mkdir**exec***command******* %s %s %s", app, arg0, arg1)
	_, err := cmd.Output()
	if err != nil {
		glog.V(4).Infof("************cpContext**exec***err******* %s", err.Error())
		return err
	}
	return nil
}
func (v *VirtualizationTool) contextFiles(contextDir string) []string {
	contextFiles := []string{}
	files, err := ioutil.ReadDir(contextDir)
	if err != nil {
			glog.V(4).Infof("%v",err)
	}
	for _, f := range files {
     contextFiles = append(contextFiles, contextDir + f.Name())
	 }
	 return contextFiles
}
func (v *VirtualizationTool) createISO(vmdir string, labels map[string]string) (string, error) {
	contextPath := vmdir + "/context.sh"
	err := v.writeContext(contextPath, labels)
	if err != nil {
		glog.V(4).Infof("************cpContext*****err******* %s", err.Error())
		return "", err
	}
	outPath := vmdir + "/context.iso"

	contextFiles := v.contextFiles("/var/lib/rioos/context/")
	contextFiles = append(contextFiles, contextPath)
	// genisoimage -V CONTEXT -o iso_outputname -r context.sh init.sh gulpd VERSION
	args := []string{"-V", "CONTEXT" ,"-o",outPath ,"-r" }
  cmdArgs := append(args, contextFiles...)
	fmt.Printf("************iso**exec***command*******\n %v ", cmdArgs)
	cmd := exec.Command("genisoimage", cmdArgs...)
	out, err := cmd.Output()
	if err != nil {
		glog.V(4).Infof("error generating context iso : %v", err.Error())
		return "", err
	}
	fmt.Println(string(out))
	return outPath, nil
}

func (v *VirtualizationTool) clone(src, dest string) error {
	// genisoimage -V CONTEXT -o iso_outputname -r context.sh init.sh gulpd VERSION
	app := "cp"
	cmd := exec.Command(app, src, dest)
	_, err := cmd.Output()
	if err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		return err
	}
	return nil
}

func (v *VirtualizationTool) CreateContainer(config *VMConfig, netFdKey string) (string, error) {
	if err := config.LoadAnnotations(); err != nil {
		return "", err
	}

	domainUUID := utils.NewUuid5(ContainerNsUuid, config.PodSandboxId)
	// FIXME: this field should be moved to VMStatus struct (to be added)
	config.DomainUUID = domainUUID
	settings := domainSettings{
		domainUUID: domainUUID,
		// Note: using only first 13 characters because libvirt has an issue with handling
		// long path names for qemu monitor socket
		domainName:    "nodelet-" + domainUUID[:5] + "-" + config.Name,
		netFdKey:      netFdKey,
		vmLogLocation: vmLogLocation(),
	}
  settings.init()
	// cloneName := "virtlet_root_" + settings.domainUUID
	settings.vcpuNum = config.ParsedAnnotations.VCPUCount
	settings.memory = int(config.MemoryLimitInBytes)
	settings.cpuShares = uint(config.CpuShares)
	settings.cpuPeriod = uint64(config.CpuPeriod)
	// Specified cpu bandwidth limits for domains actually are set equal per each vCPU by libvirt
	// Thus, to limit overall VM's cpu threads consumption by set value in pod definition need to perform division
	settings.cpuQuota = config.CpuQuota / int64(settings.vcpuNum)
	settings.memoryUnit = "KiB"
	if settings.memory == 0 {
		settings.memory = defaultMemory
		settings.memoryUnit = defaultMemoryUnit
	}


	settings.useKvm = v.forceKVM || canUseKvm()
	domainConf := settings.createDomain(config)

	// if err := v.setupVolumes(config, domainConf); err != nil {
	// 	return "", err
	// }
	vmdir := "/var/lib/rioos/vms/" + config.PodSandboxId
	err := v.mkdir(vmdir)
	if err != nil {
		return "", err
	}

	config.ContainerLabels["ASSEMBLY_ID"] = config.PodSandboxId
	isoPath, err := v.createISO(vmdir, config.ContainerLabels)
	if err != nil {
		glog.V(4).Infof("************createISO*****err******* %s", err.Error())
		return "", err
	}

	glog.V(4).Infof("************createISO*****done******* ")

	// // imagepath, err := v.cloneImage("/var/lib/rioos/vms/" + config.PodSandboxId + "/" + vmname)
	// // if err != nil {
	// // 	glog.V(4).Infof("************cloneImage*****err******* %s",err.Error())
	// // 	return "", err
	// // }
	// //
	// // glog.V(4).Infof("************cloneImage*****done******* ")
	//
	// // isoPath := "/var/lib/virtlet/nocloud/nocloud-ebe34812-990e-5143-5339-807901eb4803.iso"
	// imagePath := "/var/lib/rioos/nodelet/images/rioos_2.0"

	//
v.setupvolumes(isoPath, config, domainConf)

	glog.V(4).Infof("**********setup Volumes****dong**************")

	// ok := false
	// defer func() {
	// 	if ok {
	// 		return
	// 	}
	// 	  glog.V(4).Infof("**********defer func()*removeDomain*****************")
	// 	if err := v.removeDomain(settings.domainUUID, config, rioapi.ContainerState_CONTAINER_UNKNOWN, true); err != nil {
	// 		glog.Warningf("Failed to remove domain %q: %v", settings.domainUUID, err)
	// 	}
	// }()

	containerAttempt := config.Attempt
	if err := v.addSerialDevicesToDomain(config.PodSandboxId, config.Name, containerAttempt, domainConf, settings); err != nil {
		glog.V(4).Infof("**********addSerial DevicesToDomain****error**************", err.Error())
		return "", err
	}

	labels := map[string]string{}
	for k, v := range config.ContainerLabels {
		labels[k] = v
	}
	labels[riotypes.RioosPodNameLabel] = config.PodName
	labels[riotypes.RioosPodNamespaceLabel] = config.PodNamespace
	labels[riotypes.RioosPodUIDLabel] = config.PodSandboxId
	labels[riotypes.RioosContainerNameLabel] = config.Name

	// bridge := "virbr0"
	// vncPort := 5902
	// ram := "10240"
	// cpu := "1"
	// xml := fmt.Sprintf(defaultXML, settings.domainName, settings.domainUUID, ram, ram, cpu, imagePath, isoPath, bridge, vncPort)
	if _, err := v.domainConn.DefineDomain(domainConf); err != nil {
		glog.V(4).Infof("**********DefineDomain****error**************", err.Error())
		return "", err
	}

	domain, err := v.domainConn.LookupDomainByUUIDString(settings.domainUUID)
	if err == nil {
		glog.V(4).Infof("**********LookupDomainByUUIDString****nil**************%v", err)
		// FIXME: do we really need this?
		// (this causes an GetInfo() call on the domain in case of libvirt)
		res, err := domain.State()
		glog.V(4).Infof("**********LookupDomain StateState****error************** %v  %v", res, err)
	}
	glog.V(4).Infof(" ******** Defining successfully  :")
	glog.V(4).Infof("**********domain**************************%#v", domain)

	// if err == nil {
	// 	// FIXME: store VMConfig + VMStatus (to be added)
	// 	err = v.metadataStore.Container(settings.domainUUID).Save(
	// 		func(_ *metadata.ContainerInfo) (*metadata.ContainerInfo, error) {
	// 			return &metadata.ContainerInfo{
	// 				SandboxID:           config.PodSandboxId,
	// 				Name:                config.Name,
	// 				CreatedAt:           v.clock.Now().UnixNano(),
	// 				Image:               config.Image,
	// 				RootImageVolumeName: cloneName,
	// 				Labels:              labels,
	// 				Annotations:         config.ContainerAnnotations,
	// 				Attempt:             config.Attempt,
	// 				State:               rioapi.ContainerState_CONTAINER_CREATED,
	// 			}, nil
	// 		})
	// }
	if err != nil {
		glog.V(4).Infof("**********Domain defined error**************", err.Error())
		return "", err
	}
	glog.V(4).Infof("**********Domain defined successfully**************")
	// ok := true
	return settings.domainUUID, nil
}

func (v *VirtualizationTool) startContainer(containerId string) error {
	glog.V(4).Infof("**********startContainer*********containerId*****", containerId)
	domain, err := v.domainConn.LookupDomainByUUIDString(containerId)
	if err != nil {
		glog.V(4).Infof("**********LookupDomainByUUIDString****err********** %s", err.Error())
		return fmt.Errorf("failed to look up domain %q: %v", containerId, err)
	}

	state, err := domain.State()
	if err != nil {
		glog.V(4).Infof("**********domain state****err********** %s", err.Error())
		return fmt.Errorf("failed to get state of the domain %q: %v", containerId, err)
	}
	if state != virt.DOMAIN_SHUTOFF {
		return fmt.Errorf("domain %q: bad state %v upon StartContainer()", containerId, state)
	}
	glog.V(4).Infof("**********create****err********** ")
	if err = domain.Create(); err != nil {
		glog.V(4).Infof("**********domain state**create**err********** %s", err.Error())
		return fmt.Errorf("failed to create domain %q: %v", containerId, err)
	}
	glog.V(4).Infof("**********domain**create**successfully**********")
	// // XXX: maybe we don't really have to wait here but I couldn't
	// // find it in libvirt docs.
	// if err = utils.WaitLoop(func() (bool, error) {
	// 	state, err := domain.State()
	// 	if err != nil {
	// 		return false, fmt.Errorf("failed to get state of the domain %q: %v", containerId, err)
	// 	}
	// 	switch state {
	// 	case virt.DOMAIN_RUNNING:
	// 		return true, nil
	// 	case virt.DOMAIN_SHUTDOWN:
	// 		return false, fmt.Errorf("unexpected shutdown for new domain %q", containerId)
	// 	case virt.DOMAIN_CRASHED:
	// 		return false, fmt.Errorf("domain %q crashed on start", containerId)
	// 	default:
	// 		return false, nil
	// 	}
	// }, domainStartCheckInterval, domainStartTimeout, v.clock); err != nil {
	// 	return err
	// }
	// return v.metadataStore.Container(containerId).Save(
	// 	func(c *metadata.ContainerInfo) (*metadata.ContainerInfo, error) {
	// 		c.State = rioapi.ContainerState_CONTAINER_RUNNING
	// 		c.StartedAt = v.clock.Now().UnixNano()
	// 		return c, nil
	// 	})

	return nil
}

func (v *VirtualizationTool) StartContainer(containerId string) error {
	if err := v.startContainer(containerId); err != nil {
		// FIXME: we do this here because nodelet may attempt new `CreateContainer()`
		// calls for this VM after failed `StartContainer()` without first removing it.
		// Better solution is perhaps moving domain setup logic to `StartContainer()`
		// and cleaning it all up upon failure, but for now we just remove the VM
		// so the next `CreateContainer()` call succeeds.
		if rmErr := v.RemoveContainer(containerId); rmErr != nil {
			return fmt.Errorf("container start error: %v \n+ container removal error: %v", err, rmErr)
		}

		return err
	}

	return nil
}

func (v *VirtualizationTool) StopContainer(containerId string, timeout time.Duration) error {
	domain, err := v.domainConn.LookupDomainByUUIDString(containerId)
	if err != nil {
		return err
	}

	// // We try to shut down the VM gracefully first. This may take several attempts
	// // because shutdown requests may be ignored e.g. when the VM boots.
	// // If this fails, we just destroy the domain (i.e. power off the VM).
	// err = utils.WaitLoop(func() (bool, error) {
	// 	_, err := v.domainConn.LookupDomainByUUIDString(containerId)
	// 	if err == virt.ErrDomainNotFound {
	// 		return true, nil
	// 	}
	// 	if err != nil {
	// 		return false, fmt.Errorf("failed to look up the domain %q: %v", containerId, err)
	// 	}
	//
	// 	// domain.Shutdown() may return 'invalid operation' error if domain is already
	// 	// shut down. But checking the state beforehand will not make the situation
	// 	// any simpler because we'll still have a race, thus we need multiple attempts
	// 	domainShutdownErr := domain.Shutdown()
	//
	// 	state, err := domain.State()
	// 	if err != nil {
	// 		return false, fmt.Errorf("failed to get state of the domain %q: %v", containerId, err)
	// 	}
	//
	// 	if state == virt.DOMAIN_SHUTOFF {
	// 		return true, nil
	// 	}
	//
	// 	if domainShutdownErr != nil {
	// 		// The domain is not in 'DOMAIN_SHUTOFF' state and domain.Shutdown() failed,
	// 		// so we need to return the error that happened during Shutdown()
	// 		return false, fmt.Errorf("failed to shut down domain %q: %v", containerId, err)
	// 	}
	//
	// 	return false, nil
	// }, domainShutdownRetryInterval, timeout, v.clock)

	if err != nil {
		glog.Warningf("Failed to shut down VM %q: %v -- trying to destroy the domain", containerId, err)
		// if the domain is destroyed successfully we return no error
		if err = domain.Destroy(); err != nil {
			return fmt.Errorf("failed to destroy the domain: %v", err)
		}
	}

	// if err == nil {
	// 	err = v.metadataStore.Container(containerId).Save(
	// 		func(c *metadata.ContainerInfo) (*metadata.ContainerInfo, error) {
	// 			c.State = rioapi.ContainerState_CONTAINER_EXITED
	// 			return c, nil
	// 		})
	// }

	if err == nil {
		// Note: volume cleanup is done right after domain has been stopped
		// due to by the time the ContainerRemove request all flexvolume
		// data is already removed by nodelet's VolumeManager
		return v.cleanupVolumes(containerId)
	}

	return err
}

func (v *VirtualizationTool) getVMConfigFromMetadata(containerId string) (*VMConfig, rioapi.ContainerState, error) {
	// containerInfo, err := v.metadataStore.Container(containerId).Retrieve()
	// if err != nil {
	// 	glog.Errorf("Error when retrieving domain %q info from metadata store: %v", containerId, err)
	// 	return nil, rioapi.ContainerState_CONTAINER_UNKNOWN, err
	// }
	// if containerInfo == nil {
	// 	// the vm is already removed
	// 	return nil, rioapi.ContainerState_CONTAINER_UNKNOWN, nil
	// }

	podAnnotations := map[string]string{}
	// if containerInfo.SandboxID != "" {
	// 	sandbox, err := v.metadataStore.PodSandbox(containerInfo.SandboxID).Retrieve()
	// 	if err != nil {
	// 		glog.Errorf("Error when retrieving sandbox %q info from metadata store: %v", containerInfo.SandboxID, err)
	// 		return nil, rioapi.ContainerState_CONTAINER_UNKNOWN, nil
	// 	}
	// 	podAnnotations = sandbox.Annotations
	// }

	// TODO: here we're using incomplete VMConfig to tear down the volumes
	// What actually needs to be done is storing VMConfig and VMStatus (to be added)
	config := &VMConfig{
		// PodSandboxId:         containerInfo.SandboxID,
		// Name:                 containerInfo.Name,
		// Image:                containerInfo.Image,
		DomainUUID:     containerId,
		PodAnnotations: podAnnotations,
		// ContainerAnnotations: containerInfo.Annotations,
		// ContainerLabels:      containerInfo.Labels,
	}

	// if err := config.LoadAnnotations(); err != nil {
	// 	glog.Errorf("Error when parsing annotations for domain %q : %v", containerId, err)
	// 	return nil, containerInfo.State, err
	// }
	cs := rioapi.ContainerState_CONTAINER_CREATED
	return config, cs, nil
}

func (v *VirtualizationTool) cleanupVolumes(containerId string) error {
	config, _, err := v.getVMConfigFromMetadata(containerId)

	if err != nil {
		return err
	}

	if config == nil {
		glog.Warningf("No info found for domain %q in metadata store. Volume cleanup skipped.", containerId)
		return nil
	}

	if err := v.teardownVolumes(config); err != nil {
		glog.Errorf("Volume teardown failed for domain %q: %v", containerId, err)
		return err

	}

	return nil
}

func (v *VirtualizationTool) removeDomain(containerId string, config *VMConfig, state rioapi.ContainerState, disallowVolumesTeardownFailure bool) error {
	// Give a chance to gracefully stop domain
	// TODO: handle errors - there could be e.g. lost connection error
	domain, err := v.domainConn.LookupDomainByUUIDString(containerId)
	if err != nil && err != virt.ErrDomainNotFound {
		return err
	}

	if domain != nil {
		if state == rioapi.ContainerState_CONTAINER_RUNNING {
			if err := domain.Destroy(); err != nil {
				return fmt.Errorf("failed to destroy the domain: %v", err)
			}
		}

		if err := domain.Undefine(); err != nil {
			return fmt.Errorf("error undefining the domain %q: %v", containerId, err)
		}

		// // Wait until domain is really removed or timeout after 5 sec.
		// if err := utils.WaitLoop(func() (bool, error) {
		// 	if _, err := v.domainConn.LookupDomainByUUIDString(containerId); err == virt.ErrDomainNotFound {
		// 		return true, nil
		// 	} else if err != nil {
		// 		// Unexpected error occured
		// 		return false, fmt.Errorf("error looking up domain %q: %v", containerId, err)
		// 	}
		// 	return false, nil
		// }, domainDestroyCheckInterval, domainDestroyTimeout, v.clock); err != nil {
		// 	return err
		// }
		return nil
	}

	if err := v.teardownVolumes(config); err != nil {
		if disallowVolumesTeardownFailure {
			return err
		} else {
			glog.Warningf("Error during volumes teardown for container %s: %v", containerId, err)
		}
	}

	return nil
}

// RemoveContainer tries to gracefully stop domain, then forcibly removes it
// even if it's still running
// it waits up to 5 sec for doing the job by libvirt
func (v *VirtualizationTool) RemoveContainer(containerId string) error {
	config, state, err := v.getVMConfigFromMetadata(containerId)

	if err != nil {
		return err
	}

	if config == nil {
		glog.Warningf("No info found for domain %q in metadata store. Domain cleanup skipped", containerId)
		return nil
	}

	if err := v.removeDomain(containerId, config, state, state == rioapi.ContainerState_CONTAINER_CREATED ||
		state == rioapi.ContainerState_CONTAINER_RUNNING); err != nil {
		return err
	}

	// if v.metadataStore.Container(containerId).Save(
	// 	func(_ *metadata.ContainerInfo) (*metadata.ContainerInfo, error) {
	// 		return nil, nil // delete container
	// 	},
	// ); err != nil {
	// 	glog.Errorf("Error when removing container '%s' from metadata store: %v", containerId, err)
	// 	return err
	// }

	return nil
}

func virtToRioState(domainState virt.DomainState, lastState rioapi.ContainerState) rioapi.ContainerState {
	var containerState rioapi.ContainerState

	switch domainState {
	case virt.DOMAIN_SHUTDOWN:
		// the domain is being shut down, but is still running
		fallthrough
	case virt.DOMAIN_RUNNING:
		containerState = rioapi.ContainerState_CONTAINER_RUNNING
	case virt.DOMAIN_PAUSED:
		if lastState == rioapi.ContainerState_CONTAINER_CREATED {
			containerState = rioapi.ContainerState_CONTAINER_CREATED
		} else {
			containerState = rioapi.ContainerState_CONTAINER_EXITED
		}
	case virt.DOMAIN_SHUTOFF:
		if lastState == rioapi.ContainerState_CONTAINER_CREATED {
			containerState = rioapi.ContainerState_CONTAINER_CREATED
		} else {
			containerState = rioapi.ContainerState_CONTAINER_EXITED
		}
	case virt.DOMAIN_CRASHED:
		containerState = rioapi.ContainerState_CONTAINER_EXITED
	case virt.DOMAIN_PMSUSPENDED:
		containerState = rioapi.ContainerState_CONTAINER_EXITED
	default:
		containerState = rioapi.ContainerState_CONTAINER_UNKNOWN
	}

	return containerState
}

// func (v *VirtualizationTool) getContainerInfo(domain virt.VirtDomain, containerId string) (*metadata.ContainerInfo, error) {
// 	// containerInfo, err := v.metadataStore.Container(containerId).Retrieve()
// 	// if err != nil {
// 	// 	return nil, err
// 	// }
// 	// if containerInfo == nil {
// 	// 	return nil, nil
// 	// }
// 	//
// 	// state, err := domain.State()
// 	// if err != nil {
// 	// 	return nil, err
// 	// }
// 	//
// 	// containerState := virtToRioState(state, containerInfo.State)
// 	// if containerInfo.State != containerState {
// 	// 	if err := v.metadataStore.Container(containerId).Save(
// 	// 		func(c *metadata.ContainerInfo) (*metadata.ContainerInfo, error) {
// 	// 			c.State = containerState
// 	// 			return c, nil
// 	// 		},
// 	// 	); err != nil {
// 	// 		return nil, err
// 	// 	}
// 	// 	containerInfo.State = containerState
// 	// }
// 	// return containerInfo, nil
// 	return nil, nil
// }

func filterContainer(container *rioapi.Container, filter *rioapi.ContainerFilter) bool {
	if filter != nil {
		if filter.Id != "" && container.Id != filter.Id {
			return false
		}

		if filter.PodSandboxId != "" && container.PodSandboxId != filter.PodSandboxId {
			return false
		}

		if filter.State != nil && container.State != filter.GetState().State {
			return false
		}
		filterSelector := filter.GetLabelSelector()
		if filterSelector != nil {
			sel := fields.SelectorFromSet(filterSelector)
			if !sel.Matches(fields.Set(container.GetLabels())) {
				return false
			}
		}
	}
	return true
}

func (v *VirtualizationTool) getContainer(domain virt.VirtDomain) (*rioapi.Container, error) {
	containerId, err := domain.UUIDString()
	if err != nil {
		return nil, err
	}

	// containerInfo, err := v.getContainerInfo(domain, containerId)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// if containerInfo == nil {
	// 	return nil, nil
	// }

	podSandboxId := "" //containerInfo.SandboxID

	metadata := &rioapi.ContainerMetadata{
	// Name:    containerInfo.Name,
	// Attempt: containerInfo.Attempt,
	}

	image := &rioapi.ImageSpec{Image: "containerInfo.Image"}

	container := &rioapi.Container{
		Id:           containerId,
		PodSandboxId: podSandboxId,
		Metadata:     metadata,
		Image:        image,
		// ImageRef:     containerInfo.Image,
		// State:        containerInfo.State,
		// CreatedAt:    containerInfo.CreatedAt,
		// Labels:       containerInfo.Labels,
		// Annotations:  containerInfo.Annotations,
	}
	return container, nil
}

func (v *VirtualizationTool) ListContainers(filter *rioapi.ContainerFilter) ([]*rioapi.Container, error) {
	containers := make([]*rioapi.Container, 0)

	if filter != nil {
		if filter.Id != "" {
			// Verify if there is container metadata
			// containerInfo, err := v.metadataStore.Container(filter.Id).Retrieve()
			// if err != nil {
			// 	return nil, err
			// }
			// if containerInfo == nil {
			// 	// There's no such container - looks like it's already removed, so return an empty list
			// 	return containers, nil
			// }

			// Query libvirt for domain found in metadata store
			// TODO: Distinguish lack of domain from other errors
			domain, err := v.domainConn.LookupDomainByUUIDString(filter.Id)
			if err != nil {
				// There's no such domain - looks like it's already removed, so return an empty list
				return containers, nil
			}
			container, err := v.getContainer(domain)
			if err != nil {
				return nil, err
			}

			if filter.PodSandboxId != "" && container.PodSandboxId != filter.PodSandboxId {
				return containers, nil
			}
			if filterContainer(container, filter) {
				containers = append(containers, container)
			}
			return containers, nil
		} else if filter.PodSandboxId != "" {
			// domainContainers, err := v.metadataStore.ListPodContainers(filter.PodSandboxId)
			// if err != nil {
			// 	// There's no such sandbox - looks like it's already removed, so return an empty list
			// 	return containers, nil
			// }
			// for _, containerMeta := range domainContainers {
			// 	// TODO: Distinguish lack of domain from other errors
			// 	domain, err := v.domainConn.LookupDomainByUUIDString(containerMeta.GetID())
			// 	if err != nil {
			// 		// There's no such domain - looks like it's already removed, so return an empty list
			// 		return containers, nil
			// 	}
			//
			// 	// Verify if there is container metadata
			// 	containerInfo, err := containerMeta.Retrieve()
			// 	if err != nil {
			// 		return nil, err
			// 	}
			// 	if containerInfo == nil {
			// 		// There's no such container - looks like it's already removed, but still is mentioned in sandbox
			// 		return nil, fmt.Errorf("container metadata not found, but it's still mentioned in sandbox %s", filter.PodSandboxId)
			// 	}
			//
			// 	container, err := v.getContainer(domain)
			// 	if err != nil {
			// 		return nil, err
			// 	}
			// 	if filterContainer(container, filter) {
			// 		containers = append(containers, container)
			// 	}
			// }
			return containers, nil
		}
	}

	// Get list of all defined domains from libvirt and check each container against remained filter settings
	domains, err := v.domainConn.ListDomains()
	if err != nil {
		return nil, err
	}
	for _, domain := range domains {
		container, err := v.getContainer(domain)
		if err != nil {
			return nil, err
		}

		if container == nil {
			containerId, err := domain.UUIDString()
			if err != nil {
				return nil, err
			}
			glog.V(0).Infof("Failed to find info in bolt for domain with id: %s, so just ignoring as not handled by virtlet.", containerId)
			continue
		}

		if filterContainer(container, filter) {
			containers = append(containers, container)
		}
	}

	return containers, nil
}

func (v *VirtualizationTool) ContainerStatus(containerId string) (*rioapi.ContainerStatus, error) {
	_, err := v.domainConn.LookupDomainByUUIDString(containerId)
	if err != nil {
		return nil, err
	}

	// containerInfo, err := v.getContainerInfo(domain, containerId)
	// if err != nil {
	// 	return nil, err
	// }
	//
	// if containerInfo == nil {
	// 	return nil, fmt.Errorf("missing containerInfo for containerId: %s", containerId)
	// }

	image := &rioapi.ImageSpec{Image: "containerInfo.Image"}

	return &rioapi.ContainerStatus{
		Id:       containerId,
		Metadata: &rioapi.ContainerMetadata{
		// Name:    containerInfo.Name,
		// Attempt: containerInfo.Attempt,
		},
		Image: image,
		// ImageRef:    containerInfo.Image,
		// State:       containerInfo.State,
		// CreatedAt:   containerInfo.CreatedAt,
		// StartedAt:   containerInfo.StartedAt,
		// Labels:      containerInfo.Labels,
		// Annotations: containerInfo.Annotations,
	}, nil
}

// VolumeOwner implementation follows

func (v *VirtualizationTool) StoragePool() virt.VirtStoragePool           { return v.volumePool }
func (v *VirtualizationTool) DomainConnection() virt.VirtDomainConnection { return v.domainConn }
func (v *VirtualizationTool) ImageManager() ImageManager                  { return v.imageManager }
func (v *VirtualizationTool) RawDevices() []string                        { return v.rawDevices }
func (v *VirtualizationTool) NodeletRootDir() string                      { return v.nodeletRootDir }

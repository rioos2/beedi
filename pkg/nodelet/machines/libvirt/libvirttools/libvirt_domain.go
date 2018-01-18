/* Copyright (c) 2017 RioCorp Inc. */

package libvirttools

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/golang/glog"
	libvirt "github.com/libvirt/libvirt-go"
	libvirtxml "github.com/libvirt/libvirt-go-xml"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/machines/libvirt/virt"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	// riotypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
)

type LibvirtDomainConnection struct {
	conn *libvirt.Connect
}

var _ virt.VirtDomainConnection = &LibvirtDomainConnection{}

func newLibvirtDomainConnection(conn *libvirt.Connect) *LibvirtDomainConnection {
	return &LibvirtDomainConnection{conn: conn}
}

func (dc *LibvirtDomainConnection) DefineDomain(def *libvirtxml.Domain) (virt.VirtDomain, error) {
	xml, err := def.Marshal()
	if err != nil {
		return nil, err
	}
	glog.V(2).Infof("Defining domain:\n%s", xml)
	d, err := dc.conn.DomainDefineXML(xml)
	if err != nil {
		return nil, err
	}

	return &LibvirtDomain{d}, nil
}

func (dc *LibvirtDomainConnection) ListDomains() ([]virt.VirtDomain, error) {
	domains, err := dc.conn.ListAllDomains(0)
	if err != nil {
		return nil, err
	}
	r := make([]virt.VirtDomain, len(domains))
	for n, d := range domains {
		// need to make a copy here
		curDomain := d
		r[n] = &LibvirtDomain{&curDomain}
	}
	return r, nil
}

func (dc *LibvirtDomainConnection) LookupDomainByName(name string) (virt.VirtDomain, error) {
	d, err := dc.conn.LookupDomainByName(name)
	if err != nil {
		libvirtErr, ok := err.(libvirt.Error)
		if ok && libvirtErr.Code == libvirt.ERR_NO_DOMAIN {
			return nil, virt.ErrDomainNotFound
		}
		return nil, err
	}
	return &LibvirtDomain{d}, nil
}

func (dc *LibvirtDomainConnection) LookupDomainByUUIDString(uuid string) (virt.VirtDomain, error) {
	d, err := dc.conn.LookupDomainByUUIDString(uuid)
	if err != nil {
		libvirtErr, ok := err.(libvirt.Error)
		if ok && libvirtErr.Code == libvirt.ERR_NO_DOMAIN {
			return nil, virt.ErrDomainNotFound
		}
		return nil, err
	}
	return &LibvirtDomain{d}, nil
}

func (dc *LibvirtDomainConnection) DefineSecret(def *libvirtxml.Secret) (virt.VirtSecret, error) {
	xml, err := def.Marshal()
	if err != nil {
		return nil, err
	}
	secret, err := dc.conn.SecretDefineXML(xml, 0)
	if err != nil {
		return nil, err
	}
	return &LibvirtSecret{secret}, nil
}

func (dc *LibvirtDomainConnection) LookupSecretByUUIDString(uuid string) (virt.VirtSecret, error) {
	secret, err := dc.conn.LookupSecretByUUIDString(uuid)
	if err != nil {
		libvirtErr, ok := err.(libvirt.Error)
		if ok && libvirtErr.Code == libvirt.ERR_NO_SECRET {
			return nil, virt.ErrSecretNotFound
		}
		return nil, err
	}
	return &LibvirtSecret{secret}, nil
}

func (dc *LibvirtDomainConnection) LookupSecretByUsageName(usageType string, usageName string) (virt.VirtSecret, error) {

	if usageType != "ceph" {
		return nil, fmt.Errorf("unsupported type %q for secret with usage name: %q", usageType, usageName)
	}

	secret, err := dc.conn.LookupSecretByUsage(libvirt.SECRET_USAGE_TYPE_CEPH, usageName)
	if err != nil {
		libvirtErr, ok := err.(libvirt.Error)
		if ok && libvirtErr.Code == libvirt.ERR_NO_SECRET {
			return nil, virt.ErrSecretNotFound
		}
		return nil, err
	}
	return &LibvirtSecret{secret}, nil
}

type LibvirtDomain struct {
	d *libvirt.Domain
}

var _ virt.VirtDomain = &LibvirtDomain{}

func (domain *LibvirtDomain) Create() error {
	return domain.d.Create()
}

func (domain *LibvirtDomain) Destroy() error {
	return domain.d.Destroy()
}

func (domain *LibvirtDomain) Undefine() error {
	return domain.d.Undefine()
}

func (domain *LibvirtDomain) Shutdown() error {
	return domain.d.Shutdown()
}

func (domain *LibvirtDomain) Reboot() error {
	return domain.d.Reboot(libvirt.DOMAIN_REBOOT_DEFAULT)
}

func (domain *LibvirtDomain) GetInfo() (*virt.DomainInfo, error) {
	info, err := domain.d.GetInfo()
	if err != nil {
		return nil, err
	}

	state, _ := domain.state(info.State)
	return &virt.DomainInfo{
		State:     state,
		MaxMem:    info.MaxMem,
		Memory:    info.Memory,
		NrVirtCpu: info.NrVirtCpu,
		CpuTime:   info.CpuTime,
	}, nil
}

func (domain *LibvirtDomain) SetMemory(memory uint64) error {
	return domain.d.SetMemory(memory)
}

func (domain *LibvirtDomain) SetVcpus(vcpu uint) error {
	return domain.d.SetVcpus(vcpu)
}

func (domain *LibvirtDomain) State() (virt.DomainState, error) {
	di, err := domain.d.GetInfo()
	if err != nil {
		return virt.DOMAIN_NOSTATE, err
	}
	return domain.state(di.State)
}

func (domain *LibvirtDomain) state(state libvirt.DomainState) (virt.DomainState, error) {
	switch state {
	case libvirt.DOMAIN_NOSTATE:
		return virt.DOMAIN_NOSTATE, nil
	case libvirt.DOMAIN_RUNNING:
		return virt.DOMAIN_RUNNING, nil
	case libvirt.DOMAIN_BLOCKED:
		return virt.DOMAIN_BLOCKED, nil
	case libvirt.DOMAIN_PAUSED:
		return virt.DOMAIN_PAUSED, nil
	case libvirt.DOMAIN_SHUTDOWN:
		return virt.DOMAIN_SHUTDOWN, nil
	case libvirt.DOMAIN_CRASHED:
		return virt.DOMAIN_CRASHED, nil
	case libvirt.DOMAIN_PMSUSPENDED:
		return virt.DOMAIN_PMSUSPENDED, nil
	case libvirt.DOMAIN_SHUTOFF:
		return virt.DOMAIN_SHUTOFF, nil
	default:
		return virt.DOMAIN_NOSTATE, fmt.Errorf("bad domain state %v", state)
	}
}

func (domain *LibvirtDomain) UUIDString() (string, error) {
	return domain.d.GetUUIDString()
}

func (domain *LibvirtDomain) Name() (string, error) {
	return domain.d.GetName()
}

type LibvirtSecret struct {
	s *libvirt.Secret
}

func (secret *LibvirtSecret) SetValue(value []byte) error {
	return secret.s.SetValue(value, 0)
}

func (secret *LibvirtSecret) Remove() error {
	return secret.s.Undefine()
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
			Emulator: "/usr/bin/kvm-spice",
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
				{Dev: "cdrom"},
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

func (ds *domainSettings) setupInterfaces(config *rioruntime.MachineConfig, domainDef *libvirtxml.Domain) error {
	// <address type='pci' domain='0x0000' bus='0x00' slot='0x03' function='0x0'/>
	if len(config.NetworkMap) == 0 {
		return fmt.Errorf("empty network count")
	}

	if domainDef.Devices.Interfaces == nil {
		domainDef.Devices.Interfaces = []libvirtxml.DomainInterface{}
	}

	devIface := domainDef.Devices.Interfaces
	// TODO: have to rewrite for all supported (linux/ovs) network types
	for i, network := range config.NetworkMap {
		// slot := libvirtxml.HexUint(i)
		iface := libvirtxml.DomainInterface{
			Type:   "bridge",
			Source: &libvirtxml.DomainInterfaceSource{Bridge: network.Bridge},
			Model:  &libvirtxml.DomainInterfaceModel{Type: "rtl8139"},
			Alias:  &libvirtxml.DomainInterfaceAlias{Name: "net0"},
			// Address: &libvirtxml.DomainAddress{Slot: &slot, Type: "pci"}, //Slot: strconv.FormatInt(i, 16),
		}

		if network.Mac != "" {
			iface.MAC =  &libvirtxml.DomainInterfaceMAC{Address: network.Mac}
		}

    if network.InterfaceTarget != "" {
			iface.Target = &libvirtxml.DomainInterfaceTarget{Dev: network.InterfaceTarget}
		} else {
			iface.Target = &libvirtxml.DomainInterfaceTarget{Dev: "rio-"+ strconv.Itoa(i)}
		}

		devIface = append(devIface, iface)
		domainDef.Devices.Interfaces = devIface

	}

	return nil
}

func (ds *domainSettings) setupControllers(config *rioruntime.MachineConfig, domainDef *libvirtxml.Domain) error {
	return nil
}

func (ds *domainSettings) setupGraphics(config *rioruntime.MachineConfig, domainDef *libvirtxml.Domain) error {
	//    <graphics type='vnc' port='5902' autoport='yes' listen='0.0.0.0'>
	//      <listen type='address' address='0.0.0.0'/>
	//    </graphics>
	autoport := "no"
	port, err := strconv.Atoi(config.Labels[v1.RioosMachineVNCPort])
	if err != nil {
		fmt.Printf("error parsing vnc port %s : %v ",config.Labels[v1.RioosMachineVNCPort], err)
	}

	if port <= 0 {
    autoport = "yes"
	}
	glog.V(4).Infof("graphics vnc port %v : %v ",port, autoport)
	grp := libvirtxml.DomainGraphic{
		Type:      "vnc",
		Port:      port,
		AutoPort:  autoport,
		Listen:    "0.0.0.0",
		Listeners: []libvirtxml.DomainGraphicListener{libvirtxml.DomainGraphicListener{Type: "address", Address: "0.0.0.0"}},
	}

	if domainDef.Devices.Graphics == nil {
		domainDef.Devices.Graphics = []libvirtxml.DomainGraphic{}
	}

	domainDef.Devices.Graphics = append(domainDef.Devices.Graphics, grp)

	return nil
}

func (ds *domainSettings) setupInputsVideo(config *rioruntime.MachineConfig, domainDef *libvirtxml.Domain) error {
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
		Model:   libvirtxml.DomainVideoModel{Type: "cirrus"},
		Address: &libvirtxml.DomainAddress{Type: "pci"},
	}

	dInputs := []libvirtxml.DomainInput{
		{Type: "keyboard", Bus: "ps2"},
		{Type: "mouse", Bus: "ps2"},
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

func (ds *domainSettings) setupOtherParams(config *rioruntime.MachineConfig, domainDef *libvirtxml.Domain) error {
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

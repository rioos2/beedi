/* Copyright (c) 2017 RioCorp Inc. */

package libvirt

import (
		"github.com/golang/glog"
	 lib "github.com/libvirt/libvirt-go"
	"k8s.io/api/core/v1"
   "fmt"
	 "os/exec"
)

const (
	xmlTemp = `<domain type='kvm'>
   <name>%s</name>
   <uuid>81b77229-3955-42a5-8431-9bbfe573a578</uuid>
   <memory unit='KiB'>%s</memory>
   <currentMemory unit='KiB'>%s</currentMemory>
   <vcpu placement='static'>%s</vcpu>
   <resource>
     <partition>/machine</partition>
   </resource>
   <os>
     <type arch='x86_64'>hvm</type>
     <boot dev='cdrom'/>
     <boot dev='hd'/>
   </os>
   <features>
     <acpi/>
     <apic/>
   </features>
   <cpu mode='custom' match='exact'>
     <model fallback='forbid'>IvyBridge</model>
   </cpu>
   <clock offset='utc'>
     <timer name='rtc' tickpolicy='catchup'/>
     <timer name='pit' tickpolicy='delay'/>
     <timer name='hpet' present='no'/>
   </clock>
   <on_poweroff>destroy</on_poweroff>
   <!--<on_reboot>destroy</on_reboot>-->
   <!--<on_crash>destroy</on_crash>-->
   <pm>
     <suspend-to-mem enabled='no'/>
     <suspend-to-disk enabled='no'/>
   </pm>
   <devices>
     <emulator>/usr/bin/kvm-spice</emulator>
     <disk type='file' device='disk'>
       <driver name='qemu' type='raw'/>
       <source file='%s'/>
       <backingStore/>
       <target dev='vda' bus='virtio'/>
       <alias name='virtio-disk0'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x05' function='0x0'/>
     </disk>
     <disk type='file' device='cdrom'>
         <driver name='qemu' type='raw'/>
         <source file='%s'/>
         <backingStore/>
         <target dev='hda' bus='ide'/>
         <readonly/>
         <alias name='ide0-0-0'/>
         <address type='drive' controller='0' bus='0' target='0' unit='0'/>
     </disk>
     <controller type='usb' index='0' model='ich9-ehci1'>
       <alias name='usb'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x04' function='0x7'/>
     </controller>
     <controller type='usb' index='0' model='ich9-uhci1'>
       <alias name='usb'/>
       <master startport='0'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x04' function='0x0' multifunction='on'/>
     </controller>
     <controller type='usb' index='0' model='ich9-uhci2'>
       <alias name='usb'/>
       <master startport='2'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x04' function='0x1'/>
     </controller>
     <controller type='usb' index='0' model='ich9-uhci3'>
       <alias name='usb'/>
       <master startport='4'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x04' function='0x2'/>
     </controller>
     <controller type='pci' index='0' model='pci-root'>
       <alias name='pci.0'/>
     </controller>
     <controller type='ide' index='0'>
       <alias name='ide'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x01' function='0x1'/>
     </controller>
     <interface type='network'>
       <mac address='52:54:00:1c:97:a5'/>
       <source network='default' bridge='%s'/>
       <target dev='vnet2'/>
       <model type='rtl8139'/>
       <alias name='net0'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x03' function='0x0'/>
     </interface>
     <serial type='pty'>
       <source path='/dev/pts/6'/>
       <target port='0'/>
       <alias name='serial0'/>
     </serial>
     <console type='pty' tty='/dev/pts/6'>
       <source path='/dev/pts/6'/>
       <target type='serial' port='0'/>
       <alias name='serial0'/>
     </console>
     <input type='mouse' bus='ps2'>
       <alias name='input0'/>
     </input>
     <input type='keyboard' bus='ps2'>
       <alias name='input1'/>
     </input>
     <graphics type='vnc' port='%d' autoport='yes' listen='0.0.0.0'>
       <listen type='address' address='0.0.0.0'/>
     </graphics>
     <video>
       <model type='cirrus' vram='16384' heads='1' primary='yes'/>
       <alias name='video0'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x02' function='0x0'/>
     </video>
     <memballoon model='virtio'>
       <alias name='balloon0'/>
       <address type='pci' domain='0x0000' bus='0x00' slot='0x06' function='0x0'/>
     </memballoon>
   </devices>
   <seclabel type='dynamic' model='apparmor' relabel='yes'>
     <label>libvirt-81b77229-3955-42a5-8431-9bbfe573a578</label>
     <imagelabel>libvirt-81b77229-3955-42a5-8431-9bbfe573a578</imagelabel>
   </seclabel>
   <seclabel type='dynamic' model='dac' relabel='yes'>
     <label>+0:+0</label>
     <imagelabel>+0:+0</imagelabel>
   </seclabel>
 </domain>`

	DefaultImageDir = "/var/run/rioos/imagesstore/"
	/*"  remote like : qemu+ssh://rajthilak@192.168.1.13/system"
	remote server should be password less access for that user */
	DefaultLibvirtSystem =  "qemu:///system"
	DefaultBridge = "rio"
)

type LibvirtRuntimeService interface {
	CreateMachine(assembly *v1.Assembly, count int) (domainName string, err error)
	StopMachine(domainName string) error
}

type libvirtRuntimeService struct {
	LibvirtEndpoint string
}

func NewLibvirtRuntimeService() LibvirtRuntimeService {
	return &libvirtRuntimeService{LibvirtEndpoint: DefaultLibvirtSystem}
}

func (lrs *libvirtRuntimeService) CreateMachine(assembly *v1.Assembly, count int) (domainName string, err error) {
	 var image, cpu, ram, imagePath, isoPath string
   image = assembly.GetImageName()
	 domainName = assembly.Name + assembly.Domain()
	 machinePath := DefaultImageDir + "vms" + "/" + assembly.Name + "_disk_1"
	 isoPath = DefaultImageDir + "vms" + "/" + assembly.Name + "_disk_0"
	 imagePath = DefaultImageDir + image
	 bridge := DefaultBridge
	 vncPort := 5901 + count
	 err = lrs.copySourceImageToMachine(imagePath, machinePath)
	 if err != nil {
		 return
	 }
	 err = lrs.genISOdisk(map[string]string{"ARAN_SERVER": "http://192.168.1.6:9636"}, isoPath)
	 if err != nil {
		 return
	 }
	xmlDomain := fmt.Sprintf(xmlTemp, domainName, ram, ram, cpu, machinePath, isoPath, bridge, vncPort)
	err = lrs.createMacine(xmlDomain)
	return
}

func (lrs *libvirtRuntimeService) createMacine(xmlDomain string)  error {
	conn, err := lrs.buildConnection()
	if err != nil {
		return err
	}
	dom, err := lrs.defineDomain(xmlDomain, conn)
	if err != nil {
		return  err
	}
	err = lrs.createXMLDomain(dom, conn)
	if err != nil {
		return err
	}

	return nil
}


func copy(src, dest string) error {
	app := "/bin/cp"
	cmd := exec.Command(app, src, dest)
	stdout, err := cmd.Output()
	if (err != nil) {
		 return err
	}
	glog.Infof("%s",string(stdout))
	return nil
}


func (lrs *libvirtRuntimeService) buildConnection() (*lib.Connect, error) {
	conn, err := lib.NewConnect(lrs.LibvirtEndpoint)
	if err != nil {
	  return nil, err
	}
	return conn, nil
}

func (lrs *libvirtRuntimeService) defineDomain(xmlDomain string, conn *lib.Connect) (*lib.Domain, error) {
	dom, err := conn.DomainDefineXML(xmlDomain)
	if err != nil {
		return nil, err
	}
	return dom, nil
}

func (lrs *libvirtRuntimeService) createXMLDomain(dom *lib.Domain, conn *lib.Connect) error {
	defer func() {
		dom.Free()
		if res, _ := conn.Close(); res != 0 {
			fmt.Printf("libvirt connection close got (%d), expected 0", res)
		}
	}()
	if err := dom.Create(); err != nil {
		return err
	}
	return nil
}

func (lrs *libvirtRuntimeService) copySourceImageToMachine(imagePath, machinePath string) error {
	return copy(imagePath, machinePath)
}

func (lrs *libvirtRuntimeService) genISOdisk(context map[string]string, isoPath string) error {
	return copy(DefaultImageDir + "disk0.iso",isoPath)
}

func (lrs *libvirtRuntimeService) StopMachine(domainName string) error {
	// if err := dom.Shutdown(); err != nil {
	// 	return err
	// }

	return nil
}

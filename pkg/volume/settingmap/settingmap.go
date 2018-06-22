/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package settingmap

import (
	"fmt"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	ioutil "gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/mount"
	"gitlab.com/rioos/beedi/pkg/util/strings"
	"gitlab.com/rioos/beedi/pkg/volume"
	volumeutil "gitlab.com/rioos/beedi/pkg/volume/util"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// ProbeVolumePlugin is the entry point for plugin detection in a package.
func ProbeVolumePlugins() []volume.VolumePlugin {
	return []volume.VolumePlugin{&settingMapPlugin{}}
}

const (
	settingMapPluginName = "rioos_sh/settingsmap"
	// rioos_sh_plugin_settingsmap
)

// settingMapPlugin implements the VolumePlugin interface.
type settingMapPlugin struct {
	host          volume.VolumeHost
	getSettingMap func(namespace, name string) (*v1.SettingMap, error)
}

var _ volume.VolumePlugin = &settingMapPlugin{}

func (plugin *settingMapPlugin) Init(host volume.VolumeHost) error {
	plugin.host = host
	plugin.getSettingMap = host.GetSettingMapFunc()
	return nil
}

func (plugin *settingMapPlugin) GetPluginName() string {
	return settingMapPluginName
}

func (plugin *settingMapPlugin) GetVolumeName(spec *volume.Spec) (string, error) {
	volumeSource, _ := getVolumeSource(spec)
	if volumeSource == nil {
		return "", fmt.Errorf("Spec does not reference a SettingMap volume type")
	}

	return fmt.Sprintf(
		"%v/%v",
		spec.Name(),
		volumeSource.Name), nil
}

func (plugin *settingMapPlugin) CanSupport(spec *volume.Spec) bool {
	return spec.Volume != nil && spec.Volume.SettingMap != nil
}

func (plugin *settingMapPlugin) RequiresRemount() bool {
	return true
}

func (plugin *settingMapPlugin) SupportsMountOption() bool {
	return false
}

func (plugin *settingMapPlugin) SupportsBulkVolumeVerification() bool {
	return false
}

func (plugin *settingMapPlugin) NewMounter(spec *volume.Spec, assembly *v1.Assembly, opts volume.VolumeOptions) (volume.Mounter, error) {
	return &settingMapVolumeMounter{
		settingMapVolume: &settingMapVolume{
			spec.Name(),
			assembly.UID,
			plugin,
			plugin.host.GetMounter(), // plugin.GetPluginName()
			plugin.host.GetWriter(),
			volume.MetricsNil{},
		},
		source:        *spec.Volume.SettingMap,
		assembly:      *assembly,
		opts:          &opts,
		getSettingMap: plugin.getSettingMap,
	}, nil
}

func (plugin *settingMapPlugin) NewUnmounter(volName string, assemblyUID string) (volume.Unmounter, error) {
	return &settingMapVolumeUnmounter{
		&settingMapVolume{
			volName,
			assemblyUID,
			plugin,
			plugin.host.GetMounter(), // plugin.GetPluginName()
			plugin.host.GetWriter(),
			volume.MetricsNil{},
		},
	}, nil
}

func (plugin *settingMapPlugin) ConstructVolumeSpec(volumeName, mountPath string) (*volume.Spec, error) {
	settingMapVolume := &v1.Volume{
		ObjectMeta: metav1.ObjectMeta{Name: volumeName},
		VolumeSource: v1.VolumeSource{
			SettingMap: &v1.SettingMapVolumeSource{},
		},
	}
	return volume.NewSpecFromVolume(settingMapVolume), nil
}

type settingMapVolume struct {
	volName     string
	assemblyUID string
	plugin      *settingMapPlugin
	mounter     mount.Interface
	writer      ioutil.Writer
	volume.MetricsNil
}

var _ volume.Volume = &settingMapVolume{}

func (sv *settingMapVolume) GetPath() string {
	return sv.plugin.host.GetAssemblyVolumeDir(sv.assemblyUID, strings.EscapeQualifiedNameForDisk(settingMapPluginName), sv.volName)
}

// settingMapVolumeMounter handles retrieving secrets from the API server
// and placing them into the volume on the host.
type settingMapVolumeMounter struct {
	*settingMapVolume

	source        v1.SettingMapVolumeSource
	assembly      v1.Assembly
	opts          *volume.VolumeOptions
	getSettingMap func(namespace, name string) (*v1.SettingMap, error)
}

var _ volume.Mounter = &settingMapVolumeMounter{}

func (sv *settingMapVolume) GetAttributes() volume.Attributes {
	return volume.Attributes{
		ReadOnly:        true,
		Managed:         true,
		SupportsSELinux: true,
	}
}

func wrappedVolumeSpec() volume.Spec {
	// This is the spec for the volume that this plugin wraps.
	return volume.Spec{
		// This should be on a tmpfs instead of the local disk; the problem is
		// charging the memory for the tmpfs to the right cgroup.  We should make
		// this a tmpfs when we can do the accounting correctly.
		Volume: &v1.Volume{VolumeSource: v1.VolumeSource{EmptyDir: &v1.EmptyDirVolumeSource{}}},
	}
}

// Checks prior to mount operations to verify that the required components (binaries, etc.)
// to mount the volume are available on the underlying node.
// If not, it returns an error
func (b *settingMapVolumeMounter) CanMount() error {
	return nil
}

func (b *settingMapVolumeMounter) SetUp(fsGroup *int64) error {
	return b.SetUpAt(b.GetPath(), fsGroup)
}

func (b *settingMapVolumeMounter) SetUpAt(dir string, fsGroup *int64) error {
	glog.V(3).Infof("Setting up volume %v for assembly %v at %v", b.volName, b.assembly.Id, dir)

	// Wrap EmptyDir, let it do the setup.
	wrapped, err := b.plugin.host.NewWrapperMounter(b.volName, wrappedVolumeSpec(), &b.assembly, *b.opts)
	if err != nil {
		return err
	}
	if err := wrapped.SetUpAt(dir, fsGroup); err != nil {
		return err
	}
	if err := volumeutil.MakeNestedMountpoints(b.volName, dir, b.assembly); err != nil {
		return err
	}

	optional := b.source.Optional != nil && *b.source.Optional
	settingMap, err := b.getSettingMap(b.assembly.Namespace, b.source.Name)
	if err != nil {
		if !(errors.IsNotFound(err) && optional) {
			glog.Errorf("Couldn't get settingMap %v/%v: %v", b.assembly.Namespace, b.source.Name, err)
			return err
		}
		settingMap = &v1.SettingMap{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: b.assembly.Namespace,
				Name:      b.source.Name,
			},
		}
	}

	if _, ok := settingMap.Data[v1.RioOSSettingMapType]; ok {
		_, err := b.plugin.host.WriteSettingsMapReferenceAsFile(b.assembly.Id, settingMap)
		if err != nil {
			return err
		}
		settingMap = &v1.SettingMap{
			ObjectMeta: metav1.ObjectMeta{
				Namespace: b.assembly.Namespace,
				Name:      b.source.Name,
			},
		}
	}

	totalBytes := totalBytes(settingMap)
	glog.V(3).Infof("Received settingMap %v/%v containing (%v) pieces of data, %v total bytes",
		b.assembly.Namespace,
		b.source.Name,
		len(settingMap.Data)+len(settingMap.BinaryData),
		totalBytes)

	payload, err := MakePayload(b.source.Items, settingMap, b.source.DefaultMode, optional)
	if err != nil {
		return err
	}

	writerContext := fmt.Sprintf("assembly %v/%v volume %v", b.assembly.Namespace, b.assembly.Name, b.volName)
	writer, err := volumeutil.NewAtomicWriter(dir, writerContext)
	if err != nil {
		glog.Errorf("Error creating atomic writer: %v", err)
		return err
	}

	err = writer.Write(payload)
	if err != nil {
		glog.Errorf("Error writing payload to dir: %v", err)
		return err
	}

	err = volume.SetVolumeOwnership(b, fsGroup)
	if err != nil {
		glog.Errorf("Error applying volume ownership settings for group: %v", fsGroup)
		return err
	}

	return nil
}

// Note: this function is exported so that it can be called from the projection volume driver
func MakePayload(mappings []v1.KeyToPath, settingMap *v1.SettingMap, defaultMode *int32, optional bool) (map[string]volumeutil.FileProjection, error) {
	if defaultMode == nil {
		return nil, fmt.Errorf("No defaultMode used, not even the default value for it")
	}

	payload := make(map[string]volumeutil.FileProjection, (len(settingMap.Data) + len(settingMap.BinaryData)))
	var fileProjection volumeutil.FileProjection

	if len(mappings) == 0 {
		for name, data := range settingMap.Data {
			fileProjection.Data = []byte(data)
			fileProjection.Mode = *defaultMode
			payload[name] = fileProjection
		}
		for name, data := range settingMap.BinaryData {
			fileProjection.Data = data
			fileProjection.Mode = *defaultMode
			payload[name] = fileProjection
		}
	} else {
		for _, ktp := range mappings {
			if stringData, ok := settingMap.Data[ktp.Key]; ok {
				fileProjection.Data = []byte(stringData)
			} else if binaryData, ok := settingMap.BinaryData[ktp.Key]; ok {
				fileProjection.Data = binaryData
			} else {
				if optional {
					continue
				}
				return nil, fmt.Errorf("settingmap references non-existent config key: %s", ktp.Key)
			}

			if ktp.Mode != nil {
				fileProjection.Mode = *ktp.Mode
			} else {
				fileProjection.Mode = *defaultMode
			}
			payload[ktp.Path] = fileProjection
		}
	}

	return payload, nil
}

func totalBytes(settingMap *v1.SettingMap) int {
	totalSize := 0
	for _, value := range settingMap.Data {
		totalSize += len(value)
	}
	for _, value := range settingMap.BinaryData {
		totalSize += len(value)
	}

	return totalSize
}

// settingMapVolumeUnmounter handles cleaning up settingMap volumes.
type settingMapVolumeUnmounter struct {
	*settingMapVolume
}

var _ volume.Unmounter = &settingMapVolumeUnmounter{}

func (c *settingMapVolumeUnmounter) TearDown() error {
	return c.TearDownAt(c.GetPath())
}

func (c *settingMapVolumeUnmounter) TearDownAt(dir string) error {
	return volume.UnmountViaEmptyDir(dir, c.plugin.host, c.volName, wrappedVolumeSpec(), c.assemblyUID)
}

func getVolumeSource(spec *volume.Spec) (*v1.SettingMapVolumeSource, bool) {
	var readOnly bool
	var volumeSource *v1.SettingMapVolumeSource

	if spec.Volume != nil && spec.Volume.SettingMap != nil {
		volumeSource = spec.Volume.SettingMap
		readOnly = spec.ReadOnly
	}

	return volumeSource, readOnly
}

/*Copyright (c) 2018 Rio Advancement Inc.*/

package nodelet

import (
	"bytes"
	b64 "encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/golang/glog"
	bucketv1 "gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	coreutil "gitlab.com/rioos/beedi/pkg/apis/utils/core"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/util/io"
	"gitlab.com/rioos/beedi/pkg/util/path"
	"gitlab.com/rioos/beedi/pkg/util/removeall"
	"gitlab.com/rioos/beedi/pkg/volume"
	volumetypes "gitlab.com/rioos/beedi/pkg/volume/util/types"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	utilerrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/errors"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
)

// ListVolumesForassembly returns a map of the mounted volumes for the given assembly.
// The key in the map is the OuterVolumeSpecName (i.e. assembly.Spec.Volumes[x].Name)
func (ntl *Nodelet) ListVolumesForAssembly(assemblyUID string) (map[string]volume.Volume, bool) {
	volumesToReturn := make(map[string]volume.Volume)
	assemblyVolumes := ntl.volumeManager.GetMountedVolumesForAssembly(
		volumetypes.UniqueAssemblyName(assemblyUID))
	for outerVolumeSpecName, volume := range assemblyVolumes {
		// TODO: volume.Mounter could be nil if volume object is recovered
		// from reconciler's sync state process. PR 33616 will fix this problem
		// to create Mounter object when recovering volume state.
		if volume.Mounter == nil {
			continue
		}
		volumesToReturn[outerVolumeSpecName] = volume.Mounter
	}

	return volumesToReturn, len(volumesToReturn) > 0
}

// assemblyVolumesExist checks with the volume manager and returns true any of the
// pods for the specified volume are mounted.
func (ntl *Nodelet) assemblyVolumesExist(assemblyUID string) bool {
	if mountedVolumes :=
		ntl.volumeManager.GetMountedVolumesForAssembly(
			volumetypes.UniqueAssemblyName(assemblyUID)); len(mountedVolumes) > 0 {
		return true
	}

	return false
}

// newVolumeMounterFromPlugins attempts to find a plugin by volume spec, assembly
// and volume options and then creates a Mounter.
// Returns a valid mounter or an error.
func (ntl *Nodelet) newVolumeMounterFromPlugins(spec *volume.Spec, assembly *v1.Assembly, opts volume.VolumeOptions) (volume.Mounter, error) {
	plugin, err := ntl.volumePluginMgr.FindPluginBySpec(spec)
	if err != nil {
		return nil, fmt.Errorf("Can't use volume plugins for %s: %v", spec.Name(), err)
	}
	physicalMounter, err := plugin.NewMounter(spec, assembly, opts)
	if err != nil {
		return nil, fmt.Errorf("Failed to instantiate mounter for volume: (%s) using plugin: (%s) with a root cause err: %v", spec.Name(), plugin.GetPluginName(), err)
	}
	glog.V(10).Infof("Using volume plugin (%q) to mount %s", plugin.GetPluginName(), spec.Name())
	return physicalMounter, nil
}

// cleanupOrphanedAssemblyDirs removes the volumes of assemblys that should not be
// running and that have no containers running.  Note that we roll up logs here since it runs in the main loop.
func (ntl *Nodelet) cleanupOrphanedAssemblyDirs(assemblys []*v1.Assembly, runningAssemblys []*rioruntime.Assembly) error {
	allsAssemblys := sets.NewString()
	for _, assembly := range assemblys {
		allsAssemblys.Insert(string(assembly.Id))
	}
	for _, assembly := range runningAssemblys {
		allsAssemblys.Insert(string(assembly.ID))
	}

	found, err := ntl.listAssemblysFromDisk()
	if err != nil {
		return err
	}

	orphanRemovalErrors := []error{}
	orphanVolumeErrors := []error{}

	for _, uid := range found {
		if allsAssemblys.Has(string(uid)) {
			continue
		}
		// If volumes have not been unmounted/detached, do not delete directory.
		// Doing so may result in corruption of data.
		if assemblyVolumesExist := ntl.assemblyVolumesExist(uid); assemblyVolumesExist {
			glog.V(3).Infof("Orphaned assembly %q found, but volumes are not cleaned up", uid)
			continue
		}
		// If there are still volume directories, do not delete directory
		volumePaths, err := ntl.getAssemblyVolumePathListFromDisk(uid)
		if err != nil {
			orphanVolumeErrors = append(orphanVolumeErrors, fmt.Errorf("Orphaned assembly (%s) found, but error [%v] occurred during reading volume dir from disk", uid, err))
			continue
		}
		if len(volumePaths) > 0 {
			orphanVolumeErrors = append(orphanVolumeErrors, fmt.Errorf("Orphaned assembly (%s) found, but volume paths are still present on disk.", uid))
			continue
		}
		glog.V(3).Infof("Orphaned assembly %q found, removing", uid)
		if err := removeall.RemoveAllOneFilesystem(ntl.mounter, ntl.getAssemblyDir(uid)); err != nil {
			glog.Errorf("Failed to remove orphaned assembly (%s) dir; err: %v", uid, err)
			orphanRemovalErrors = append(orphanRemovalErrors, err)
		}
	}

	logSpew := func(errs []error) {
		if len(errs) > 0 {
			glog.Errorf("%v : There were a total of %v errors similar to this.  Turn up verbosity to see them.", errs[0], len(errs))
			for _, err := range errs {
				glog.V(5).Infof("Orphan assembly: %v", err)
			}
		}
	}
	logSpew(orphanVolumeErrors)
	logSpew(orphanRemovalErrors)
	return utilerrors.NewAggregate(orphanRemovalErrors)
}

// ExecuteSettingsMapTemplate writes SettingMap template to actual configuration file
// Using StacksFactory input value, and writes content to path "$RIOOS_HOME/storages/local/<assemblyId>/settings/<file-name>"
func (nl *Nodelet) ExecuteSettingsMapTemplate(assemblyId string, smap *v1.SettingMap) (string, error) {
	var outPath string
	assembly, err := nl.aranClient.CoreV1().Assemblys().Get(assemblyId, metav1.GetOptions{})
	if err != nil {
		glog.Errorf("Failed to get assembly (%s) err: %v", assemblyId, err)
		return outPath, err
	}
	configTemplate := smap.Metadata[v1.RioOSTemplateSettingsMap]

	configTemplate, err := b64.StdEncoding.DecodeString(configTemplate)
	if err != nil {
		glog.Errorf("Failed to decode base64 to string: %v", err)
		return outPath, err
	}

	sf, err := coreutil.AssemblyToStacksTemplate(assembly, nl.aranClient)
	buff := new(bytes.Buffer)
	t, err := template.New(smap.Name).Parse(configTemplate)
	if err != nil {
		glog.Errorf("Failed to parse template: %v", err)
		return outPath, err
	}

	err = t.Execute(buff, sf)
	if err != nil {
		glog.Errorf("Failed to execute: %v", err)
		return outPath, err
	}
	var mountPath string
	assemblyPlan := assembly.GetPlan()
	for _, vol := range assemblyPlan.Volumes {
		if vol.VolumeSettingsMap.Uid == smap.Id {
			mountPath = vol.Mount.MountPath
		}
	}
	_, file := filepath.Split(mountPath)
	prefixpath := nl.settingsMapPrefixPath(assemblyId)
	outPath = filepath.Join(prefixpath, file)
	err = io.NewWriter().WriteFile(outPath, []byte(buff.String()), os.FileMode(644))
	if err != nil {
		glog.Errorf("Failed to write setting map: %v", err)
		return mountPath, err
	}

	return mountPath, err
}

// settingsMapPrefixPath returns settings map config file directory path
func (nl *Nodelet) settingsMapPrefixPath(referenceId string) string {
	return filepath.Join(path.GetRioHome(), "storages", "local", referenceId, "settings")
}

// WriteSettingsMapReferenceAsFile used to download a file from RioOS apiserver storage (OpenIO)
// and writes to default local host prefixpath
func (nl *Nodelet) WriteSettingsMapReferenceAsFile(referenceId string, smap *v1.SettingMap) (string, error) {
	prefixpath := nl.settingsMapPrefixPath(referenceId)
	outPath, err := nl.bucketManager.Download(bucketv1.DownloadOption{
		Account:    smap.Account,
		BucketName: smap.Metadata[v1.RioOSUserBucketName],
		FileName:   smap.Metadata[v1.RioOSBucketFileNameWithExt],
		LocalDir:   filepath.Join(prefixpath),
	})
	if err != nil {
		glog.Errorf("Failed to get bucket file err: %v", err)
	}
	return outPath, err
}

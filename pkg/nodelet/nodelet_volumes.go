/*Copyright (c) 2018 Rio Advancement Inc.*/

package nodelet

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	bucketv1 "gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/util/io"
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

//
func (nl *Nodelet) ExecuteSettingsMapTemplate(assemblyId string, smap *v1.SettingMap) (string, error) {
	var mountPath string

	configTemplate := smap.Metadata[v1.RioOSTemplateSettingsMap]
	assembly, err := nl.aranClient.CoreV1().Assemblys().Get(assemblyId, metav1.GetOptions{})
	if err != nil {
		glog.Errorf("Failed to get assembly (%s) err: %v", assembly.Name, err)
		return mountPath, err
	}
	af := assembly.Spec.AssemblyFactory
	asmList, err := nl.aranClient.CoreV1().StacksFactorys().Describe(af.ParentId())
	if err != nil {
		return mountPath, err
	}
	// assemblyPlan := assembly.GetPlan()
	//
	// for _, vol := range assemblyPlan.Volumes {
	// 	if vol.SettingMap.Id == smap.Id {
	// 		mountPath = vol.Mount.MountPath
	// 	}
	// }

	planfactory := assembly.GetPlanFactory()

	apps := make(map[string]apihelpers.Application, 0)
	// Form Application map by planfactory category
	for _, plan := range planfactory.Plans {
		asmNames := make([]string, 0)
		var replica *v1.AssemblyFactory
		// assembly names by planfactory name
		for _, asm := range asmList.Items {
			if plan.Name == asm.GetPlan().Name {
				asmNames = append(asmNames, asm.Name)
				replica = asm.Spec.AssemblyFactory
			}
		}

		ports := []apihelpers.Port{}
		for _, port := range plan.GetPorts() {
			ports = append(ports, apihelpers.Port{Scheme: string(port.Protocol), ContainerPort: port.ContainerPort})
		}
		apps[plan.Name] = apihelpers.Application{
			ReplicaName:          replica.Name,
			ContainerDomainNames: asmNames,
			Envs:                 plan.EnvMap(),
			Mounts:               plan.VolumeMountsMap(),
			Inputs:               replica.Metadata,
			Ports:                ports,
		}
	}

	sf := apihelpers.StacksTemplate{
		Applications: apps,
	}
	buff := new(bytes.Buffer)
	t, err := template.New(smap.Name).Parse(configTemplate)
	if err != nil {
		glog.Errorf("Failed to parse template: %v", err)
		return mountPath, err
	}

	err = t.Execute(buff, sf)
	if err != nil {
		glog.Errorf("Failed to execute: %v", err)
		return mountPath, err
	}

	err = io.NewWriter().WriteFile(mountPath, []byte(buff.String()), os.FileMode(644))
	if err != nil {
		glog.Errorf("Failed to write setting map: %v", err)
		return mountPath, err
	}

	return mountPath, err
}

func (nl *Nodelet) WriteSettingsMapReferenceAsFile(prefixpath string, smap *v1.SettingMap) (string, error) {

	outPath, err := nl.bucketManager.Download(bucketv1.DownloadOption{
		Account:    smap.Account,
		BucketName: smap.Metadata[v1.RioOSUserBucketName],
		FileName:   smap.Metadata[v1.RioOSBucketFileNameWithExt],
		LocalDir:   filepath.Join(prefixpath, "settings"),
	})
	if err != nil {
		glog.Errorf("Failed to get bucket file err: %v", err)
	}
	return outPath, err
}

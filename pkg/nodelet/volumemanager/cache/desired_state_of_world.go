/*
Copyright (c) 2018 Rio Advancement Inc.


you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

/*
Package cache implements data structures used by the nodelet volume manager to
keep track of attached volumes and the assemblys that mounted them.
*/
package cache

import (
	"fmt"
	"sync"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/volume"
	"gitlab.com/rioos/beedi/pkg/volume/util/operationexecutor"
	"gitlab.com/rioos/beedi/pkg/volume/util/types"
	"gitlab.com/rioos/beedi/pkg/volume/util/volumehelper"
)

// DesiredStateOfWorld defines a set of thread-safe operations for the nodelet
// volume manager's desired state of the world cache.
// This cache contains volumes->assemblys i.e. a set of all volumes that should be
// attached to this node and the assemblys that reference them and should mount the
// volume.
// Note: This is distinct from the DesiredStateOfWorld implemented by the
// attach/detach controller. They both keep track of different objects. This
// contains nodelet volume manager specific state.
type DesiredStateOfWorld interface {
	// AddassemblyToVolume adds the given assembly to the given volume in the cache
	// indicating the specified assembly should mount the specified volume.
	// A unique volumeName is generated from the volumeSpec and returned on
	// success.
	// If no volume plugin can support the given volumeSpec or more than one
	// plugin can support it, an error is returned.
	// If a volume with the name volumeName does not exist in the list of
	// volumes that should be attached to this node, the volume is implicitly
	// added.
	// If a assembly with the same unique name already exists under the specified
	// volume, this is a no-op.
	AddAssemblyToVolume(assemblyName types.UniqueAssemblyName, assembly *v1.Assembly, volumeSpec *volume.Spec, outerVolumeSpecName string, volumeGidValue string) (v1.UniqueVolumeName, error)

	// MarkVolumesReportedInUse sets the ReportedInUse value to true for the
	// reportedVolumes. For volumes not in the reportedVolumes list, the
	// ReportedInUse value is reset to false. The default ReportedInUse value
	// for a newly created volume is false.
	// When set to true this value indicates that the volume was successfully
	// added to the VolumesInUse field in the node's status. Mount operation needs
	// to check this value before issuing the operation.
	// If a volume in the reportedVolumes list does not exist in the list of
	// volumes that should be attached to this node, it is skipped without error.
	MarkVolumesReportedInUse(reportedVolumes []v1.UniqueVolumeName)

	// DeleteAssemblyFromVolume removes the given assembly from the given volume in the
	// cache indicating the specified assembly no longer requires the specified
	// volume.
	// If a assembly with the same unique name does not exist under the specified
	// volume, this is a no-op.
	// If a volume with the name volumeName does not exist in the list of
	// attached volumes, this is a no-op.
	// If after deleting the assembly, the specified volume contains no other child
	// Assemblys, the volume is also deleted.
	DeleteAssemblyFromVolume(assemblyName types.UniqueAssemblyName, volumeName v1.UniqueVolumeName)

	// VolumeExists returns true if the given volume exists in the list of
	// volumes that should be attached to this node.
	// If a assembly with the same unique name does not exist under the specified
	// volume, false is returned.
	VolumeExists(volumeName v1.UniqueVolumeName) bool

	// AssemblyExistsInVolume returns true if the given assembly exists in the list of
	// AssemblysToMount for the given volume in the cache.
	// If a assembly with the same unique name does not exist under the specified
	// volume, false is returned.
	// If a volume with the name volumeName does not exist in the list of
	// attached volumes, false is returned.
	AssemblyExistsInVolume(assemblyName types.UniqueAssemblyName, volumeName v1.UniqueVolumeName) bool

	// GetVolumesToMount generates and returns a list of volumes that should be
	// attached to this node and the Assemblys they should be mounted to based on the
	// current desired state of the world.
	GetVolumesToMount() []VolumeToMount

	// GetAssemblys generates and returns a map of Assemblys in which map is indexed
	// with assembly's unique name. This map can be used to determine which assembly is currently
	// in desired state of world.
	GetAssemblys() map[types.UniqueAssemblyName]bool
}

// VolumeToMount represents a volume that is attached to this node and needs to
// be mounted to AssemblyName.
type VolumeToMount struct {
	operationexecutor.VolumeToMount
}

// NewDesiredStateOfWorld returns a new instance of DesiredStateOfWorld.
func NewDesiredStateOfWorld(volumePluginMgr *volume.VolumePluginMgr) DesiredStateOfWorld {
	return &desiredStateOfWorld{
		volumesToMount:  make(map[v1.UniqueVolumeName]volumeToMount),
		volumePluginMgr: volumePluginMgr,
	}
}

type desiredStateOfWorld struct {
	// volumesToMount is a map containing the set of volumes that should be
	// attached to this node and mounted to the Assemblys referencing it. The key in
	// the map is the name of the volume and the value is a volume object
	// containing more information about the volume.
	volumesToMount map[v1.UniqueVolumeName]volumeToMount
	// volumePluginMgr is the volume plugin manager used to create volume
	// plugin objects.
	volumePluginMgr *volume.VolumePluginMgr

	sync.RWMutex
}

// The volume object represents a volume that should be attached to this node,
// and mounted to assemblysToMount.
type volumeToMount struct {
	// volumeName contains the unique identifier for this volume.
	volumeName v1.UniqueVolumeName

	// assemblysToMount is a map containing the set of assemblys that reference this
	// volume and should mount it once it is attached. The key in the map is
	// the name of the assembly and the value is a assembly object containing more
	// information about the assembly.
	assemblysToMount map[types.UniqueAssemblyName]assemblyToMount

	// pluginIsAttachable indicates that the plugin for this volume implements
	// the volume.Attacher interface
	pluginIsAttachable bool

	// volumeGidValue contains the value of the GID annotation, if present.
	volumeGidValue string

	// reportedInUse indicates that the volume was successfully added to the
	// VolumesInUse field in the node's status.
	reportedInUse bool
}

// The assembly object represents a assembly that references the underlying volume and
// should mount it once it is attached.
type assemblyToMount struct {
	// assemblyName contains the name of this assembly.
	assemblyName types.UniqueAssemblyName

	// Assembly to mount the volume to. Used to create NewMounter.
	assembly *v1.Assembly

	// volume spec containing the specification for this volume. Used to
	// generate the volume plugin object, and passed to plugin methods.
	// For non-PVC volumes this is the same as defined in the assembly object. For
	// PVC volumes it is from the dereferenced PV object.
	spec *volume.Spec

	// outerVolumeSpecName is the volume.Spec.Name() of the volume as referenced
	// directly in the assembly. If the volume was referenced through a persistent
	// volume claim, this contains the volume.Spec.Name() of the persistent
	// volume claim
	outerVolumeSpecName string
}

func (dsw *desiredStateOfWorld) AddAssemblyToVolume(
	assemblyName types.UniqueAssemblyName,
	assembly *v1.Assembly,
	volumeSpec *volume.Spec,
	outerVolumeSpecName string,
	volumeGidValue string) (v1.UniqueVolumeName, error) {
	dsw.Lock()
	defer dsw.Unlock()

	volumePlugin, err := dsw.volumePluginMgr.FindPluginBySpec(volumeSpec)
	if err != nil || volumePlugin == nil {
		return "", fmt.Errorf(
			"failed to get Plugin from volumeSpec for volume %q err=%v",
			volumeSpec.Name(),
			err)
	}

	var volumeName v1.UniqueVolumeName

	// The unique volume name used depends on whether the volume is attachable
	// or not.
	attachable := dsw.isAttachableVolume(volumeSpec)
	if attachable {
		// For attachable volumes, use the unique volume name as reported by
		// the plugin.
		volumeName, err =
			volumehelper.GetUniqueVolumeNameFromSpec(volumePlugin, volumeSpec)
		if err != nil {
			return "", fmt.Errorf(
				"failed to GetUniqueVolumeNameFromSpec for volumeSpec %q using volume plugin %q err=%v",
				volumeSpec.Name(),
				volumePlugin.GetPluginName(),
				err)
		}
	} else {
		// For non-attachable volumes, generate a unique name based on the assembly
		// namespace and name and the name of the volume within the assembly.
		volumeName = volumehelper.GetUniqueVolumeNameForNonAttachableVolume(assemblyName, volumePlugin, volumeSpec)
	}

	volumeObj, volumeExists := dsw.volumesToMount[volumeName]
	if !volumeExists {
		volumeObj = volumeToMount{
			volumeName:         volumeName,
			assemblysToMount:   make(map[types.UniqueAssemblyName]assemblyToMount),
			pluginIsAttachable: attachable,
			volumeGidValue:     volumeGidValue,
			reportedInUse:      false,
		}
		dsw.volumesToMount[volumeName] = volumeObj
	}

	// Create new assemblyToMount object. If it already exists, it is refreshed with
	// updated values (this is required for volumes that require remounting on
	// assembly update, like Downward API volumes).
	dsw.volumesToMount[volumeName].assemblysToMount[assemblyName] = assemblyToMount{
		assemblyName:        assemblyName,
		assembly:            assembly,
		spec:                volumeSpec,
		outerVolumeSpecName: outerVolumeSpecName,
	}

	return volumeName, nil
}

func (dsw *desiredStateOfWorld) MarkVolumesReportedInUse(
	reportedVolumes []v1.UniqueVolumeName) {
	dsw.Lock()
	defer dsw.Unlock()

	reportedVolumesMap := make(
		map[v1.UniqueVolumeName]bool, len(reportedVolumes) /* capacity */)

	for _, reportedVolume := range reportedVolumes {
		reportedVolumesMap[reportedVolume] = true
	}

	for volumeName, volumeObj := range dsw.volumesToMount {
		_, volumeReported := reportedVolumesMap[volumeName]
		volumeObj.reportedInUse = volumeReported
		dsw.volumesToMount[volumeName] = volumeObj
	}
}

func (dsw *desiredStateOfWorld) DeleteAssemblyFromVolume(
	assemblyName types.UniqueAssemblyName, volumeName v1.UniqueVolumeName) {
	dsw.Lock()
	defer dsw.Unlock()

	volumeObj, volumeExists := dsw.volumesToMount[volumeName]
	if !volumeExists {
		return
	}

	if _, assemblyExists := volumeObj.assemblysToMount[assemblyName]; !assemblyExists {
		return
	}

	// Delete assembly if it exists
	delete(dsw.volumesToMount[volumeName].assemblysToMount, assemblyName)

	if len(dsw.volumesToMount[volumeName].assemblysToMount) == 0 {
		// Delete volume if no child assemblys left
		delete(dsw.volumesToMount, volumeName)
	}
}

func (dsw *desiredStateOfWorld) VolumeExists(
	volumeName v1.UniqueVolumeName) bool {
	dsw.RLock()
	defer dsw.RUnlock()

	_, volumeExists := dsw.volumesToMount[volumeName]
	return volumeExists
}

func (dsw *desiredStateOfWorld) AssemblyExistsInVolume(
	assemblyName types.UniqueAssemblyName, volumeName v1.UniqueVolumeName) bool {
	dsw.RLock()
	defer dsw.RUnlock()

	volumeObj, volumeExists := dsw.volumesToMount[volumeName]
	if !volumeExists {
		return false
	}

	_, assemblyExists := volumeObj.assemblysToMount[assemblyName]
	return assemblyExists
}

func (dsw *desiredStateOfWorld) GetAssemblys() map[types.UniqueAssemblyName]bool {
	dsw.RLock()
	defer dsw.RUnlock()

	assemblyList := make(map[types.UniqueAssemblyName]bool)
	for _, volumeObj := range dsw.volumesToMount {
		for assemblyName := range volumeObj.assemblysToMount {
			if !assemblyList[assemblyName] {
				assemblyList[assemblyName] = true
			}
		}
	}
	return assemblyList
}

func (dsw *desiredStateOfWorld) GetVolumesToMount() []VolumeToMount {
	dsw.RLock()
	defer dsw.RUnlock()

	volumesToMount := make([]VolumeToMount, 0 /* len */, len(dsw.volumesToMount) /* cap */)
	for volumeName, volumeObj := range dsw.volumesToMount {
		for assemblyName, assemblyObj := range volumeObj.assemblysToMount {
			volumesToMount = append(
				volumesToMount,
				VolumeToMount{
					VolumeToMount: operationexecutor.VolumeToMount{
						VolumeName:          volumeName,
						AssemblyName:        assemblyName,
						Assembly:            assemblyObj.assembly,
						VolumeSpec:          assemblyObj.spec,
						PluginIsAttachable:  volumeObj.pluginIsAttachable,
						OuterVolumeSpecName: assemblyObj.outerVolumeSpecName,
						VolumeGidValue:      volumeObj.volumeGidValue,
						ReportedInUse:       volumeObj.reportedInUse}})
		}
	}
	return volumesToMount
}

func (dsw *desiredStateOfWorld) isAttachableVolume(volumeSpec *volume.Spec) bool {
	attachableVolumePlugin, _ :=
		dsw.volumePluginMgr.FindAttachablePluginBySpec(volumeSpec)
	if attachableVolumePlugin != nil {
		volumeAttacher, err := attachableVolumePlugin.NewAttacher()
		if err == nil && volumeAttacher != nil {
			return true
		}
	}

	return false
}

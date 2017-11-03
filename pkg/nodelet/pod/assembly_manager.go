/* Copyright (c) 2017 RioCorp Inc. */

package pod

import (
	// "sync"

	riovirt "gitlab.com/rioos/beedi/pkg/nodelet/machine/manager"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	// "gitlab.com/rioos/beedi/pkg/nodelet/secret"
	// "gitlab.com/rioos/beedi/pkg/nodelet/configmap"
)

// Set the internal assemblys based on the new assemblys.
func (pm *basicManager) SetAssemblys(newAssemblys []*v1.Assembly) {
	pm.lock.Lock()
	defer pm.lock.Unlock()

	pm.assemblyByUID = make(map[types.UID]*v1.Assembly)
	pm.assemblyByFullName = make(map[string]*v1.Assembly)
	pm.translationByUID = make(map[types.UID]types.UID)

	pm.updateAssemblysInternal(newAssemblys...)
}

func (pm *basicManager) AddAssembly(assembly *v1.Assembly) {
	pm.UpdateAssembly(assembly)
}

func (pm *basicManager) UpdateAssembly(assembly *v1.Assembly) {
	pm.lock.Lock()
	defer pm.lock.Unlock()
	pm.updateAssemblysInternal(assembly)
}

// updateAssemblysInternal replaces the given assemblys in the current state of the
// manager, updating the various indices.  The caller is assumed to hold the
// lock.
func (pm *basicManager) updateAssemblysInternal(assemblys ...*v1.Assembly) {
	for _, assembly := range assemblys {
		// if pm.secretManager != nil {
		// 	// TODO: Consider detecting only status update and in such case do
		// 	// not register assembly, as it doesn't really matter.
		// 	pm.secretManager.RegisterAssembly(assembly)
		// }
		// if pm.configMapManager != nil {
		// 	// TODO: Consider detecting only status update and in such case do
		// 	// not register assembly, as it doesn't really matter.
		// 	pm.configMapManager.RegisterAssembly(assembly)
		// }
		assemblyFullName := riovirt.GetAssemblyFullName(assembly)
		// if IsMirrorAssembly(assembly) {
		// 	pm.mirrorAssemblyByUID[assembly.UID] = assembly
		// 	pm.mirrorAssemblyByFullName[assemblyFullName] = assembly
		// 	if p, ok := pm.assemblyByFullName[assemblyFullName]; ok {
		// 		pm.translationByUID[assembly.UID] = p.UID
		// 	}
		// } else {
		pm.assemblyByUID[assembly.UID] = assembly
		pm.assemblyByFullName[assemblyFullName] = assembly
		// if mirror, ok := pm.mirrorAssemblyByFullName[assemblyFullName]; ok {
		// 	pm.translationByUID[mirror.UID] = assembly.UID
		// }
		//	}
	}
}

func (pm *basicManager) DeleteAssembly(assembly *v1.Assembly) {
	pm.lock.Lock()
	defer pm.lock.Unlock()
	// if pm.secretManager != nil {
	// 	pm.secretManager.UnregisterAssembly(assembly)
	// }
	// if pm.configMapManager != nil {
	// 	pm.configMapManager.UnregisterAssembly(assembly)
	// }
	assemblyFullName := riovirt.GetAssemblyFullName(assembly)
	// if IsMirrorAssembly(assembly) {
	// 	delete(pm.mirrorAssemblyByUID, assembly.UID)
	// 	delete(pm.mirrorAssemblyByFullName, assemblyFullName)
	// 	delete(pm.translationByUID, assembly.UID)
	// } else {
	delete(pm.assemblyByUID, assembly.UID)
	delete(pm.assemblyByFullName, assemblyFullName)
	//	}
}

func (pm *basicManager) GetAssemblys() []*v1.Assembly {
	pm.lock.RLock()
	defer pm.lock.RUnlock()
	return assemblysMapToAssemblys(pm.assemblyByUID)
}

func (pm *basicManager) GetAssemblyByUID(uid types.UID) (*v1.Assembly, bool) {
	pm.lock.RLock()
	defer pm.lock.RUnlock()
	assembly, ok := pm.assemblyByUID[uid]
	return assembly, ok
}

func (pm *basicManager) GetAssemblyByName(namespace, name string) (*v1.Assembly, bool) {
	assemblyFullName := riovirt.BuildAssemblyFullName(name, namespace)
	return pm.GetAssemblyByFullName(assemblyFullName)
}

func (pm *basicManager) GetAssemblyByFullName(assemblyFullName string) (*v1.Assembly, bool) {
	pm.lock.RLock()
	defer pm.lock.RUnlock()
	assembly, ok := pm.assemblyByFullName[assemblyFullName]
	return assembly, ok
}

// func (pm *basicManager) TranslateAssemblyUID(uid types.UID) types.UID {
// 	if uid == "" {
// 		return uid
// 	}
//
// 	pm.lock.RLock()
// 	defer pm.lock.RUnlock()
// 	if translated, ok := pm.translationByUID[uid]; ok {
// 		return translated
// 	}
// 	return uid
// }

// func (pm *basicManager) GetUIDTranslations() (assemblyToMirror, mirrorToAssembly map[types.UID]types.UID) {
// 	pm.lock.RLock()
// 	defer pm.lock.RUnlock()
//
// 	assemblyToMirror = make(map[types.UID]types.UID, len(pm.translationByUID))
// 	mirrorToAssembly = make(map[types.UID]types.UID, len(pm.translationByUID))
// 	// Insert empty translation mapping for all static assemblys.
// 	for uid, assembly := range pm.assemblyByUID {
// 		if !IsStaticAssembly(assembly) {
// 			continue
// 		}
// 		assemblyToMirror[uid] = ""
// 	}
// 	// Fill in translations. Notice that if there is no mirror assembly for a
// 	// static assembly, its uid will be translated into empty string "". This
// 	// is WAI, from the caller side we can know that the static assembly doesn't
// 	// have a corresponding mirror assembly instead of using static assembly uid directly.
// 	for k, v := range pm.translationByUID {
// 		mirrorToAssembly[k] = v
// 		assemblyToMirror[v] = k
// 	}
// 	return assemblyToMirror, mirrorToAssembly
// }

// func (pm *basicManager) getOrphanedMirrorAssemblyNames() []string {
// 	pm.lock.RLock()
// 	defer pm.lock.RUnlock()
// 	var assemblyFullNames []string
// 	for assemblyFullName := range pm.mirrorAssemblyByFullName {
// 		if _, ok := pm.assemblyByFullName[assemblyFullName]; !ok {
// 			assemblyFullNames = append(assemblyFullNames, assemblyFullName)
// 		}
// 	}
// 	return assemblyFullNames
// }
//
// func (pm *basicManager) DeleteOrphanedMirrorAssemblys() {
// 	assemblyFullNames := pm.getOrphanedMirrorAssemblyNames()
// 	for _, assemblyFullName := range assemblyFullNames {
// 		pm.MirrorClient.DeleteMirrorAssembly(assemblyFullName)
// 	}
// }
//
// func (pm *basicManager) IsMirrorAssemblyOf(mirrorAssembly, assembly *v1.Assembly) bool {
// 	// Check name and namespace first.
// 	if assembly.Name != mirrorAssembly.Name || assembly.Namespace != mirrorAssembly.Namespace {
// 		return false
// 	}
// 	hash, ok := getHashFromMirrorAssembly(mirrorAssembly)
// 	if !ok {
// 		return false
// 	}
// 	return hash == getAssemblyHash(assembly)
// }

func assemblysMapToAssemblys(UIDMap map[types.UID]*v1.Assembly) []*v1.Assembly {
	assemblys := make([]*v1.Assembly, 0, len(UIDMap))
	for _, assembly := range UIDMap {
		assemblys = append(assemblys, assembly)
	}
	return assemblys
}

// func (pm *basicManager) GetMirrorAssemblyByAssembly(assembly *v1.Assembly) (*v1.Assembly, bool) {
// 	pm.lock.RLock()
// 	defer pm.lock.RUnlock()
// 	mirrorAssembly, ok := pm.mirrorAssemblyByFullName[riovirt.GetAssemblyFullName(assembly)]
// 	return mirrorAssembly, ok
// }
//
// func (pm *basicManager) GetAssemblyByMirrorAssembly(mirrorAssembly *v1.Assembly) (*v1.Assembly, bool) {
// 	pm.lock.RLock()
// 	defer pm.lock.RUnlock()
// 	assembly, ok := pm.assemblyByFullName[riovirt.GetAssemblyFullName(mirrorAssembly)]
// 	return assembly, ok
// }

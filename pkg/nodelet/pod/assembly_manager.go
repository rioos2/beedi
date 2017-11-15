/* Copyright (c) 2017 RioCorp Inc. */

package pod

import (
	"sync"
	"fmt"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/secret"
	"gitlab.com/rioos/beedi/pkg/nodelet/configmap"
)

// Manager stores and manages access to assemblys, maintaining the mappings
// between static assemblys and mirror assemblys.
//
// The nodelet discovers assembly updates from 3 sources: file, http, and
// apiserver. Pods from non-apiserver sources are called static assemblys, and API
// server is not aware of the existence of static assemblys. In order to monitor
// the status of such assemblys, the nodelet creates a mirror assembly for each static
// assembly via the API server.
//
// A mirror assembly has the same assembly full name (name and namespace) as its static
// counterpart (albeit different metadata such as UID, etc). By leveraging the
// fact that the nodelet reports the assembly status using the assembly full name, the
// status of the mirror assembly always reflects the actual status of the static
// assembly. When a static assembly gets deleted, the associated orphaned mirror assembly
// will also be removed.
type Manager interface {

	// MirrorClient

	// GetAssemblys returns the regular assemblys bound to the nodelet and their spec.
	GetAssemblys() []*v1.Assembly
	// GetAssemblyByName returns the (non-mirror) assembly that matches full name, as well as
	// whether the assembly was found.
	GetAssemblyByFullName(assemblyFullName string) (*v1.Assembly, bool)
	// GetAssemblyByName provides the (non-mirror) assembly that matches namespace and
	// name, as well as whether the assembly was found.
	GetAssemblyByName(namespace, name string) (*v1.Assembly, bool)
	// GetAssemblyByUID provides the (non-mirror) assembly that matches assembly UID, as well as
	// whether the assembly is found.
	GetAssemblyByUID(types.UID) (*v1.Assembly, bool)
	// // GetAssemblyByMirrorAssembly returns the static assembly for the given mirror assembly and
	// // whether it was known to the assembly manger.
	// GetAssemblyByMirrorAssembly(*v1.Assembly) (*v1.Assembly, bool)
	// // GetMirrorAssemblyByAssembly returns the mirror assembly for the given static assembly and
	// // whether it was known to the assembly manager.
	// GetMirrorAssemblyByAssembly(*v1.Assembly) (*v1.Assembly, bool)
	// // GetAssemblysAndMirrorAssemblys returns the both regular and mirror assemblys.
	// GetAssemblysAndMirrorAssemblys() ([]*v1.Assembly, []*v1.Assembly)
	// SetAssemblys replaces the internal assemblys with the new assemblys.
	// It is currently only used for testing.
	SetAssemblys(assemblys []*v1.Assembly)
	// AddAssembly adds the given assembly to the manager.
	AddAssembly(assembly *v1.Assembly)
	// UpdateAssembly updates the given assembly in the manager.
	UpdateAssembly(assembly *v1.Assembly)
	// DeleteAssembly deletes the given assembly from the manager.  For mirror assemblys,
	// this means deleting the mappings related to mirror assemblys.  For non-
	// mirror assemblys, this means deleting from indexes for all non-mirror assemblys.
	DeleteAssembly(assembly *v1.Assembly)
	// // DeleteOrphanedMirrorAssemblys deletes all mirror assemblys which do not have
	// // associated static assemblys. This method sends deletion requests to the API
	// // server, but does NOT modify the internal assembly storage in basicManager.
	DeleteOrphanedMirrorAssemblys()
	// // TranslateAssemblyUID returns the actual UID of a assembly. If the UID belongs to
	// // a mirror assembly, returns the UID of its static assembly. Otherwise, returns the
	// // original UID.
	// //
	// // All public-facing functions should perform this translation for UIDs
	// // because user may provide a mirror assembly UID, which is not recognized by
	// // internal Nodelet functions.
	TranslateAssemblyUID(uid types.UID) types.UID
	// // GetUIDTranslations returns the mappings of static assembly UIDs to mirror assembly
	// // UIDs and mirror assembly UIDs to static assembly UIDs.
	GetUIDTranslations() (assemblyToMirror, mirrorToAssembly map[types.UID]types.UID)

}

// basicManager is a functional Manger.
//
// All fields in basicManager are read-only and are updated calling SetPods,
// AddPod, UpdatePod, or DeletePod.
type basicManager struct {
	// Protects all internal maps.
	lock sync.RWMutex

	// Mirror assembly UID to assembly UID map.
	translationByUID map[types.UID]types.UID

	// basicManager is keeping secretManager and configMapManager up-to-date.
	secretManager    secret.Manager
	configMapManager configmap.Manager

	// A mirror assembly client to create/delete mirror assemblys.
	// MirrorClient

	assemblyByFullName map[string]*v1.Assembly

	assemblyByUID map[types.UID]*v1.Assembly
}

// NewBasicAssemblyManager returns a functional Manager.
func NewBasicAssemblyManager(secretManager secret.Manager, configMapManager configmap.Manager) Manager {
	pm := &basicManager{}
	pm.secretManager = secretManager
	pm.configMapManager = configMapManager
	pm.SetAssemblys(nil)
	return pm
}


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
	fmt.Println("/////set assembly/////////")
	fmt.Printf("%#v \n", assemblys)
	fmt.Println("/////set assembly/////////")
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
		assemblyFullName := assembly.GetFullName()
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
	assemblyFullName := assembly.GetFullName()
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
	fmt.Println("-------> Assembly UID <---------- ")
	fmt.Println(pm.assemblyByUID)
	fmt.Println("-------> Assembly UID <---------- ")
	return assemblysMapToAssemblys(pm.assemblyByUID)
}

func (pm *basicManager) GetAssemblyByUID(uid types.UID) (*v1.Assembly, bool) {
	pm.lock.RLock()
	defer pm.lock.RUnlock()
	assembly, ok := pm.assemblyByUID[uid]
	return assembly, ok
}

func (pm *basicManager) GetAssemblyByName(namespace, name string) (*v1.Assembly, bool) {
	assemblyFullName := v1.BuildAssemblyFullName(name, namespace)
	return pm.GetAssemblyByFullName(assemblyFullName)
}

func (pm *basicManager) GetAssemblyByFullName(assemblyFullName string) (*v1.Assembly, bool) {
	pm.lock.RLock()
	defer pm.lock.RUnlock()
	assembly, ok := pm.assemblyByFullName[assemblyFullName]
	return assembly, ok
}

func (pm *basicManager) TranslateAssemblyUID(uid types.UID) types.UID {
	if uid == "" {
		return uid
	}

	pm.lock.RLock()
	defer pm.lock.RUnlock()
	if translated, ok := pm.translationByUID[uid]; ok {
		return translated
	}
	return uid
}

func (pm *basicManager) GetUIDTranslations() (assemblyToMirror, mirrorToAssembly map[types.UID]types.UID) {
	pm.lock.RLock()
	defer pm.lock.RUnlock()

	assemblyToMirror = make(map[types.UID]types.UID, len(pm.translationByUID))
	mirrorToAssembly = make(map[types.UID]types.UID, len(pm.translationByUID))
	// Insert empty translation mapping for all static assemblys.
	for uid, assembly := range pm.assemblyByUID {
		if !IsStaticAssembly(assembly) {
			continue
		}
		assemblyToMirror[uid] = ""
	}
	// Fill in translations. Notice that if there is no mirror assembly for a
	// static assembly, its uid will be translated into empty string "". This
	// is WAI, from the caller side we can know that the static assembly doesn't
	// have a corresponding mirror assembly instead of using static assembly uid directly.
	for k, v := range pm.translationByUID {
		mirrorToAssembly[k] = v
		assemblyToMirror[v] = k
	}
	return assemblyToMirror, mirrorToAssembly
}

func IsStaticAssembly(a *v1.Assembly) bool {
	return false
}

func (pm *basicManager) getOrphanedMirrorAssemblyNames() []string {
	pm.lock.RLock()
	defer pm.lock.RUnlock()
	var assemblyFullNames []string
	// for assemblyFullName := range pm.mirrorAssemblyByFullName {
	// 	if _, ok := pm.assemblyByFullName[assemblyFullName]; !ok {
	// 		assemblyFullNames = append(assemblyFullNames, assemblyFullName)
	// 	}
	// }
	return assemblyFullNames
}

func (pm *basicManager) DeleteOrphanedMirrorAssemblys() {
	// assemblyFullNames := pm.getOrphanedMirrorAssemblyNames()
	// for _, assemblyFullName := range assemblyFullNames {
	// 	pm.MirrorClient.DeleteMirrorAssembly(assemblyFullName)
	// }
}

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
		fmt.Println("*************assembly**************")
		fmt.Printf("%#v \n", assembly)
		fmt.Println("*************assembly**************")
		assemblys = append(assemblys, assembly)
	}
	fmt.Printf(" ----> %#v <---- \n", assemblys)
	return assemblys
}

// func (pm *basicManager) GetMirrorAssemblyByAssembly(assembly *v1.Assembly) (*v1.Assembly, bool) {
// 	pm.lock.RLock()
// 	defer pm.lock.RUnlock()
// 	mirrorAssembly, ok := pm.mirrorAssemblyByFullName[assembly.GetFullName()]
// 	return mirrorAssembly, ok
// }
//
// func (pm *basicManager) GetAssemblyByMirrorAssembly(mirrorAssembly *v1.Assembly) (*v1.Assembly, bool) {
// 	pm.lock.RLock()
// 	defer pm.lock.RUnlock()
// 	assembly, ok := pm.assemblyByFullName[mirrorAssembly.GetFullName()]
// 	return assembly, ok
// }

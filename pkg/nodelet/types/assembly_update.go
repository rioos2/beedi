// Copyright (c) 2017 RioCorp Inc.

package types

import (
	"fmt"

	rioapi "gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ConfigSourceAnnotationKey     = "rioos.io/config.source"
	ConfigMirrorAnnotationKey     = v1.MirrorPodAnnotationKey
	ConfigFirstSeenAnnotationKey  = "rioos.io/config.seen"
	ConfigHashAnnotationKey       = "rioos.io/config.hash"
	CriticalPodAnnotationKey      = "scheduler.alpha.rioos.io/critical-pod"
	CriticalAssemblyAnnotationKey = "scheduler.alpha.rioos.io/critical-assembly"
)

// AssemblyOperation defines what changes will be made on a assembly configuration.
type AssemblyOperation int

const (
	// This is the current assembly configuration
	SET AssemblyOperation = iota
	// Assemblys with the given ids are new to this source
	ADD
	// Assemblys with the given ids are gracefully deleted from this source
	DELETE
	// Assemblys with the given ids have been removed from this source
	REMOVE
	// Assemblys with the given ids have been updated in this source
	UPDATE
	// Assemblys with the given ids have unexpected status in this source,
	// nodelet should reconcile status with this source
	RECONCILE

	// These constants identify the sources of assemblys
	// Updates from a file
	FileSource = "file"
	// Updates from querying a web page
	HTTPSource = "http"
	// Updates from Rioos API Server
	ApiserverSource = "api"
	// Updates from all sources
	AllSource = "*"

	NamespaceDefault = metav1.NamespaceDefault
)

// AssemblyUpdate defines an operation sent on the channel. You can add or remove single services by
// sending an array of size one and Op == ADD|REMOVE (with REMOVE, only the ID is required).
// For setting the state of the system to a given state for this source configuration, set
// Assemblys as desired and Op to SET, which will reset the system state to that specified in this
// operation for this source channel. To remove all assemblys, set Assemblys to empty object and Op to SET.
//
// Additionally, Assemblys should never be nil - it should always point to an empty slice. While
// functionally similar, this helps our unit tests properly check that the correct AssemblyUpdates
// are generated.
type AssemblyUpdate struct {
	Assemblys []*v1.Assembly
	Op        AssemblyOperation
	Source    string
}

// Gets all validated sources from the specified sources.
func GetValidatedSources(sources []string) ([]string, error) {
	validated := make([]string, 0, len(sources))
	for _, source := range sources {
		switch source {
		case AllSource:
			return []string{FileSource, HTTPSource, ApiserverSource}, nil
		case FileSource, HTTPSource, ApiserverSource:
			validated = append(validated, source)
			break
		case "":
			break
		default:
			return []string{}, fmt.Errorf("unknown assembly source %q", source)
		}
	}
	return validated, nil
}

// // GetAssemblySource returns the source of the assembly based on the annotation.
// func GetAssemblySource(assembly *v1.Assembly) (string, error) {
// 	if assembly.Annotations != nil {
// 		if source, ok := assembly.Annotations[ConfigSourceAnnotationKey]; ok {
// 			return source, nil
// 		}
// 	}
// 	return "", fmt.Errorf("cannot get source of assembly %q", assembly.UID)
// }

// SyncAssemblyType classifies assembly updates, eg: create, update.
type SyncAssemblyType int

const (
	// SyncAssemblySync is when the assembly is synced to ensure desired state
	SyncAssemblySync SyncAssemblyType = iota
	// SyncAssemblyUpdate is when the assembly is updated from source
	SyncAssemblyUpdate
	// SyncAssemblyCreate is when the assembly is created from source
	SyncAssemblyCreate
	// SyncAssemblyKill is when the assembly is killed based on a trigger internal to the nodelet for eviction.
	// If a SyncAssemblyKill request is made to assembly workers, the request is never dropped, and will always be processed.
	SyncAssemblyKill
)

func (sp SyncAssemblyType) String() string {
	switch sp {
	case SyncAssemblyCreate:
		return "create"
	case SyncAssemblyUpdate:
		return "update"
	case SyncAssemblySync:
		return "sync"
	case SyncAssemblyKill:
		return "kill"
	default:
		return "unknown"
	}
}

// IsCriticalAssembly returns true if the assembly bears the critical assembly annotation
// key. Both the rescheduler and the nodelet use this key to make admission
// and scheduling decisions.
func IsCriticalAssembly(assembly *v1.Assembly) bool {
	// Critical assemblys are restricted to "rioos-system" namespace as of now.
	if assembly.Namespace != rioapi.NamespaceSystem {
		return false
	}
	val, ok := assembly.Annotations[CriticalAssemblyAnnotationKey]
	if ok && val == "" {
		return true
	}
	return false
}

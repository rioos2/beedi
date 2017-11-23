/* Copyright (c) 2017 RioCorp Inc. */

package types

import (
	"fmt"
	rioapi "gitlab.com/rioos/beedi/pkg/api"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

const (
	ConfigHashAnnotationKey  = ""
	CriticalJobAnnotationKey = "scheduler.alpha.rioos.io/critical-job"
)

// JobGroup defines what changes will be made on a job configuration.
type JobGroup int

const (
	// This is the current job configuration
	SET JobGroup = iota

	// These constants identify the sources of jobs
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

// JobUpdate defines an operation sent on the channel. You can add or remove single services by
// sending an array of size one and Op == ADD|REMOVE (with REMOVE, only the ID is required).
// For setting the state of the system to a given state for this source configuration, set
// Jobs as desired and Op to SET, which will reset the system state to that specified in this
// operation for this source channel. To remove all jobs, set Jobs to empty object and Op to SET.
//
// Additionally, Jobs should never be nil - it should always point to an empty slice. While
// functionally similar, this helps our unit tests properly check that the correct JobUpdates
// are generated.
type JobUpdate struct {
	Jobs   []*v1.Job
	Op     v1.JobGroupType
	Source string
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
			return []string{}, fmt.Errorf("unknown job source %q", source)
		}
	}
	return validated, nil
}

// IsCriticalJob returns true if the job bears the critical job annotation
// key. Both the rescheduler and the nodelet use this key to make admission
// and scheduling decisions.
func IsCriticalJob(job *v1.Job) bool {
	// Critical jobs are restricted to "rioos-system" namespace as of now.
	if job.Namespace != rioapi.NamespaceSystem {
		return false
	}
	val, ok := job.Annotations[CriticalJobAnnotationKey]
	if ok && val == "" {
		return true
	}
	return false
}

func IsCriticalAssembly(assembly *corev1.Assembly) bool {
	// Critical jobs are restricted to "rioos-system" namespace as of now.
	if assembly.Namespace != rioapi.NamespaceSystem {
		return false
	}
	val, ok := assembly.Annotations[CriticalJobAnnotationKey]
	if ok && val == "" {
		return true
	}
	return false
}

// SyncAssemblyType classifies pod updates, eg: create, update.
type SyncAssemblyType int

const (
	// SyncAssemblySync is when the pod is synced to ensure desired state
	SyncAssemblySync SyncAssemblyType = iota
	// SyncAssemblyUpdate is when the pod is updated from source
	SyncAssemblyUpdate
	// SyncAssemblyCreate is when the pod is created from source
	SyncAssemblyCreate
	// SyncAssemblyKill is when the pod is killed based on a trigger internal to the kubelet for eviction.
	// If a SyncAssemblyKill request is made to pod workers, the request is never dropped, and will always be processed.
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

// GetPodSource returns the source of the pod based on the annotation.
func GetPodSource(pod *corev1.Pod) (string, error) {
	// if pod.Annotations != nil {
	// 	if source, ok := pod.Annotations[ConfigSourceAnnotationKey]; ok {
	// 		return source, nil
	// 	}
	// }
	return "", fmt.Errorf("cannot get source of pod %q", pod.UID)
}

type SyncPodType int

func (sp SyncPodType) String() string {
	return "unknown"
}

// IsCriticalPod returns true if the pod bears the critical pod annotation
// key. Both the rescheduler and the kubelet use this key to make admission
// and scheduling decisions.
func IsCriticalPod(pod *corev1.Pod) bool {
	// // Critical pods are restricted to "kube-system" namespace as of now.
	// if pod.Namespace != kubeapi.NamespaceSystem {
	// 	return false
	// }
	// val, ok := pod.Annotations[CriticalPodAnnotationKey]
	// if ok && val == "" {
	// 	return true
	// }
	return false
}

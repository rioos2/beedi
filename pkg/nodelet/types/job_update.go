/* Copyright (c) 2017 RioCorp Inc. */

package jobs

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/api"
	rioapi "gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/job/v1"
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/pkg/util/config"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/validation/field"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

const (
	CriticalJobAnnotationKey     = "scheduler.alpha.rioos.io/critical-job"
)

// JobGroup defines what changes will be made on a job configuration.
type JobGroup int

const (
	// This is the current job configuration
	SET JobGroup = iota
	ASSEMBLY
	SERVICE
	VOLUME
	SNAPSHOT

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
	Jobs    []*v1.Job
	Op     JobGroup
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

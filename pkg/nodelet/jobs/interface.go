/* Copyright (c) 2018 Rio Advancement Inc. */

package jobs

import (
	nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"
)

// Additionally, Assemblys should never be nil - it should always point to an empty slice. While
// functionally similar, this helps our unit tests properly check that the correct AssemblyUpdates
// are generated.

type JobInterface interface {
	Run(stopCh <-chan struct{}, nodeID, nodeIP string)
	SyncJobs(job nodetypes.JobUpdate)
	ReSyncJobs(job nodetypes.JobUpdate) error
}

/* Copyright (c) 2017 RioCorp Inc. */

package jobs


import (
  nodetypes "gitlab.com/rioos/beedi/pkg/nodelet/types"

)
// Additionally, Assemblys should never be nil - it should always point to an empty slice. While
// functionally similar, this helps our unit tests properly check that the correct AssemblyUpdates
// are generated.



type JobInterface interface {
   Run(stopCh <-chan struct{}, nodeID string)
   SyncJob()
   SetJob(job *nodetypes.JobUpdate)
}

/* Copyright (c) 2017 RioCorp Inc. */

package jobs


// Additionally, Assemblys should never be nil - it should always point to an empty slice. While
// functionally similar, this helps our unit tests properly check that the correct AssemblyUpdates
// are generated.



type JobInterface interface {
   Run(stopCh <-chan struct{})
   SyncJob(jobs <-chan JobUpdate)
   SetJob(job *JobUpdate)
}

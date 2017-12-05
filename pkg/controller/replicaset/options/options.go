/*
 Copyright (c) 2017 RioCorp Inc.
*/

package options

import (
	"github.com/spf13/pflag"
)

type ReplicasetControllerOptions struct {
	ConcurrentRSSyncs int
}

func NewReplicasetControllerOptions() ReplicasetControllerOptions {
	return ReplicasetControllerOptions{
		ConcurrentRSSyncs: 5,
	}
}

func (o *ReplicasetControllerOptions) AddFlags(fs *pflag.FlagSet) {
	fs.IntVar(&o.ConcurrentRSSyncs, "concurrent-replicaset-syncs", o.ConcurrentRSSyncs, "The number of replicasets that are allowed to sync concurrently. Larger number = more reponsive replica management, but more CPU (and network) load")
}

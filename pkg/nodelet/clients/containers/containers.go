// Copyright (c) 2017 RioCorp Inc.

package containers

type Containers interface {
	Create() error	
	Delete() error
	ForceDelete() error
	Start() error
	Stop() error
	Reboot() error
	ForceReboot() error
	TakeBackup() error
	DeleteBackup() error
	TakeSnapshot() error
	DeleteSnapshot() error
	Revert() error
}

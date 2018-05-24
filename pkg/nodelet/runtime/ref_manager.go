/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package runtime

import (
	"sync"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
)

// RefManager manages the references for the containers.
// The references are used for reporting events such as creation,
// failure, etc. This manager is thread-safe, no locks are necessary
// for the caller.
type RefManager struct {
	sync.RWMutex
	instanceIDToRef map[InstanceID]*v1.ObjectReference
}

// NewRefManager creates and returns a container reference manager
// with empty contents.
func NewRefManager() *RefManager {
	return &RefManager{instanceIDToRef: make(map[InstanceID]*v1.ObjectReference)}
}

// SetRef stores a reference to a pod's container, associating it with the given container ID.
// TODO: move this to client-go v1.ObjectReference
func (c *RefManager) SetRef(id InstanceID, ref *v1.ObjectReference) {
	c.Lock()
	defer c.Unlock()
	c.instanceIDToRef[id] = ref
}

// ClearRef forgets the given container id and its associated container reference.
func (c *RefManager) ClearRef(id InstanceID) {
	c.Lock()
	defer c.Unlock()
	delete(c.instanceIDToRef, id)
}

// GetRef returns the container reference of the given ID, or (nil, false) if none is stored.
// TODO: move this to client-go v1.ObjectReference
func (c *RefManager) GetRef(id InstanceID) (ref *v1.ObjectReference, ok bool) {
	c.RLock()
	defer c.RUnlock()
	ref, ok = c.instanceIDToRef[id]
	return ref, ok
}

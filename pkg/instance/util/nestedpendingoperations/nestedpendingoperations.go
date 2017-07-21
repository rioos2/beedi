/*
Copyright 2016 The Kubernetes Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

/*
Package nestedpendingoperations is a modified implementation of
pkg/util/goroutinemap. It implements a data structure for managing go routines
by instance/pod name. It prevents the creation of new go routines if an existing
go routine for the instance already exists. It also allows multiple operations to
execute in parallel for the same instance as long as they are operating on
different pods.
*/
package nestedpendingoperations

import (
	"fmt"
	"sync"

	"github.com/golang/glog"
	"k8s.io/api/core/v1"
	k8sRuntime "k8s.io/apimachinery/pkg/util/runtime"
	"gitlab.com/rioos/beedi/pkg/util/goroutinemap/exponentialbackoff"
	"gitlab.com/rioos/beedi/pkg/instance/util/types"
)

const (
	// EmptyUniqueAssemblyName is a UniqueAssemblyName for empty string.
	EmptyUniqueAssemblyName types.UniqueAssemblyName = types.UniqueAssemblyName("")

	// EmptyUniqueInstanceName is a UniqueInstanceName for empty string
	EmptyUniqueInstanceName v1.UniqueInstanceName = v1.UniqueInstanceName("")
)

// NestedPendingOperations defines the supported set of operations.
type NestedPendingOperations interface {
	// Run adds the concatenation of instanceName and assemblyName to the list of
	// running operations and spawns a new go routine to execute operationFunc.
	// If an operation with the same instanceName and same or empty assemblyName
	// exists, an AlreadyExists or ExponentialBackoff error is returned.
	// This enables multiple operations to execute in parallel for the same
	// instanceName as long as they have different assemblyName.
	// Once the operation is complete, the go routine is terminated and the
	// concatenation of instanceName and assemblyName is removed from the list of
	// executing operations allowing a new operation to be started with the
	// instanceName without error.
	Run(instanceName v1.UniqueInstanceName, assemblyName types.UniqueAssemblyName, operationFunc func() error) error

	// Wait blocks until all operations are completed. This is typically
	// necessary during tests - the test should wait until all operations finish
	// and evaluate results after that.
	Wait()

	// IsOperationPending returns true if an operation for the given instanceName and assemblyName is pending,
	// otherwise it returns false
	IsOperationPending(instanceName v1.UniqueInstanceName, assemblyName types.UniqueAssemblyName) bool
}

// NewNestedPendingOperations returns a new instance of NestedPendingOperations.
func NewNestedPendingOperations(exponentialBackOffOnError bool) NestedPendingOperations {
	g := &nestedPendingOperations{
		operations:                []operation{},
		exponentialBackOffOnError: exponentialBackOffOnError,
	}
	g.cond = sync.NewCond(&g.lock)
	return g
}

type nestedPendingOperations struct {
	operations                []operation
	exponentialBackOffOnError bool
	cond                      *sync.Cond
	lock                      sync.RWMutex
}

type operation struct {
	instanceName       v1.UniqueInstanceName
	assemblyName          types.UniqueAssemblyName
	operationPending bool
	expBackoff       exponentialbackoff.ExponentialBackoff
}

func (grm *nestedPendingOperations) Run(
	instanceName v1.UniqueInstanceName,
	assemblyName types.UniqueAssemblyName,
	operationFunc func() error) error {
	grm.lock.Lock()
	defer grm.lock.Unlock()
	opExists, previousOpIndex := grm.isOperationExists(instanceName, assemblyName)
	if opExists {
		previousOp := grm.operations[previousOpIndex]
		// Operation already exists
		if previousOp.operationPending {
			// Operation is pending
			operationName := getOperationName(instanceName, assemblyName)
			return NewAlreadyExistsError(operationName)
		}

		operationName := getOperationName(instanceName, assemblyName)
		if err := previousOp.expBackoff.SafeToRetry(operationName); err != nil {
			return err
		}

		// Update existing operation to mark as pending.
		grm.operations[previousOpIndex].operationPending = true
		grm.operations[previousOpIndex].instanceName = instanceName
		grm.operations[previousOpIndex].assemblyName = assemblyName
	} else {
		// Create a new operation
		grm.operations = append(grm.operations,
			operation{
				operationPending: true,
				instanceName:       instanceName,
				assemblyName:     assemblyName,
				expBackoff:       exponentialbackoff.ExponentialBackoff{},
			})
	}

	go func() (err error) {
		// Handle unhandled panics (very unlikely)
		defer k8sRuntime.HandleCrash()
		// Handle completion of and error, if any, from operationFunc()
		defer grm.operationComplete(instanceName, assemblyName, &err)
		// Handle panic, if any, from operationFunc()
		defer k8sRuntime.RecoverFromPanic(&err)
		return operationFunc()
	}()

	return nil
}

func (grm *nestedPendingOperations) IsOperationPending(
	instanceName v1.UniqueInstanceName,
	assemblyName types.UniqueAssemblyName) bool {

	grm.lock.RLock()
	defer grm.lock.RUnlock()

	exist, previousOpIndex := grm.isOperationExists(instanceName, assemblyName)
	if exist && grm.operations[previousOpIndex].operationPending {
		return true
	}
	return false
}

// This is an internal function and caller should acquire and release the lock
func (grm *nestedPendingOperations) isOperationExists(
	instanceName v1.UniqueInstanceName,
	assemblyName types.UniqueAssemblyName) (bool, int) {

	// If instanceName is empty, operation can be executed concurrently
	if instanceName == EmptyUniqueInstanceName {
		return false, -1
	}

	for previousOpIndex, previousOp := range grm.operations {
		if previousOp.instanceName != instanceName {
			// No match, keep searching
			continue
		}

		if previousOp.assemblyName != EmptyUniqueAssemblyName &&
			assemblyName != EmptyUniqueAssemblyName &&
			previousOp.assemblyName != assemblyName {
			// No match, keep searching
			continue
		}

		// Match
		return true, previousOpIndex
	}
	return false, -1
}

func (grm *nestedPendingOperations) getOperation(
	instanceName v1.UniqueInstanceName,
	assemblyName types.UniqueAssemblyName) (uint, error) {
	// Assumes lock has been acquired by caller.

	for i, op := range grm.operations {
		if op.instanceName == instanceName &&
			op.assemblyName == assemblyName {
			return uint(i), nil
		}
	}

	logOperationName := getOperationName(instanceName, assemblyName)
	return 0, fmt.Errorf("Operation %q not found", logOperationName)
}

func (grm *nestedPendingOperations) deleteOperation(
	// Assumes lock has been acquired by caller.
	instanceName v1.UniqueInstanceName,
	assemblyName types.UniqueAssemblyName) {

	opIndex := -1
	for i, op := range grm.operations {
		if op.instanceName == instanceName &&
			op.assemblyName == assemblyName {
			opIndex = i
			break
		}
	}

	// Delete index without preserving order
	grm.operations[opIndex] = grm.operations[len(grm.operations)-1]
	grm.operations = grm.operations[:len(grm.operations)-1]
}

func (grm *nestedPendingOperations) operationComplete(
	instanceName v1.UniqueInstanceName, assemblyName types.UniqueAssemblyName, err *error) {
	// Defer operations are executed in Last-In is First-Out order. In this case
	// the lock is acquired first when operationCompletes begins, and is
	// released when the method finishes, after the lock is released cond is
	// signaled to wake waiting goroutine.
	defer grm.cond.Signal()
	grm.lock.Lock()
	defer grm.lock.Unlock()

	if *err == nil || !grm.exponentialBackOffOnError {
		// Operation completed without error, or exponentialBackOffOnError disabled
		grm.deleteOperation(instanceName, assemblyName)
		if *err != nil {
			// Log error
			logOperationName := getOperationName(instanceName, assemblyName)
			glog.Errorf("operation %s failed with: %v",
				logOperationName,
				*err)
		}
		return
	}

	// Operation completed with error and exponentialBackOffOnError Enabled
	existingOpIndex, getOpErr := grm.getOperation(instanceName, assemblyName)
	if getOpErr != nil {
		// Failed to find existing operation
		logOperationName := getOperationName(instanceName, assemblyName)
		glog.Errorf("Operation %s completed. error: %v. exponentialBackOffOnError is enabled, but failed to get operation to update.",
			logOperationName,
			*err)
		return
	}

	grm.operations[existingOpIndex].expBackoff.Update(err)
	grm.operations[existingOpIndex].operationPending = false

	// Log error
	operationName :=
		getOperationName(instanceName, assemblyName)
	glog.Errorf("%v", grm.operations[existingOpIndex].expBackoff.
		GenerateNoRetriesPermittedMsg(operationName))
}

func (grm *nestedPendingOperations) Wait() {
	grm.lock.Lock()
	defer grm.lock.Unlock()

	for len(grm.operations) > 0 {
		grm.cond.Wait()
	}
}

func getOperationName(
	instanceName v1.UniqueInstanceName, assemblyName types.UniqueAssemblyName) string {
	assemblyNameStr := ""
	if assemblyName != EmptyUniqueAssemblyName {
		assemblyNameStr = fmt.Sprintf(" (%q)", assemblyName)
	}

	return fmt.Sprintf("%q%s",
		instanceName,
		assemblyNameStr)
}

// NewAlreadyExistsError returns a new instance of AlreadyExists error.
func NewAlreadyExistsError(operationName string) error {
	return alreadyExistsError{operationName}
}

// IsAlreadyExists returns true if an error returned from
// NestedPendingOperations indicates a new operation can not be started because
// an operation with the same operation name is already executing.
func IsAlreadyExists(err error) bool {
	switch err.(type) {
	case alreadyExistsError:
		return true
	default:
		return false
	}
}

// alreadyExistsError is the error returned by NestedPendingOperations when a
// new operation can not be started because an operation with the same operation
// name is already executing.
type alreadyExistsError struct {
	operationName string
}

var _ error = alreadyExistsError{}

func (err alreadyExistsError) Error() string {
	return fmt.Sprintf(
		"Failed to create operation with name %q. An operation with that name is already executing.",
		err.operationName)
}

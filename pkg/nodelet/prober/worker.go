/* Copyright (c) 2018 Rio Advancement Inc. */

package prober

import (
	"math/rand"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	riocontainer "gitlab.com/rioos/beedi/pkg/nodelet/kuberuntime"
	"gitlab.com/rioos/beedi/pkg/nodelet/prober/results"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/runtime"
)

const (
	PeriodSeconds       = 5
	TimeoutSeconds      = 5
	InitialDelaySeconds = 10
)

// worker handles the periodic probing of its assigned container. Each worker has a go-routine
// associated with it which runs the probe loop until the container permanently terminates, or the
// stop channel is closed. The worker uses the probe Manager's statusManager to get up-to-date
// container IDs.
type worker struct {
	// Channel for stopping the probe.
	stopCh chan struct{}

	// The pod containing this probe (read-only)
	assembly *v1.Assembly

	// Describes the probe configuration (read-only)
	spec *v1.Probe

	// The type of the worker.
	probeType probeType

	// The probe value during the initial delay.
	initialValue results.Result

	// Where to store this workers results.
	resultsManager results.Manager
	probeManager   *manager

	// The last known container ID for this worker.
	instanceID riocontainer.InstanceID
	// The last probe result for this worker.
	lastResult results.Result
	// How many times in a row the probe has returned the same result.
	resultRun int

	// If set, skip probing.
	onHold bool
}

// Creates and starts a new probe worker.
func newWorker(
	m *manager,
	probeType probeType,
	assembly *v1.Assembly) *worker {
	port := assembly.GetPlanFactory()
	w := &worker{
		stopCh:       make(chan struct{}, 1), // Buffer so stop() can be non-blocking.
		assembly:     assembly,
		probeType:    probeType,
		probeManager: m,
	}

	switch probeType {
	case readiness:
		w.spec = port.Lifecycle.ReadinessProbe
		w.resultsManager = m.readinessManager
		w.initialValue = results.Failure
	}

	return w
}

// run periodically probes the container.
func (w *worker) run() {
	// TODO: Rio/OS PeriodSeconds is not enabled in v1.Probe. Now we used static value
	probeTickerPeriod := time.Duration(PeriodSeconds) * time.Second
	probeTicker := time.NewTicker(probeTickerPeriod)

	defer func() {
		// Clean up.
		probeTicker.Stop()
		if !w.instanceID.IsEmpty() {
			w.resultsManager.Remove(w.instanceID)
		}

		w.probeManager.removeWorker(w.assembly.Id, w.assembly.Name, w.probeType)
	}()

	// If nodelet restarted the probes could be started in rapid succession.
	// Let the worker wait for a random portion of tickerPeriod before probing.
	time.Sleep(time.Duration(rand.Float64() * float64(probeTickerPeriod)))

probeLoop:
	for w.doProbe() {
		// Wait for next probe tick.
		select {
		case <-w.stopCh:
			break probeLoop
		case <-probeTicker.C:
			// continue
		}
	}
}

// stop stops the probe worker. The worker handles cleanup and removes itself from its manager.
// It is safe to call stop multiple times.
func (w *worker) stop() {
	select {
	case w.stopCh <- struct{}{}:
	default: // Non-blocking.
	}
}

// doProbe probes the container once and records the result.
// Returns whether the worker should continue.
func (w *worker) doProbe() (keepGoing bool) {
	defer func() { recover() }() // Actually eat panics (HandleCrash takes care of logging)
	defer runtime.HandleCrash(func(_ interface{}) { keepGoing = true })

	// status, ok := w.probeManager.statusManager.GetAssemblyStatus(w.pod.UID)
	// if !ok {
	// 	// Either the pod has not been created yet, or it was already deleted.
	// 	glog.V(3).Infof("No status for pod: %v", format.Assembly(w.pod))
	// 	return true
	// }
	status := v1.AssemblyStatus{}
	af := w.assembly.GetFactory()
	// Worker should terminate if pod is terminated.
	if status.Phase == v1.AssemblyFailed || status.Phase == v1.AssemblyRunning {
		glog.V(3).Infof("Assembly %v %v, exiting probe worker",
			format.Assembly(w.assembly), status.Phase)
		return false
	}
	instanceID := w.assembly.Metadata[v1.RioosInstanceID]
	if len(instanceID) == 0 {
		// Either the container has not been created yet, or it was deleted.
		glog.V(3).Infof("Probe target container not found: %v - %v",
			format.Assembly(w.assembly), w.assembly.Name)
		return true // Wait for more information.
	}

	if w.instanceID.String() != instanceID {
		if !w.instanceID.IsEmpty() {
			w.resultsManager.Remove(w.instanceID)
		}
		w.instanceID = riocontainer.ParseContainerID(instanceID)
		w.resultsManager.Set(w.instanceID, w.initialValue, w.assembly)
		// We've got a new container; resume probing.
		w.onHold = false
	}

	if w.onHold {
		// Worker is on hold until there is a new container.
		return true
	}

	if status.Phase != v1.AssemblyRunning {
		glog.V(3).Infof("Non-running container probed: %v - %v",
			format.Assembly(w.assembly), w.assembly.Name)
		if !w.instanceID.IsEmpty() {
			w.resultsManager.Set(w.instanceID, results.Failure, w.assembly)
		}
		// Abort if the container will not be restarted.
		return w.assembly.ObjectMeta.DeletedAt == "" ||
			af.Spec.RestartPolicy != v1.RestartPolicyNever
	}
	createdAt, err := time.Parse(time.RFC3339, w.assembly.ObjectMeta.CreatedAt)
	if err != nil {
		glog.V(4).Infof("Assembly created time format is wrong")
		return
	}
	if int32(time.Since(createdAt).Seconds()) < InitialDelaySeconds {
		return true
	}

	// TODO: in order for exec probes to correctly handle downward API env, we must be able to reconstruct
	// the full container environment here, OR we must make a call to the CRI in order to get those environment
	// values from the running container.
	result, err := w.probeManager.prober.probe(w.probeType, w.assembly, status, w.instanceID)
	if err != nil {
		// Prober error, throw away the result.
		return true
	}

	if w.lastResult == result {
		w.resultRun++
	} else {
		w.lastResult = result
		w.resultRun = 1
	}

	// if (result == results.Failure && w.resultRun < int(w.spec.FailureThreshold)) ||
	// 	(result == results.Success && w.resultRun < int(w.spec.SuccessThreshold)) {
	// 	// Success or failure is below threshold - leave the probe state unchanged.
	// 	return true
	// }

	w.resultsManager.Set(w.instanceID, result, w.assembly)

	if w.probeType == liveness && result == results.Failure {
		// The container fails a liveness check, it will need to be restarted.
		// Stop probing until we see a new container ID. This is to reduce the
		// chance of hitting #21751, where running `docker exec` when a
		// container is being stopped may lead to corrupted container state.
		w.onHold = true
		w.resultRun = 1
	}

	return true
}

/*Copyright (c) 2018 Rio Advancement Inc.*/

package prober

import (
	"sync"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/nodelet/prober/results"
	rioruntime "gitlab.com/rioos/beedi/pkg/nodelet/runtime"
	"gitlab.com/rioos/beedi/pkg/nodelet/status"
	"gitlab.com/rioos/beedi/pkg/nodelet/util/format"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

// Manager manages assembly probing. It creates a probe "worker" for every container that specifies a
// probe (AddAssembly). The worker periodically probes its assigned container and caches the results. The
// manager use the cached probe results to set the appropriate Ready state in the AssemblyStatus when
// requested (UpdateAssemblyStatus). Updating probe parameters is not currently supported.
// TODO: Move liveness probing out of the runtime, to here.
type Manager interface {
	// AddAssembly creates new probe workers for every container probe. This should be called for every
	// assembly created.
	AddAssembly(assembly *v1.Assembly)

	// RemoveAssembly handles cleaning up the removed assembly state, including terminating probe workers and
	// deleting cached results.
	RemoveAssembly(assembly *v1.Assembly)

	// CleanupAssemblys handles cleaning up assemblys which should no longer be running.
	// It takes a list of "active assemblys" which should not be cleaned up.
	CleanupAssemblys(activeAssemblys []*v1.Assembly)

	// UpdateAssemblyStatus modifies the given AssemblyStatus with the appropriate Ready state for each
	// container based on container running status, cached probe results and worker states.
	UpdateAssemblyStatus(*v1.Assembly, *v1.AssemblyStatus)

	// Start starts the Manager sync loops.
	Start()
}

type manager struct {
	// Map of active workers for probes
	workers map[probeKey]*worker
	// Lock for accessing & mutating workers
	workerLock sync.RWMutex

	// The statusManager cache provides assembly IP and container IDs for probing.
	statusManager status.Manager

	// readinessManager manages the results of readiness probes
	readinessManager results.Manager

	// livenessManager manages the results of liveness probes
	livenessManager results.Manager

	// prober executes the probe actions.
	prober *prober
}

func NewManager(
	statusManager status.Manager,
	livenessManager results.Manager,
	runner rioruntime.ContainerCommandRunner,
	refManager *rioruntime.RefManager,
	recorder record.EventRecorder) Manager {

	prober := newProber(runner, refManager, recorder)
	readinessManager := results.NewManager()
	return &manager{
		statusManager:    statusManager,
		prober:           prober,
		readinessManager: readinessManager,
		livenessManager:  livenessManager,
		workers:          make(map[probeKey]*worker),
	}
}

// Start syncing probe status. This should only be called once.
func (m *manager) Start() {
	// Start syncing readiness.
	go wait.Forever(m.updateReadiness, 0)
}

// Key uniquely identifying container probes
type probeKey struct {
	assemblyId   string
	assemblyName string
	probeType    probeType
}

// Type of probe (readiness or liveness)
type probeType int

const (
	liveness probeType = iota
	readiness
)

// For debugging.
func (t probeType) String() string {
	switch t {
	case readiness:
		return "Readiness"
	default:
		return "UNKNOWN"
	}
}

func (m *manager) AddAssembly(assembly *v1.Assembly) {
	glog.V(4).Info("--- enter into probe add assembly ---")
	plan := assembly.GetPlanFactory()
	m.workerLock.Lock()
	defer m.workerLock.Unlock()

	key := probeKey{assemblyId: assembly.Id}
	key.assemblyName = assembly.Name
	glog.V(4).Info("--- enter into probe assembly data---")
	glog.V(4).Info(key)
	glog.V(4).Info(key.assemblyName)
	glog.V(4).Info(len(plan.Lifecycle.ReadinessProbe.Command))
	glog.V(4).Info(plan.Lifecycle.ReadinessProbe.TCPSocket.Port)
	glog.V(4).Info(plan.Lifecycle.ReadinessProbe.HTTPGet.Port)
	glog.V(4).Info("--- enter into probe assembly data---")
	if len(plan.Lifecycle.ReadinessProbe.Command) != 0 ||
		plan.Lifecycle.ReadinessProbe.TCPSocket.Port != "" ||
		plan.Lifecycle.ReadinessProbe.HTTPGet.Port != "" {
		glog.V(4).Info("--- enter into probe worker---")
		key.probeType = readiness
		if _, ok := m.workers[key]; ok {
			glog.Errorf("Readiness probe already exists! %v - %v",
				format.Assembly(assembly), assembly.Name)
			return
		}
		w := newWorker(m, readiness, assembly)
		m.workers[key] = w
		go w.run()
	}
	glog.V(4).Info("--- exit into probe worker---")
}

func (m *manager) RemoveAssembly(assembly *v1.Assembly) {
	m.workerLock.RLock()
	defer m.workerLock.RUnlock()

	key := probeKey{assemblyId: assembly.Id}
	key.assemblyName = assembly.Name
	for _, probeType := range [...]probeType{readiness, liveness} {
		key.probeType = probeType
		if worker, ok := m.workers[key]; ok {
			worker.stop()
		}
	}
}

func (m *manager) CleanupAssemblys(activeAssemblys []*v1.Assembly) {
	desiredAssemblys := make(map[string]sets.Empty)
	for _, assembly := range activeAssemblys {
		desiredAssemblys[assembly.Id] = sets.Empty{}
	}

	m.workerLock.RLock()
	defer m.workerLock.RUnlock()

	for key, worker := range m.workers {
		if _, ok := desiredAssemblys[key.assemblyId]; !ok {
			worker.stop()
		}
	}
}

func (m *manager) UpdateAssemblyStatus(assembly *v1.Assembly, assemblyStatus *v1.AssemblyStatus) {
	var ready bool
	for _, assemblyCondition := range assemblyStatus.Conditions {
		if assemblyCondition.ConditionType == v1.AssemblyReady {
			ready = true
		} else if result, ok := m.readinessManager.Get(rioruntime.ParseInstanceID(assembly.Id)); ok {
			ready = result == results.Success
		} else {
			// The check whether there is a probe which hasn't run yet.
			_, exists := m.getWorker(assembly.Id, assembly.Name, readiness)
			ready = !exists
		}
		if ready == true {
			assemblyCondition.Status = v1.ConditionTrue
		} else {
			assemblyCondition.Status = v1.ConditionFalse
		}

	}
}

func (m *manager) getWorker(assemblyId string, assemblyName string, probeType probeType) (*worker, bool) {
	m.workerLock.RLock()
	defer m.workerLock.RUnlock()
	worker, ok := m.workers[probeKey{assemblyId, assemblyName, probeType}]
	return worker, ok
}

// Called by the worker after exiting.
func (m *manager) removeWorker(assemblyId string, assemblyName string, probeType probeType) {
	glog.V(4).Info("**** enter into remove worker *****")
	m.workerLock.Lock()
	defer m.workerLock.Unlock()
	delete(m.workers, probeKey{assemblyId, assemblyName, probeType})
}

// workerCount returns the total number of probe workers. For testing.
func (m *manager) workerCount() int {
	m.workerLock.RLock()
	defer m.workerLock.RUnlock()
	return len(m.workers)
}

func (m *manager) updateReadiness() {
	update := <-m.readinessManager.Updates()

	ready := update.Result == results.Success
	m.statusManager.SetContainerReadiness(update.PodUID, rioruntime.InstanceID{}, ready)
}

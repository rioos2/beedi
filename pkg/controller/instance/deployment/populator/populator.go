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

// Package populator implements interfaces that monitor and keep the states of the
// desired_state_of_word in sync with the "ground truth" from informer.
package populator

import (
	"fmt"
	"time"

	"github.com/golang/glog"

	corelisters "gitlab.com/rioos/beedi/pkg/client/listers/core/v1"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/cache"
	"gitlab.com/rioos/beedi/pkg/controller/instance/deployment/util"
	"gitlab.com/rioos/beedi/pkg/instance"
	"gitlab.com/rioos/beedi/pkg/instance/util/cloudhelper"
	"k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/labels"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	"k8s.io/apimachinery/pkg/util/wait"
	kcache "k8s.io/client-go/tools/cache"
)

// DesiredStateOfWorldPopulator periodically verifies that the pods in the
// desired state of the world still exist, if not, it removes them.
// It also loops through the list of active pods and ensures that
// each one exists in the desired state of the world cache
// if it has volumes.
type DesiredStateOfWorldPopulator interface {
	Run(stopCh <-chan struct{})
}

// NewDesiredStateOfWorldPopulator returns a new instance of DesiredStateOfWorldPopulator.
// loopSleepDuration - the amount of time the populator loop sleeps between
//     successive executions
// podManager - the kubelet podManager that is the source of truth for the pods
//     that exist on this host
// desiredStateOfWorld - the cache to populate
func NewDesiredStateOfWorldPopulator(
	loopSleepDuration time.Duration,
	listAssemblyFacsRetryDuration time.Duration,
	assemblyFacLister corelisters.AssemblyFactoryLister,
	desiredStateOfWorld cache.DesiredStateOfWorld,
	cloudPluginMgr *instance.CloudPluginMgr) DesiredStateOfWorldPopulator {
	return &desiredStateOfWorldPopulator{
		loopSleepDuration:          loopSleepDuration,
		listAssemblyFacsRetryDuration: listAssemblyFacsRetryDuration,
		assemblyFacLister:             assemblyFacLister,
		desiredStateOfWorld:        desiredStateOfWorld,
		cloudPluginMgr:             cloudPluginMgr,
	}
}

type desiredStateOfWorldPopulator struct {
	loopSleepDuration          time.Duration
	assemblyFacLister          corelisters.AssemblyFactoryLister
	desiredStateOfWorld        cache.DesiredStateOfWorld
	cloudPluginMgr             *instance.CloudPluginMgr
	listAssemblyFacsRetryDuration time.Duration
	timeOfLastListAssemblyFacs    time.Time
}

func (dswp *desiredStateOfWorldPopulator) Run(stopCh <-chan struct{}) {
	wait.Until(dswp.populatorLoopFunc(), dswp.loopSleepDuration, stopCh)
}

func (dswp *desiredStateOfWorldPopulator) populatorLoopFunc() func() {
	return func() {
		dswp.findAndRemoveDeletedAssemblyFacs()

		// findAndAddActiveAssemblyFacs is called periodically, independently of the main
		// populator loop.
		if time.Since(dswp.timeOfLastListAssemblyFacs) < dswp.listAssemblyFacsRetryDuration {
			glog.V(5).Infof(
				"Skipping findAndAddActiveAssemblyFacs(). Not permitted until %v (listAssemblyFacsRetryDuration %v).",
				dswp.timeOfLastListAssemblyFacs.Add(dswp.listAssemblyFacsRetryDuration),
				dswp.listAssemblyFacsRetryDuration)

			return
		}
		dswp.findAndAddActiveAssemblyFacs()
	}
}

// Iterate through all pods in desired state of world, and remove if they no
// longer exist in the informer
func (dswp *desiredStateOfWorldPopulator) findAndRemoveDeletedAssemblyFacs() {
	for dswAsmUID, dswAssemblyFacToAdd := range dswp.desiredStateOfWorld.GetAssemblyFacToAdd() {
		dswAsmKey, err := kcache.MetaNamespaceKeyFunc(dswAssemblyFacToAdd.AssemblyFac)
		if err != nil {
			glog.Errorf("MetaNamespaceKeyFunc failed for pod %q (UID %q) with: %v", dswAsmKey, dswAsmUID, err)
			continue
		}

		// Retrieve the pod object from pod informer with the namespace key
		namespace, name, err := kcache.SplitMetaNamespaceKey(dswAsmKey)
		if err != nil {
			utilruntime.HandleError(fmt.Errorf("error splitting dswAssemblyKey %q: %v", dswAsmKey, err))
			continue
		}
		informerAssemblyFac, err := dswp.assemblyFacLister.AssemblyFactorys(namespace).Get(name)
		switch {
		case errors.IsNotFound(err):
			// if we can't find the pod, we need to delete it below
		case err != nil:
			glog.Errorf("assemblyFacLister Get failed for assembly %q (UID %q) with %v", dswAsmKey, dswAsmUID, err)
			continue
		default:
			instanceActionFlag := util.DetermineInstanceAction(
				informerAssemblyFac,
				dswp.desiredStateOfWorld,
				true /* default instance /# code commented  #/ action */)

			if instanceActionFlag {
				informerAssemblyFacUID := cloudhelper.GetUniqueAssemblyFactoryName(informerAssemblyFac)
				// Check whether the unique identifier of the pod from dsw matches the one retrieved from pod informer
				if informerAssemblyFacUID == dswAsmUID {
					glog.V(10).Infof("Verified assembly %q (UID %q) from dsw exists in assembly informer.", dswAsmKey, dswAsmUID)
					continue
				}
			}
		}

		// the pod from dsw does not exist in pod informer, or it does not match the unique identifer retrieved
		// from the informer, delete it from dsw
		glog.V(1).Infof("Removing assembly %q (UID %q) from dsw because it does not exist in assembly informer.", dswAsmKey, dswAsmUID)
		dswp.desiredStateOfWorld.DeleteAssemblyFac(dswAsmUID, dswAssemblyFacToAdd.InstanceName, dswAssemblyFacToAdd.NodeName)
	}
}

func (dswp *desiredStateOfWorldPopulator) findAndAddActiveAssemblyFacs() {
	AssemblyFacs, err := dswp.assemblyFacLister.List(labels.Everything())
	if err != nil {
		glog.Errorf("assemblyFacLister List failed: %v", err)
		return
	}
	dswp.timeOfLastListAssemblyFacs = time.Now()

	for _, asm := range AssemblyFacs {
		if cloudhelper.IsAssemblyFacTerminated(asm, asm.Status) {
			// Do not add volumes for terminated pods
			continue
		}
		util.ProcessAssemblyFactoryInstances(asm, true,
			dswp.desiredStateOfWorld, dswp.cloudPluginMgr)
	}

}

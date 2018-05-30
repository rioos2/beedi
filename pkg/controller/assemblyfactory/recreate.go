/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package assemblyfactory

import (
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
	"time"
)

// rolloutRecreate implements the logic for recreating a assembly .
func (dc *AssemblyFactoryController) rolloutRecreate(assembly *v1.Assembly) error {
	// scale up new assembly.
	glog.Infof("rollout recreate process initiate for assembmly (%s)", assembly.Name)
	if _, err := dc.scaleDownOldAssemblysForRecreate(assembly); err != nil {
		return err
	}
	// TODO: Delete whole assembly record and its endpoint and volumes
	// Request to Apiserver create new assembly for Assembly factory
	assembly.Status.Phase = v1.AssemblyPending
	assembly.Status.Reason = "NodeDownRecreate"
	assembly.Status.Conditions = []v1.AssemblyCondition{
		{
			ConditionType: v1.NetworkAddressReady,
			Status:        v1.ConditionTrue,
			LastProbeTime: time.Now().String(),
		},
	}

	assembly.Metadata = make(map[string]string, 0)
	if _, err := dc.client.CoreV1().Assemblys().Update(assembly); err != nil {
		return err
	}

	// Sync deployment status.
	return dc.syncRolloutAssemblyStatus(assembly)
}

// scaleDownOldAssemblysForRecreate scales down old replica sets when deployment strategy is "Recreate".
func (dc *AssemblyFactoryController) scaleDownOldAssemblysForRecreate(assembly *v1.Assembly) (scaled bool, err error) {
	err = dc.jobForScaleDownRecreate(assembly)
	if err != nil {
		return scaled, err
	}
	scaled = true
	return scaled, nil
}

// scaleDownOldAssemblysForRecreate scales down old replica sets when deployment strategy is "Recreate".
func (dc *AssemblyFactoryController) jobForScaleDownRecreate(assembly *v1.Assembly) error {
	_, err := dc.client.JobV1().Jobs().Create(assembly.NewAssemblyJob(jv1.ActionDelete))
	return err
}

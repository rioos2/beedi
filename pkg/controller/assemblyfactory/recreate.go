/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package assemblyfactory

import (
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	jv1 "gitlab.com/rioos/beedi/pkg/apis/job/v1"
)

// rolloutRecreate implements the logic for recreating a assembly .
func (dc *AssemblyFactoryController) rolloutRecreate(assembly *v1.Assembly) error {
	// scale up new assembly.
	if _, err := dc.scaleDownOldAssemblysForRecreate(assembly); err != nil {
		return err
	}
	assembly.Status.Phase = v1.AssemblyInitializing
	// assembly.Status.Reasons =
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

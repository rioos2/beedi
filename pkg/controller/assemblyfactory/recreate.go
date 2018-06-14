/*
 Copyright (c) 2018 Rio Advancement Inc.
*/

package assemblyfactory

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// rolloutRecreate implements the logic for recreating a assembly .
func (dc *AssemblyFactoryController) rolloutRecreate(assembly *v1.Assembly) error {
	// scale up new assembly.
	glog.Infof("rollout recreate process initiate for assembmly (%s)", assembly.Name)
	if _, err := dc.scaleDownOldAssemblysForRecreate(assembly); err != nil {
		return err
	}

	if !assembly.IsConditionTrue(v1.ReCreationInProgress) {
		newassembly := assembly.Clone(assembly.Name, "NodeDownRecreate", "")
		if _, err := dc.client.CoreV1().Assemblys().Create(newassembly); err != nil {
			return err
		}
	}
	cond := &v1.AssemblyCondition{
		ConditionType: v1.ReCreationInProgress,
		Status:        v1.ConditionTrue,
		Reason:        "ScaleDownForReCreate",
		Message:       fmt.Sprintf("%s (%s) alternative new assembly create for this assembly", assembly.Name, assembly.ProvisionerType(assembly.Metadata[v1.RioOSPlanName])),
	}
	if err := dc.updateAssemblyStatus(assembly, cond); err != nil {
		return err
	}
	// Sync deployment status.
	return nil
}

// scaleDownOldAssemblysForRecreate scales down old replica sets when deployment strategy is "Recreate".
func (dc *AssemblyFactoryController) scaleDownOldAssemblysForRecreate(assembly *v1.Assembly) (scaled bool, err error) {
	assembly.DeletedAt = metav1.Now().Rfc3339Copy().String()
	if _, err := dc.client.CoreV1().Assemblys().Update(assembly); err != nil {
		return scaled, err
	}
	scaled = true
	return
	glog.Infof("scale down in progress")
	return scaled, nil
}

// updateAssemblyStatus updates assembly status and conditions.
func (dc *AssemblyFactoryController) updateAssemblyStatus(assembly *v1.Assembly, cond *v1.AssemblyCondition) error {
	if cond != nil {
		assembly.Status.UpdateAssemblyCondition(cond)
	}
	_, err := dc.client.CoreV1().Assemblys().UpdateStatus(assembly)
	return err
}

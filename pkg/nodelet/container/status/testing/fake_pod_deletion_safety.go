/* Copyright (c) 2018 Rio Advancement Inc. */

package testing

import "gitlab.com/rioos/beedi/pkg/apis/core/v1"

type FakeAssemblyDeletionSafetyProvider struct{}

func (f *FakeAssemblyDeletionSafetyProvider) AssemblyResourcesAreReclaimed(pod *v1.Assembly, status *v1.AssemblyStatus) bool {
	return true
}

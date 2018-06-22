/* Copyright (c) 2018 Rio Advancement Inc. */

package core

import (
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	// metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// AssemblyToStacksTemplate retrievs assembly's StacksFactory assemblys and convert
// to StacksTemplate common go template input object
func AssemblyToStacksTemplate(assembly *v1.Assembly, client clientset.Interface) (apihelpers.StacksTemplate, error) {
	sf := apihelpers.StacksTemplate{}
	af := assembly.Spec.AssemblyFactory
	asmList, err := client.CoreV1().StacksFactorys().Describe(af.ParentId())
	if err != nil {
		return sf, err
	}

	planfactory := assembly.GetPlanFactory()

	apps := make(map[string]apihelpers.Application, 0)
	// Form Application map by planfactory category
	for _, plan := range planfactory.Plans {
		asmNames := make([]string, 0)
		var replica *v1.AssemblyFactory
		// assembly names by planfactory name
		for _, asm := range asmList.Items {
			if plan.Name == asm.GetPlan().Name {
				asmNames = append(asmNames, asm.Name)
				replica = asm.Spec.AssemblyFactory
			}
		}

		ports := []apihelpers.Port{}
		for _, port := range plan.GetPorts() {
			ports = append(ports, apihelpers.Port{Scheme: string(port.Protocol), ContainerPort: port.ContainerPort})
		}
		apps[plan.Name] = apihelpers.Application{
			ReplicaName:          replica.Name,
			ContainerDomainNames: asmNames,
			Envs:                 plan.EnvMap(),
			Mounts:               plan.VolumeMountsMap(),
			Inputs:               replica.Metadata,
			Ports:                ports,
		}
	}

	sf.Applications = apps

	return sf, nil
}

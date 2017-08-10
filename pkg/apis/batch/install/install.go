// Copyright (c) 2017 RioCorp Inc.

// Package install installs the batch API group, making it available as
// an option to all of the API encoding/decoding machinery.
package install

import (
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/batch"
	"gitlab.com/rioos/beedi/pkg/apis/batch/v1"
	"gitlab.com/rioos/beedi/pkg/apis/batch/v2"
	"k8s.io/apimachinery/pkg/apimachinery/announced"
	"k8s.io/apimachinery/pkg/apimachinery/registered"
	"k8s.io/apimachinery/pkg/runtime"
)

func init() {
	Install(api.GroupFactoryRegistry, api.Registry, api.Scheme)
}

// Install registers the API group and adds types to a scheme
func Install(groupFactoryRegistry announced.APIGroupFactoryRegistry, registry *registered.APIRegistrationManager, scheme *runtime.Scheme) {
	if err := announced.NewGroupMetaFactory(
		&announced.GroupMetaFactoryArgs{
			GroupName:                  batch.GroupName,
			VersionPreferenceOrder:     []string{v1.SchemeGroupVersion.Version, v2.SchemeGroupVersion.Version},
			ImportPrefix:               "k8s.io/api/batch",
			AddInternalObjectsToScheme: batch.AddToScheme,
		},
		announced.VersionToSchemeFunc{
			v1.SchemeGroupVersion.Version:       v1.AddToScheme,
			v2.SchemeGroupVersion.Version: v2.AddToScheme,
		},
	).Announce(groupFactoryRegistry).RegisterAndEnable(registry, scheme); err != nil {
		panic(err)
	}
}

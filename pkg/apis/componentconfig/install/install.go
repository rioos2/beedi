// Copyright (c) 2017 RioCorp Inc.

// Package install installs the experimental API group, making it available as
// an option to all of the API encoding/decoding machinery.
package install

import (
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/apis/componentconfig/v1alpha1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apimachinery/announced"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apimachinery/registered"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
)

func init() {
	Install(api.GroupFactoryRegistry, api.Registry, api.Scheme)
}

// Install registers the API group and adds types to a scheme
func Install(groupFactoryRegistry announced.APIGroupFactoryRegistry, registry *registered.APIRegistrationManager, scheme *runtime.Scheme) {
	if err := announced.NewGroupMetaFactory(
		&announced.GroupMetaFactoryArgs{
			GroupName:                  componentconfig.GroupName,
			VersionPreferenceOrder:     []string{v1alpha1.SchemeGroupVersion.Version},
			ImportPrefix:               "gitlab.com/rioos/beedi/pkg/apis/componentconfig",
			AddInternalObjectsToScheme: componentconfig.AddToScheme,
		},
		announced.VersionToSchemeFunc{
			v1alpha1.SchemeGroupVersion.Version: v1alpha1.AddToScheme,
		},
	).Announce(groupFactoryRegistry).RegisterAndEnable(registry, scheme); err != nil {
		panic(err)
	}
}

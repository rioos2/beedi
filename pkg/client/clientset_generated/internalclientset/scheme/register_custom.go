// Copyright (c) 2017 RioCorp Inc.

package scheme

import (
	componentconfig "gitlab.com/rioos/beedi/pkg/apis/componentconfig/install"
	"k8s.io/apimachinery/pkg/apimachinery/announced"
	"k8s.io/apimachinery/pkg/apimachinery/registered"
	"k8s.io/apimachinery/pkg/runtime"
)

func ExtraInstall(groupFactoryRegistry announced.APIGroupFactoryRegistry, registry *registered.APIRegistrationManager, scheme *runtime.Scheme) {
	// componentconfig is an apigroup, but we don't have an API endpoint because its objects are just embedded in ConfigMaps.
	componentconfig.Install(groupFactoryRegistry, registry, scheme)
}

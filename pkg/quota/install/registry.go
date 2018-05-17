/* Copyright (c) 2018 Rio Advancement Inc. */

package install

import (
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/quota"
	"gitlab.com/rioos/beedi/pkg/quota/evaluator/core"
)

// NewRegistry returns a registry of quota evaluators.
// If a shared informer factory is provided, it is used by evaluators rather than performing direct queries.
func NewRegistry(rioClient clientset.Interface, f informers.SharedInformerFactory) quota.Registry {
	// TODO: when quota supports resources in other api groups, we will need to merge
	return core.NewRegistry(rioClient, f)
}

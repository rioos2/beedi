// Copyright (c) 2018 Rio Advancement Inc.

package storage

import (
	"gitlab.com/rioos/beedi/pkg/api"
	rbac "gitlab.com/rioos/beedi/pkg/apis/rbac/v1beta1"
	"gitlab.com/rioos/beedi/pkg/registry/cachesize"
	"gitlab.com/rioos/beedi/pkg/registry/rbac/clusterrolebinding"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic"
	genericregistry "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic/registry"
)

// REST implements a RESTStorage for ClusterRoleBinding
type REST struct {
	*genericregistry.Store
}

// NewREST returns a RESTStorage object that will work against ClusterRoleBinding objects.
func NewREST(optsGetter generic.RESTOptionsGetter) *REST {
	store := &genericregistry.Store{
		Copier:            api.Scheme,
		NewFunc:           func() runtime.Object { return &rbac.ClusterRoleBinding{} },
		NewListFunc:       func() runtime.Object { return &rbac.ClusterRoleBindingList{} },
		PredicateFunc:     clusterrolebinding.Matcher,
		QualifiedResource: rbac.Resource("clusterrolebindings"),
		WatchCacheSize:    cachesize.GetWatchCacheSizeByResource("clusterrolebindings"),

		CreateStrategy: clusterrolebinding.Strategy,
		UpdateStrategy: clusterrolebinding.Strategy,
		DeleteStrategy: clusterrolebinding.Strategy,
	}
	options := &generic.StoreOptions{RESTOptions: optsGetter, AttrFunc: clusterrolebinding.GetAttrs}
	if err := store.CompleteWithOptions(options); err != nil {
		panic(err) // TODO: Propagate error up
	}

	return &REST{store}
}

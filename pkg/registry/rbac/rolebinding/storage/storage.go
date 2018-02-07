// Copyright (c) 2018 Rio Advancement Inc.

package storage

import (
	"gitlab.com/rioos/beedi/pkg/api"
	rbac "gitlab.com/rioos/beedi/pkg/apis/rbac/v1beta1"
	"gitlab.com/rioos/beedi/pkg/registry/cachesize"
	"gitlab.com/rioos/beedi/pkg/registry/rbac/rolebinding"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic"
	genericregistry "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic/registry"
)

// REST implements a RESTStorage for RoleBinding
type REST struct {
	*genericregistry.Store
}

// NewREST returns a RESTStorage object that will work against RoleBinding objects.
func NewREST(optsGetter generic.RESTOptionsGetter) *REST {
	store := &genericregistry.Store{
		Copier:            api.Scheme,
		NewFunc:           func() runtime.Object { return &rbac.RoleBinding{} },
		NewListFunc:       func() runtime.Object { return &rbac.RoleBindingList{} },
		PredicateFunc:     rolebinding.Matcher,
		QualifiedResource: rbac.Resource("rolebindings"),
		WatchCacheSize:    cachesize.GetWatchCacheSizeByResource("rolebindings"),

		CreateStrategy: rolebinding.Strategy,
		UpdateStrategy: rolebinding.Strategy,
		DeleteStrategy: rolebinding.Strategy,
	}
	options := &generic.StoreOptions{RESTOptions: optsGetter, AttrFunc: rolebinding.GetAttrs}
	if err := store.CompleteWithOptions(options); err != nil {
		panic(err) // TODO: Propagate error up
	}

	return &REST{store}
}

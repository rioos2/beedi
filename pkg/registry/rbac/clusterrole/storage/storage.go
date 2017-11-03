// Copyright (c) 2017 RioCorp Inc.

package storage

import (
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/registry/cachesize"
	"gitlab.com/rioos/beedi/pkg/registry/rbac/clusterrole"
	rbac "gitlab.com/rioos/beedi/pkg/apis/rbac/v1beta1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apiserver/pkg/registry/generic"
	genericregistry "k8s.io/apiserver/pkg/registry/generic/registry"
)

// REST implements a RESTStorage for ClusterRole
type REST struct {
	*genericregistry.Store
}

// NewREST returns a RESTStorage object that will work against ClusterRole objects.
func NewREST(optsGetter generic.RESTOptionsGetter) *REST {
	store := &genericregistry.Store{
		Copier:            api.Scheme,
		NewFunc:           func() runtime.Object { return &rbac.ClusterRole{} },
		NewListFunc:       func() runtime.Object { return &rbac.ClusterRoleList{} },
		PredicateFunc:     clusterrole.Matcher,
		QualifiedResource: rbac.Resource("clusterroles"),
		WatchCacheSize:    cachesize.GetWatchCacheSizeByResource("clusterroles"),

		CreateStrategy: clusterrole.Strategy,
		UpdateStrategy: clusterrole.Strategy,
		DeleteStrategy: clusterrole.Strategy,
	}
	options := &generic.StoreOptions{RESTOptions: optsGetter, AttrFunc: clusterrole.GetAttrs}
	if err := store.CompleteWithOptions(options); err != nil {
		panic(err) // TODO: Propagate error up
	}

	return &REST{store}
}

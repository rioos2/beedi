// Copyright (c) 2018 Rio Advancement Inc.

package storage

import (
	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/pkg/registry/cachesize"
	"gitlab.com/rioos/beedi/pkg/registry/core/serviceaccount"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic"
	genericregistry "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/generic/registry"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/registry/rest"
)

type REST struct {
	*genericregistry.Store
}

// NewREST returns a RESTStorage object that will work against service accounts.
func NewREST(optsGetter generic.RESTOptionsGetter) *REST {
	store := &genericregistry.Store{
		Copier:            api.Scheme,
		NewFunc:           func() runtime.Object { return &api.ServiceAccount{} },
		NewListFunc:       func() runtime.Object { return &api.ServiceAccountList{} },
		PredicateFunc:     serviceaccount.Matcher,
		QualifiedResource: api.Resource("serviceaccounts"),
		WatchCacheSize:    cachesize.GetWatchCacheSizeByResource("serviceaccounts"),

		CreateStrategy:      serviceaccount.Strategy,
		UpdateStrategy:      serviceaccount.Strategy,
		DeleteStrategy:      serviceaccount.Strategy,
		ReturnDeletedObject: true,
	}
	options := &generic.StoreOptions{RESTOptions: optsGetter, AttrFunc: serviceaccount.GetAttrs}
	if err := store.CompleteWithOptions(options); err != nil {
		panic(err) // TODO: Propagate error up
	}
	return &REST{store}
}

// Implement ShortNamesProvider
var _ rest.ShortNamesProvider = &REST{}

// ShortNames implements the ShortNamesProvider interface. Returns a list of short names for a resource.
func (r *REST) ShortNames() []string {
	return []string{"sa"}
}

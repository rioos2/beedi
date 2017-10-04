// Copyright (c) 2017 RioCorp Inc.


package externalversions

import (
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
	admissionregistration "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/admissionregistration"
	autoscaling "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/autoscaling"
	batch "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/batch"
	certificates "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/certificates"
	core "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/core"
	extensions "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/extensions"
	internalinterfaces "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/internalinterfaces"
	// networking "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/networking"
	policy "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/policy"
	rbac "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/rbac"
	settings "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/settings"
	storage "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/storage"
	dc "gitlab.com/rioos/beedi/pkg/client/informers/informers_generated/externalversions/datacenter"
	runtime "k8s.io/apimachinery/pkg/runtime"
	schema "k8s.io/apimachinery/pkg/runtime/schema"
	cache "k8s.io/client-go/tools/cache"
	reflect "reflect"
	sync "sync"
	time "time"
	"github.com/golang/glog"
)

type sharedInformerFactory struct {
	client        clientset.Interface
	lock          sync.Mutex
	defaultResync time.Duration

	informers map[reflect.Type]cache.SharedIndexInformer
	// startedInformers is used for tracking which informers have been started.
	// This allows Start() to be called multiple times safely.
	startedInformers map[reflect.Type]bool
}

// NewSharedInformerFactory constructs a new instance of sharedInformerFactory
func NewSharedInformerFactory(client clientset.Interface, defaultResync time.Duration) SharedInformerFactory {
	return &sharedInformerFactory{
		client:           client,
		defaultResync:    defaultResync,
		informers:        make(map[reflect.Type]cache.SharedIndexInformer),
		startedInformers: make(map[reflect.Type]bool),
	}
}

// Start initializes all requested informers.
func (f *sharedInformerFactory) Start(stopCh <-chan struct{}) {
	f.lock.Lock()
	defer f.lock.Unlock()
	for informerType, informer := range f.informers {
		if !f.startedInformers[informerType] {
			go informer.Run(stopCh)
			glog.V(4).Infof("********sharedInformerFactory**Start***************************** %#v  \n --  ----- %#v ",informerType, informer)
			f.startedInformers[informerType] = true
		}
	}
}

// WaitForCacheSync waits for all started informers' cache were synced.
func (f *sharedInformerFactory) WaitForCacheSync(stopCh <-chan struct{}) map[reflect.Type]bool {
	informers := func() map[reflect.Type]cache.SharedIndexInformer {
		f.lock.Lock()
		defer f.lock.Unlock()

		informers := map[reflect.Type]cache.SharedIndexInformer{}
		for informerType, informer := range f.informers {
			if f.startedInformers[informerType] {
				informers[informerType] = informer
			}
		}
		return informers
	}()

	res := map[reflect.Type]bool{}
	for informType, informer := range informers {
		res[informType] = cache.WaitForCacheSync(stopCh, informer.HasSynced)
	}
	return res
}

// InternalInformerFor returns the SharedIndexInformer for obj using an internal
// client.
func (f *sharedInformerFactory) InformerFor(obj runtime.Object, newFunc internalinterfaces.NewInformerFunc) cache.SharedIndexInformer {
	f.lock.Lock()
	defer f.lock.Unlock()

	informerType := reflect.TypeOf(obj)
	informer, exists := f.informers[informerType]
	if exists {
		return informer
	}
	informer = newFunc(f.client, f.defaultResync)
	f.informers[informerType] = informer

	return informer
}

// SharedInformerFactory provides shared informers for resources in all known
// API group versions.
type SharedInformerFactory interface {
	internalinterfaces.SharedInformerFactory
	ForResource(resource schema.GroupVersionResource) (GenericInformer, error)
	WaitForCacheSync(stopCh <-chan struct{}) map[reflect.Type]bool
	Admissionregistration() admissionregistration.Interface
	Autoscaling() autoscaling.Interface
	Batch() batch.Interface
	Certificates() certificates.Interface
	Core() core.Interface
	Extensions() extensions.Interface
	// Networking() networking.Interface
	Policy() policy.Interface
	Rbac() rbac.Interface
	Settings() settings.Interface
	Storage() storage.Interface
	Datacenter() dc.Interface
}

func (f *sharedInformerFactory) Admissionregistration() admissionregistration.Interface {
	return admissionregistration.New(f)
}

func (f *sharedInformerFactory) Autoscaling() autoscaling.Interface {
	return autoscaling.New(f)
}

func (f *sharedInformerFactory) Batch() batch.Interface {
	return batch.New(f)
}

func (f *sharedInformerFactory) Certificates() certificates.Interface {
	return certificates.New(f)
}

func (f *sharedInformerFactory) Core() core.Interface {
	return core.New(f)
}

func (f *sharedInformerFactory) Extensions() extensions.Interface {
	return extensions.New(f)
}

// func (f *sharedInformerFactory) Networking() networking.Interface {
// 	return networking.New(f)
// }

func (f *sharedInformerFactory) Policy() policy.Interface {
	return policy.New(f)
}

func (f *sharedInformerFactory) Rbac() rbac.Interface {
	return rbac.New(f)
}

func (f *sharedInformerFactory) Settings() settings.Interface {
	return settings.New(f)
}

func (f *sharedInformerFactory) Storage() storage.Interface {
	return storage.New(f)
}

func (f *sharedInformerFactory) Datacenter() dc.Interface {
	return dc.New(f)
}

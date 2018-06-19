/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package settingmap

import (
	"fmt"
	"strconv"
	"sync"
	"time"

	assemblyutil "gitlab.com/rioos/beedi/pkg/api/v1/assembly"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/nodelet/util"
	// storageetcd "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/storage/etcd"

	apierrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/clock"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/sets"
)

const (
	defaultTTL = time.Minute
)

type Manager interface {
	// Get settingmap by settingmap namespace and name.
	GetSettingMap(namespace, name string) (*v1.SettingMap, error)

	// WARNING: Register/UnregisterPod functions should be efficient,
	// i.e. should not block on network operations.

	// RegisterPod registers all settingmaps from a given pod.
	RegisterPod(pod *v1.Pod)

	// UnregisterPod unregisters settingmaps from a given pod that are not
	// used by any other registered pod.
	UnregisterPod(pod *v1.Pod)
}

// simpleSettingMapManager implements SettingMap Manager interface with
// simple operations to apiserver.
type simpleSettingMapManager struct {
	rioClient clientset.Interface
}

func NewSimpleSettingMapManager(rioClient clientset.Interface) Manager {
	return &simpleSettingMapManager{rioClient: rioClient}
}

func (s *simpleSettingMapManager) GetSettingMap(namespace, name string) (*v1.SettingMap, error) {
	return s.rioClient.Core().SettingMaps(namespace).Get(name, metav1.GetOptions{})
}

func (s *simpleSettingMapManager) RegisterPod(pod *v1.Pod) {
}

func (s *simpleSettingMapManager) UnregisterPod(pod *v1.Pod) {
}

type GetObjectTTLFunc func() (time.Duration, bool)

type objectKey struct {
	namespace string
	name      string
}

// settingMapStoreItems is a single item stored in settingMapStore.
type settingMapStoreItem struct {
	refCount   int
	settingMap *settingMapData
}

type settingMapData struct {
	sync.Mutex

	settingMap     *v1.SettingMap
	err            error
	lastUpdateTime time.Time
}

// settingMapStore is a local cache of settingmaps.
type settingMapStore struct {
	rioClient clientset.Interface
	clock     clock.Clock

	lock  sync.Mutex
	items map[objectKey]*settingMapStoreItem

	defaultTTL time.Duration
	getTTL     GetObjectTTLFunc
}

func newSettingMapStore(rioClient clientset.Interface, clock clock.Clock, getTTL GetObjectTTLFunc, ttl time.Duration) *settingMapStore {
	return &settingMapStore{
		rioClient:  rioClient,
		clock:      clock,
		items:      make(map[objectKey]*settingMapStoreItem),
		defaultTTL: ttl,
		getTTL:     getTTL,
	}
}

func isSettingMapOlder(newSettingMap, oldSettingMap *v1.SettingMap) bool {
	// if newSettingMap == nil || oldSettingMap == nil {
	return false
	// }
	// newVersion, _ := storageetcd.Versioner.ObjectResourceVersion(newSettingMap)
	// oldVersion, _ := storageetcd.Versioner.ObjectResourceVersion(oldSettingMap)
	// return newVersion < oldVersion
}

func (s *settingMapStore) Add(namespace, name string) {
	key := objectKey{namespace: namespace, name: name}

	// Add is called from RegisterPod, thus it needs to be efficient.
	// Thus Add() is only increasing refCount and generation of a given settingmap.
	// Then Get() is responsible for fetching if needed.
	s.lock.Lock()
	defer s.lock.Unlock()
	item, exists := s.items[key]
	if !exists {
		item = &settingMapStoreItem{
			refCount:   0,
			settingMap: &settingMapData{},
		}
		s.items[key] = item
	}

	item.refCount++
	// This will trigger fetch on the next Get() operation.
	item.settingMap = nil
}

func (s *settingMapStore) Delete(namespace, name string) {
	key := objectKey{namespace: namespace, name: name}

	s.lock.Lock()
	defer s.lock.Unlock()
	if item, ok := s.items[key]; ok {
		item.refCount--
		if item.refCount == 0 {
			delete(s.items, key)
		}
	}
}

func GetObjectTTLFromNodeFunc(getNode func() (*v1.Node, error)) GetObjectTTLFunc {
	return func() (time.Duration, bool) {
		node, err := getNode()
		if err != nil {
			return time.Duration(0), false
		}
		if node != nil && node.Annotations != nil {
			if value, ok := node.Annotations[v1.ObjectTTLAnnotationKey]; ok {
				if intValue, err := strconv.Atoi(value); err == nil {
					return time.Duration(intValue) * time.Second, true
				}
			}
		}
		return time.Duration(0), false
	}
}

func (s *settingMapStore) isSettingMapFresh(data *settingMapData) bool {
	settingMapTTL := s.defaultTTL
	if ttl, ok := s.getTTL(); ok {
		settingMapTTL = ttl
	}
	return s.clock.Now().Before(data.lastUpdateTime.Add(settingMapTTL))
}

func (s *settingMapStore) Get(namespace, name string) (*v1.SettingMap, error) {
	key := objectKey{namespace: namespace, name: name}

	data := func() *settingMapData {
		s.lock.Lock()
		defer s.lock.Unlock()
		item, exists := s.items[key]
		if !exists {
			return nil
		}
		if item.settingMap == nil {
			item.settingMap = &settingMapData{}
		}
		return item.settingMap
	}()
	if data == nil {
		return nil, fmt.Errorf("settingmap %q/%q not registered", namespace, name)
	}

	// After updating data in settingMapStore, lock the data, fetch settingMap if
	// needed and return data.
	data.Lock()
	defer data.Unlock()
	if data.err != nil || !s.isSettingMapFresh(data) {
		opts := metav1.GetOptions{}
		if data.settingMap != nil && data.err == nil {
			// This is just a periodic refresh of a settingmap we successfully fetched previously.
			// In this case, server data from apiserver cache to reduce the load on both
			// etcd and apiserver (the cache is eventually consistent).
			util.FromApiserverCache(&opts)
		}
		settingMap, err := s.rioClient.Core().SettingMaps(namespace).Get(name, opts)
		if err != nil && !apierrors.IsNotFound(err) && data.settingMap == nil && data.err == nil {
			// Couldn't fetch the latest settingmap, but there is no cached data to return.
			// Return the fetch result instead.
			return settingMap, err
		}
		if (err == nil && !isSettingMapOlder(settingMap, data.settingMap)) || apierrors.IsNotFound(err) {
			// If the fetch succeeded with a newer version of the settingmap, or if the
			// settingmap could not be found in the apiserver, update the cached data to
			// reflect the current status.
			data.settingMap = settingMap
			data.err = err
			data.lastUpdateTime = s.clock.Now()
		}
	}
	return data.settingMap, data.err
}

// cachingSettingMapManager keeps a cache of all settingmaps necessary for registered pods.
// It implements the following logic:
// - whenever a pod is created or updated, the cached versions of all its settingmaps
//   are invalidated
// - every GetSettingMap() call tries to fetch the value from local cache; if it is
//   not there, invalidated or too old, we fetch it from apiserver and refresh the
//   value in cache; otherwise it is just fetched from cache
type cachingSettingMapManager struct {
	settingMapStore *settingMapStore

	lock           sync.Mutex
	registeredPods map[objectKey]*v1.Pod
}

func NewCachingSettingMapManager(rioClient clientset.Interface, getTTL GetObjectTTLFunc) Manager {
	csm := &cachingSettingMapManager{
		settingMapStore: newSettingMapStore(rioClient, clock.RealClock{}, getTTL, defaultTTL),
		registeredPods:  make(map[objectKey]*v1.Pod),
	}
	return csm
}

func (c *cachingSettingMapManager) GetSettingMap(namespace, name string) (*v1.SettingMap, error) {
	return c.settingMapStore.Get(namespace, name)
}

func getSettingMapNames(pod *v1.Pod) sets.String {
	result := sets.NewString()
	assemblyutil.VisitPodConfigmapNames(pod, func(name string) bool {
		result.Insert(name)
		return true
	})
	return result
}

func (c *cachingSettingMapManager) RegisterPod(pod *v1.Pod) {
	names := getSettingMapNames(pod)
	c.lock.Lock()
	defer c.lock.Unlock()
	for name := range names {
		c.settingMapStore.Add(pod.Namespace, name)
	}
	var prev *v1.Pod
	key := objectKey{namespace: pod.Namespace, name: pod.Name}
	prev = c.registeredPods[key]
	c.registeredPods[key] = pod
	if prev != nil {
		for name := range getSettingMapNames(prev) {
			c.settingMapStore.Delete(prev.Namespace, name)
		}
	}
}

func (c *cachingSettingMapManager) UnregisterPod(pod *v1.Pod) {
	var prev *v1.Pod
	key := objectKey{namespace: pod.Namespace, name: pod.Name}
	c.lock.Lock()
	defer c.lock.Unlock()
	prev = c.registeredPods[key]
	delete(c.registeredPods, key)
	if prev != nil {
		for name := range getSettingMapNames(prev) {
			c.settingMapStore.Delete(prev.Namespace, name)
		}
	}
}

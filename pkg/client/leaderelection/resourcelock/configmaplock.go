// Copyright (c) 2018 Rio Advancement Inc.

package resourcelock

import (
	"encoding/json"
	"errors"
	"fmt"

	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	corev1client "gitlab.com/rioos/beedi/pkg/client/clientset/typed/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

// TODO: This is almost a exact replica of Endpoints lock.
// going forwards as we self host more and more components
// and use SettingMaps as the means to pass that configuration
// data we will likely move to deprecate the Endpoints lock.

type SettingMapLock struct {
	// SettingMapMeta should contain a Name and a Namespace of an
	// SettingMapMeta object that the Leadercmlector will attempt to lead.
	SettingMapMeta metav1.ObjectMeta
	Client         corev1client.SettingMapsGetter
	LockConfig     ResourceLockConfig
	cm             *v1.SettingMap
}

// Get returns the cmlection record from a SettingMap Annotation
func (cml *SettingMapLock) Get() (*LeaderElectionRecord, error) {
	var record LeaderElectionRecord
	var err error
	cml.cm, err = cml.Client.SettingMaps(cml.SettingMapMeta.Namespace).Get(cml.SettingMapMeta.Name, metav1.GetOptions{})
	if err != nil {
		return nil, err
	}
	if cml.cm.Annotations == nil {
		cml.cm.Annotations = make(map[string]string)
	}
	if recordBytes, found := cml.cm.Annotations[LeaderElectionRecordAnnotationKey]; found {
		if err := json.Unmarshal([]byte(recordBytes), &record); err != nil {
			return nil, err
		}
	}
	return &record, nil
}

// Create attempts to create a LeadercmlectionRecord annotation
func (cml *SettingMapLock) Create(ler LeaderElectionRecord) error {
	recordBytes, err := json.Marshal(ler)
	if err != nil {
		return err
	}
	cml.cm, err = cml.Client.SettingMaps(cml.SettingMapMeta.Namespace).Create(&v1.SettingMap{
		ObjectMeta: metav1.ObjectMeta{
			Name:      cml.SettingMapMeta.Name,
			Namespace: cml.SettingMapMeta.Namespace,
			Annotations: map[string]string{
				LeaderElectionRecordAnnotationKey: string(recordBytes),
			},
		},
	})
	return err
}

// Update will update and existing annotation on a given resource.
func (cml *SettingMapLock) Update(ler LeaderElectionRecord) error {
	if cml.cm == nil {
		return errors.New("endpoint not initialized, call get or create first")
	}
	recordBytes, err := json.Marshal(ler)
	if err != nil {
		return err
	}
	cml.cm.Annotations[LeaderElectionRecordAnnotationKey] = string(recordBytes)
	cml.cm, err = cml.Client.SettingMaps(cml.SettingMapMeta.Namespace).Update(cml.cm)
	return err
}

// RecordEvent in leader cmlection while adding meta-data
func (cml *SettingMapLock) RecordEvent(s string) {
	events := fmt.Sprintf("%v %v", cml.LockConfig.Identity, s)
	cml.LockConfig.EventRecorder.Eventf(&v1.SettingMap{ObjectMeta: cml.cm.ObjectMeta}, nil, v1.EventTypeNormal, "LeaderElection", events)
}

// Describe is used to convert details on current resource lock
// into a string
func (cml *SettingMapLock) Describe() string {
	return fmt.Sprintf("%v/%v", cml.SettingMapMeta.Namespace, cml.SettingMapMeta.Name)
}

// returns the Identity of the lock
func (cml *SettingMapLock) Identity() string {
	return cml.LockConfig.Identity
}

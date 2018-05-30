/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

func (j *Job) IsValid() bool {
	if j.Spec != nil && j.Status != nil {
		owner, kind := j.Ref()
		return len(j.Spec.NodeID) > 0 && len(owner) > 0 && len(kind) > 0
	}
	return false
}

func (j *Job) NodeID() string {
	if j.Spec != nil {
		return j.Spec.NodeID
	}
	return ""
}

func (j *Job) GetOwnerReference(kind string) *metav1.OwnerReference {
	for _, owner := range j.GetOwnerReferences() {
		if owner.Kind == kind {
			return &owner
		}
	}
	return nil
}

func (j *Job) Ref() (string, string) {
	owners := j.GetOwnerReferences()
	for i, owner := range j.GetOwnerReferences() {
		if owner.UID != "" {
			return owners[i].UID, owners[i].Kind
		}
	}
	return "", ""
}

func (j *Job) GetOwnerName() (string, string) {
	owners := j.GetOwnerReferences()
	for i, owner := range j.GetOwnerReferences() {
		if owner.Name != "" {
			return owners[i].Name, owners[i].Kind
		}
	}
	return "", ""
}

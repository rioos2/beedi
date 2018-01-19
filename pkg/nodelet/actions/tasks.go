/* Copyright (c) 2017 RioCorp Inc. */

package actions

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilwait "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
)

const (
	STORAGE_POOL_CREATE = "disk_cluster_create"

	STORAGE_POOL_DELETE = "disk_cluster_delete"

	STORAGE_HANDSHAKE_CREATE = "handshake_create"

	STORAGE_HANDSHAKE_REMOVE = "handshake_remove"

	CLONE_IMAGE = "clone_image"

	REMOVE_VOLUME = "remove_volume"

	CREATE_EMPTY_DISK = "create_empty_disk"
)

func (r *runtimeParams) diskClusterCreate() error {
	run := func() (bool, error) {
		err := r.connector.DiskCluster()
		if err == nil {
			// Disk mount succeeded
			glog.V(4).Infof("Storage pool disk mount succeeded")
			return true, nil
		}
		glog.Errorf("Error storage pool disk mount : %v", err)
		return false, err
	}

	err := utilwait.Poll(r.retryInterval, (r.retryInterval * time.Duration(r.retryCount)), run)
	if err != nil {
		return fmt.Errorf("failed to mount disk for storage pool : %v", err)
	}

	return nil
}

func (r *runtimeParams) updateStoragePoolStatus(spool *sv1.StoragePool, condition *sv1.Condition) error {
	if condition != nil {
		r.replaceStatusCondition(spool.Status, condition)
	}
	_, err := r.aranClient.StorageV1().StoragePools().UpdateStatus(spool)
	return err
}

func (r *runtimeParams) replaceStatusCondition(status *sv1.Status, cond *sv1.Condition) {
	status.RemoveOldCondition(cond.Type)
	status.Conditions = append(status.Conditions, *cond)
}

func (r *runtimeParams) updateStorageStatus(storage *sv1.Storage, condition *sv1.Condition) error {
	if condition != nil {
		r.replaceStatusCondition(storage.Status, condition)
	}
	_, err := r.aranClient.StorageV1().Storages().UpdateStatus(storage)
	return err
}

func (r *runtimeParams) provideAccess(hostIPs []string) error {
	run := func() (bool, error) {
		err := r.connector.GrandAccess(hostIPs)
		if err == nil {
			// Disk mount succeeded
			glog.V(4).Infof("Storage pool access granted successfully")
			return true, nil
		}
		glog.V(4).Infof("failed to provide access retry after (%v) nodes  %q: %v", r.retryInterval, hostIPs, err)
		return false, err
	}

	err := utilwait.Poll(r.retryInterval, (r.retryInterval * time.Duration(r.retryCount)), run)
	if err != nil {
		return fmt.Errorf("failed to provide storage pool access to nodes : %v", err)
	}

	return nil
}

func (r *runtimeParams) updateNodeCondition(id string, cond *corev1.NodeCondition) error {
	if node, err := r.getNode(id); err == nil {
		return r.updateNodeConditionStatus(node, cond)
	} else {
		return err
	}
}

func (r *runtimeParams) replaceNodeStatusCondition(node *corev1.Node, cond *corev1.NodeCondition) {
	node.RemoveOldCondition(cond.Type)
	node.Status.Conditions = append(node.Status.Conditions, *cond)
}

func (r *runtimeParams) updateNodeConditionStatus(node *corev1.Node, cond *corev1.NodeCondition) error {
	if cond != nil {
		r.replaceNodeStatusCondition(node, cond)
	}
	return r.updateNodeStatus(node)
}

func (r *runtimeParams) updateNodeStatus(node *corev1.Node) error {
	_, err := r.aranClient.CoreV1().Nodes().UpdateStatus(node)
	return err
}

func (r *runtimeParams) getNode(id string) (*corev1.Node, error) {
	return r.aranClient.CoreV1().Nodes().Get(id, metav1.GetOptions{})
}

func (r *runtimeParams) cloneVolume() (string, error) {
	var err error
	var destination string
	run := func() (bool, error) {
		diskCount := strconv.Itoa(len(*r.volumes))
		destination, err = r.connector.Clone(r.cloneImage, r.assemblyId, diskCount)
		if err == nil {
			glog.V(4).Infof("image clone success")
			return true, nil
		}
		glog.V(4).Infof("failed to clone image from storage : %v", err)
		return false, err
	}

	err = utilwait.Poll(r.retryInterval, (r.retryInterval * time.Duration(r.retryCount)), run)
	if err != nil {
		return destination, fmt.Errorf("failed to clone image from storage : %v", err)
	}
	return destination, nil
}

func (r *runtimeParams) removeVolume() error {
	var err error
	run := func() (bool, error) {
		err = r.connector.Remove(r.removeImage)
		if err == nil {
			glog.V(4).Infof("remove volume success")
			return true, nil
		}
		glog.V(4).Infof("failed to remove volume from storage : %v", err)
		return false, err
	}

	err = utilwait.Poll(r.retryInterval, (r.retryInterval * time.Duration(r.retryCount)), run)
	if err != nil {
		return fmt.Errorf("failed to remove volume from storage : %v", err)
	}
	return nil
}

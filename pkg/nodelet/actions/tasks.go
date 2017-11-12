/* Copyright (c) 2017 RioCorp Inc. */

package actions

import (
	"fmt"
	"strconv"
	"time"

	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	// dv1 "gitlab.com/rioos/beedi/pkg/apis/datacenter/v1"
	"github.com/golang/glog"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

const (
	STORAGE_POOL_CREATE = "disk_cluster_create"

	STORAGE_POOL_DELETE = "disk_cluster_delete"

	STORAGE_HANDSHAKE_CREATE = "handshake_create"

	STORAGE_HANDSHAKE_REMOVE = "handshake_remove"

	CLONE_IMAGE = "clone_image"

	CREATE_EMPTY_DISK = "create_empty_disk"
)

func (r *runtimeParams) diskClusterCreate() error {
	var connectErr error
	for i := 0; i < r.retryCount; i++ {
		connectErr = r.connector.DiskCluster()
		if connectErr == nil {
			// glog.V(4).Infof("Storage setup operation [%s]: cleaning volume %s succeeded", storageToStorageKey(stg), stg.Name)
			return nil
		} else {
			// glog.Errorf("Error finding internal deleter for volume plugin %q", plugin.GetPluginName())
			break
		}
		// Delete failed, try again after a while.
		glog.V(3).Infof("failed to delete volume : %v", connectErr)
		time.Sleep(r.retryInterval)
	}
	return fmt.Errorf("failed to delete volume : %v", connectErr)
}

func (r *runtimeParams) updateStoragePoolStatus(spool *sv1.StoragePool, condition *sv1.Condition) error {
	if condition != nil {
		r.replaceStatusCondition(spool.Status, condition)
	}
	_, err := r.aranClient.StorageV1().StoragePools().UpdateStatus(spool)
	return err
}

func (r *runtimeParams) replaceStatusCondition(status *sv1.Status, cond *sv1.Condition) {
	status.RemoveOldCondition(cond.ConditionType)
	status.Conditions = append(status.Conditions, *cond)
}

func (r *runtimeParams) updateStorageStatus(storage *sv1.Storage, condition *sv1.Condition) error {
	if condition != nil {
		r.replaceStatusCondition(storage.Status, condition)
	}
	_, err := r.aranClient.StorageV1().Storages().UpdateStatus(storage)
	return err
}

func (r *runtimeParams) updateAssemblyStatus() error {
	if r.assemblyCondition != nil {
		r.assembly.RemoveOldCondition(r.assemblyCondition.ConditionType)
		r.assembly.Status.Conditions = append(r.assembly.Status.Conditions, *r.assemblyCondition)
	}
	_, err := r.aranClient.CoreV1().Assemblys().UpdateStatus(r.assembly)
	return err
}

func (r *runtimeParams) updateAssembly() error {
	_, err := r.aranClient.CoreV1().Assemblys().Update(r.assembly)
	return err
}

func (r *runtimeParams) provideAccess(hostIPs []string) error {
	var connectErr error
	for i := 0; i < r.retryCount; i++ {
		connectErr = r.connector.GrandAccess(hostIPs)
		if connectErr == nil {
			// Delete succeeded
			// glog.V(4).Infof("Storage setup operation [%s]: cleaning volume %s succeeded", stg), stg.Name)
			return nil
		} else {
			// This is unreachable code, the volume was provisioned by an
			// internal plugin and therefore there MUST be an internal
			// plugin that deletes it.
			// glog.Errorf("Error finding internal deleter for volume plugin %q", plugin.GetPluginName())
			break
		}
		// Delete failed, try again after a while.
		glog.V(4).Infof("failed to provide access retry after (%v) nodes  %q: %v", r.retryInterval, hostIPs, connectErr)
		time.Sleep(r.retryInterval)
	}
	return fmt.Errorf("failed to delete volume : %v", connectErr)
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

func (r *runtimeParams) updateAssemblyVolume() error {
	if r.assembly.Volumes == nil {
		r.assembly.Volumes = make([]corev1.AssemblyVolume, 0)
	}
	volume := corev1.AssemblyVolume{
		VolumeTarget: r.clonedPath,
		Id:           len(r.assembly.Volumes),
		VolumeType:   r.pluginName,
	}
	r.assembly.Volumes = append(r.assembly.Volumes, volume)
	return r.updateAssembly()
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
	for i := 0; i < r.retryCount; i++ {
		vmdisk := strconv.Itoa(len(r.assembly.Volumes))
		destination, err = r.connector.Clone(r.assembly.GetImageName(), r.assembly.Id, vmdisk)
		if err == nil {
			// glog.V(4).Infof("Storage setup operation [%s]: cleaning volume %s succeeded", storageToStorageKey(stg), stg.Name)
			return destination, nil
		} else {
			// glog.Errorf("Error finding internal deleter for volume plugin %q", plugin.GetPluginName())
			break
		}
		// Delete failed, try again after a while.
		glog.V(3).Infof("failed to delete volume : %v", err)
		time.Sleep(r.retryInterval)
	}
	return destination, fmt.Errorf("failed to delete volume : %v", err)
}

/* Copyright (c) 2018 Rio Advancement Inc. */
package storlet

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/action"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilwait "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"time"
)

const (
	STORAGE_POOL_CREATE = "disk_cluster_create"

	STORAGE_POOL_DELETE = "disk_cluster_delete"

	STORAGE_HANDSHAKE_CREATE = "handshake_create"

	STORAGE_HANDSHAKE_REMOVE = "handshake_remove"
)

func (spm *StorletPoolManager) init() {
	if spm.tasks == nil {
		spm.tasks = make(map[string][]*action.Action, 0)
	}
	// storage pool tasks
	spm.tasks[STORAGE_POOL_CREATE] = []*action.Action{&makeNewConnector, &diskClusterCreate, &updateStatusStoragePool}

	// spm.tasks[STORAGE_POOL_DELETE] = []*action.Action{&makeNewDeleter,&diskClusterRemove,	&updateStatusStoragePool, &removeApiStoragePool}
}

func (shm *StorletHanshakeManager) init() {
	if shm.tasks == nil {
		shm.tasks = make(map[string][]*action.Action, 0)
	}
	// datacenter manage tasks
	shm.tasks[STORAGE_HANDSHAKE_CREATE] = []*action.Action{&makeNewConnector, &grantPoolAccessToNodes, &updateNodesConditionStatus, &updateStatusStoragePool}

}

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

func (r *runtimeParams) removeAccess(hostIPs []string) error {
	run := func() (bool, error) {
		err := r.connector.RemoveAccess(hostIPs)
		if err == nil {
			glog.V(4).Infof("Storage pool access removed successfully")
			return true, nil
		}
		glog.V(4).Infof("failed to remove access retry after (%v) nodes  %q: %v", r.retryInterval, hostIPs, err)
		return false, err
	}

	err := utilwait.Poll(r.retryInterval, (r.retryInterval * time.Duration(r.retryCount)), run)
	if err != nil {
		return fmt.Errorf("failed to remove storage pool access to nodes : %v", err)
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

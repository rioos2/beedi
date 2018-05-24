/* Copyright (c) 2018 Rio Advancement Inc. */

package actions

import (
	"fmt"
	"strconv"
	"time"

	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/apihelpers"
	corev1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
	events "gitlab.com/rioos/beedi/pkg/nodelet/events"
	bytefmt "gitlab.com/rioos/beedi/pkg/util/go-humanize"
	riovolume "gitlab.com/rioos/beedi/pkg/volume"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"regexp"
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
	err := r.connector.DiskCluster()
	if err != nil {
		return fmt.Errorf("Failed to mount disk for storage pool : %v", err)
	}
	glog.V(4).Infof("Storage pool disk mount succeeded")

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
	status.RemoveCondition(cond.Type)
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
	err := r.connector.GrandAccess(hostIPs)
	if err == nil {
		// Disk mount succeeded
		glog.V(4).Infof("Storage pool access granted successfully")
		return nil
	}
	glog.V(4).Infof("Failed to provide access  nodes  %q: %v", hostIPs, err)
	return err
}

func (r *runtimeParams) updateNodeCondition(id string, cond *corev1.NodeCondition) error {
	if node, err := r.getNode(id); err == nil {
		return r.updateNodeConditionStatus(node, cond)
	} else {
		return err
	}
}

func (r *runtimeParams) replaceNodeStatusCondition(node *corev1.Node, cond *corev1.NodeCondition) {
	node.RemoveCondition(cond.Type)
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
	cloneEventInterval := time.Duration(20 * time.Second)
	if err = r.connector.IsExist(r.cloneImage); err != nil {
		return destination, riovolume.ErrImageNotFound
	}
	assembly := &corev1.Assembly{
		ObjectMeta: metav1.ObjectMeta{Name: r.assemblyName, Account: r.accountId},
		Id:         r.assemblyId,
	}
	assembly.TypeMeta = apihelpers.TypeMeta(assembly)
	go wait.Poll(cloneEventInterval, time.Duration(20*time.Minute), func() (bool, error) {
		fmt.Printf("[VM:initializing] Trying to clone source image  %q\n", r.cloneImage)
		r.eventRecorder.Eventf(assembly, nil, corev1.EventTypeNormal, events.SourceImageCloning, "Source image %s cloning for instance %s wait until %v ", r.cloneImage, r.assemblyId, cloneEventInterval)
		if err != nil {
			return false, err
		}
		if len(destination) > 0 && err == nil {
			return true, nil
		}
		return false, nil
	})

	diskCount := strconv.Itoa(len(*r.volumes))
	destination, err = r.connector.Clone(r.cloneImage, r.assemblyId, diskCount)
	if err == nil {
		glog.V(4).Infof("Image clone success")
		return destination, nil
	}
	glog.V(4).Infof("Failed to clone image from storage : %v", err)

	return destination, fmt.Errorf("Failed to clone image from storage : %v", err)
}

func (r *runtimeParams) validateImageSize() (string, error) {
	var info riovolume.FileInfo
	var err error
	cloneEventInterval := time.Duration(2 * time.Second)

	if err = r.connector.IsExist(r.cloneImage); err != nil {
		return "", riovolume.ErrImageNotFound
	}

	err = wait.Poll(cloneEventInterval, time.Duration(10*time.Second), func() (bool, error) {
		glog.V(4).Infof("Validating image size (%s) using stat", r.cloneImage)
		info, err = r.connector.Stat(r.cloneImage)
		if err != nil {
			glog.V(4).Infof("Failed to validate the image size (%s) using stat err: [%v]", r.cloneImage, err)
			return false, err
		}
		return true, nil
	})

	if err != nil {
		glog.Errorf("Failed to stat image (%s). err: %v ", r.cloneImage, err)
		return "", err
	}
	stgBytes, _ := bytefmt.ParseBytes(r.imageSize)

	actualStorage := bytefmt.BinarySI(info.Size, bytefmt.MiB)
	if info.Size < uint64(stgBytes) {
		return r.imageSize, nil
	}
	parsedStorage := bytefmt.BinarySI(stgBytes, bytefmt.MiB)
	msg := fmt.Sprintf("Resizing source image (%s) size (%s) into (%s) ", r.cloneImage, parsedStorage, actualStorage)
	glog.Warningf(msg)
	r.imageSize = bytefmt.BinarySI(info.Size, bytefmt.MiB)
	// Event
	assembly := &corev1.Assembly{
		ObjectMeta: metav1.ObjectMeta{Name: r.assemblyName, Account: r.accountId},
		Id:         r.assemblyId,
	}
	assembly.TypeMeta = apihelpers.TypeMeta(assembly)
	r.eventRecorder.Eventf(assembly, nil, corev1.EventTypeNormal, events.UsedDefaultImageSize, msg)
	glog.Warningf("Image (%s) resize to (%s) ", r.cloneImage, r.imageSize)
	return r.imageSize, nil
}

func (r *runtimeParams) resizeVolume(path string) (string, error) {
	reg := regexp.MustCompile(`\w{0,2}$+|[\s\p{Zs}]`)
	size := reg.ReplaceAllString(r.imageSize, "")
	resize, err := r.connector.Resize(path, size)
	if err == nil {
		glog.V(4).Infof("Image (%s) in (%s) resized successfully.", path, r.imageSize)
		return resize, nil
	}

	msg := fmt.Sprintf("Failed to resize image (%s) from storage err: [%v]", path, err)
	glog.V(4).Infof(msg)
	return resize, fmt.Errorf(msg)
}

func (r *runtimeParams) removeVolume() error {
	var err error
	err = r.connector.Remove(r.removeImage)
	if err == nil {
		glog.V(4).Infof("Removed volume (%s) successfully", r.removeImage)
		return nil
	}
	msg := fmt.Sprintf("Failed to remove volume (%s) from storage err: [%v]", r.removeImage, err)
	glog.V(4).Infof(msg)
	return fmt.Errorf(msg)
}

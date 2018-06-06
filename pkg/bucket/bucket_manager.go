/* Copyright (c) 2018 Rio Advancement Inc. */

package bucket

import (
	"fmt"
	"github.com/golang/glog"
	"gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset"
	pkgutil "gitlab.com/rioos/beedi/pkg/util"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	utilwait "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/util/wait"
	"time"
)

const (
	createRetryCount    = 5
	createRetryInterval = 5 * time.Second
)

type Manager interface {
	GetUrl(string, string, string) (string, error)
	Download(string, string, string) (string, error)
}

type bucketManager struct {
	client  clientset.Interface
	outPath string
}

func NewManager(client clientset.Interface, outPath string) Manager {
	return &bucketManager{client: client, outPath: outPath}
}

func (b bucketManager) GetUrl(accountId, bucketName, fileName string) (string, error) {
	resource := v1.FormUrl(accountId, bucketName, fileName)
	bucketUrl, err := b.client.BucketV1().Buckets().GetStorageUrl(accountId, metav1.GetOptions{}, resource...)
	if err != nil {
		return "", err
	}
	return bucketUrl.Url, err
}

func (b bucketManager) Download(accountId, bucketName, fileName string) (string, error) {
	outpath := fmt.Sprintf("%s%s%s%s", b.outPath, accountId, bucketName, fileName)
	url, err := b.GetUrl(accountId, bucketName, fileName)
	if err != nil {
		return "", err
	}
	run := func() (bool, error) {
		downloadErr := b.client.CoreV1().Downloaders().WGet(url, outpath)
		downloaded, _ := pkgutil.FileExists(outpath)
		if downloadErr == nil && downloaded {
			glog.V(4).Infof("Download files [%s]: %s succeeded", fileName, outpath)
			return downloaded, nil
		}
		glog.Errorf("Error downloading image %s from %s : %v", fileName, url, downloadErr)
		return false, downloadErr
	}

	err = utilwait.Poll(createRetryInterval, (createRetryInterval * time.Duration(createRetryCount)), run)
	if err != nil {
		return outpath, fmt.Errorf("Failed to downloading file (%q)  err: %v", fileName, err)
	}
	return outpath, nil
}

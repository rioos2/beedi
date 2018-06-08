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
	"path/filepath"
	"time"
)

const (
	createRetryCount    = 5
	createRetryInterval = 5 * time.Second
)

type Manager interface {
	GetUrl(account string, opts interface{}) (*v1.BucketAccessor, error)
	Download(opts v1.DownloadOption) (string, error)
	Upload(opts v1.UploadOption) error
}

type bucketManager struct {
	client  clientset.Interface
	outPath string
}

func NewManager(client clientset.Interface, outPath string) Manager {
	return &bucketManager{client: client, outPath: outPath}
}

func (b bucketManager) GetUrl(account string, opts interface{}) (*v1.BucketAccessor, error) {
	resource := v1.FormUrl(opts)
	bucket, err := b.client.BucketV1().Buckets().GetStorageUrl(account, metav1.GetOptions{}, resource...)
	if err != nil {
		return bucket, err
	}
	return bucket, err
}

func (b bucketManager) Download(opts v1.DownloadOption) (string, error) {
	if opts.LocalDir == "" {
		opts.LocalDir = filepath.Join(b.outPath, opts.Account, opts.BucketName)
		glog.Infof("File (%s) will be store in local path (%s)", opts.LocalDir)
	}
	outpath := filepath.Join(opts.LocalDir, opts.FileName)
	bstg, err := b.GetUrl(opts.Account, opts)
	if err != nil {
		return "", err
	}
	opts.RemoteUrl = bstg.Metadata[v1.RioOSRemoteUrl]
	run := func() (bool, error) {
		downloadErr := b.client.BucketV1().Downloaders().WGet(opts)
		downloaded, _ := pkgutil.FileExists(outpath)
		if downloadErr == nil && downloaded {
			glog.V(4).Infof("Download files [%s]: %s succeeded", opts.FileName, outpath)
			return downloaded, nil
		}
		glog.Errorf("Error downloading image %s from %s : %v", opts.FileName, opts.RemoteUrl, downloadErr)
		return false, downloadErr
	}

	err = utilwait.Poll(createRetryInterval, (createRetryInterval * time.Duration(createRetryCount)), run)
	if err != nil {
		return outpath, fmt.Errorf("Failed to downloading file (%q)  err: %v", opts.FileName, err)
	}
	return outpath, nil
}

func (b bucketManager) Upload(opts v1.UploadOption) error {
	bstg, err := b.GetUrl(opts.Account, opts)
	if err != nil {
		return err
	}
	opts.RemoteUrl = bstg.Metadata[v1.RioOSRemoteUrl]
	opts.AuthHeaders = map[string]string{
		v1.RioOSBucketContentType:   bstg.Metadata[v1.RioOSBucketContentType],
		v1.RioOSBucketDate:          bstg.Metadata[v1.RioOSBucketDate],
		v1.RioOSBucketAuthorization: bstg.Metadata[v1.RioOSBucketAuthorization],
	}
	run := func() (bool, error) {
		uploadErr := b.client.BucketV1().Uploaders().Push(opts)
		if uploadErr == nil {
			glog.V(4).Infof("Upload file [%s]: %s succeeded", opts.FileName)
			return true, nil
		}
		glog.Errorf("Error uploading file (%s) from path (%s) : %v", opts.FileName, opts.LocalFilePath, uploadErr)
		return false, uploadErr
	}

	err = utilwait.Poll(createRetryInterval, (createRetryInterval * time.Duration(createRetryCount)), run)
	if err != nil {
		return fmt.Errorf("Failed to upload file (%q) err: %v", opts.FileName, err)
	}
	return nil
}

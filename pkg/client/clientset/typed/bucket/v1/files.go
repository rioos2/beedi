// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	bucketv1 "gitlab.com/rioos/beedi/pkg/apis/bucket/v1"
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
	"path/filepath"
)

// RemoteFiles has a method to return a DownloaderInterface UploaderInterface.
// A group's client should implement this interface.
type RemoteFiles interface {
	Downloaders() DownloaderInterface
	Uploaders() UploaderInterface
}

// DownloaderInterface has methods to work with Downloader resources.
type DownloaderInterface interface {
	WGet(opts bucketv1.DownloadOption) error
}

// downloaders implements DownloaderInterface
type downloaders struct {
	client rest.Interface
	ns     string
}

// newDownloaders returns a Downloader
func newDownloader(c *BucketV1Client) *downloaders {
	return &downloaders{
		client: c.RESTClient(),
	}
}

// Get takes name of the assembly, and returns the corresponding assembly object, and an error if there is any.
func (c *downloaders) WGet(opts bucketv1.DownloadOption) (err error) {
	err = c.client.Get().
		WGet(opts.RemoteUrl, filepath.Join(opts.LocalDir, opts.FileName))
	return
}

// downloaders implements UploaderInterface
type uploaders struct {
	client rest.Interface
}

// UploaderInterface has methods to work with Upload resources.
type UploaderInterface interface {
	Push(opt bucketv1.UploadOption) error
}

// newDownloaders returns a Uploader
func newUploader(c *BucketV1Client) *uploaders {
	return &uploaders{
		client: c.RESTClient(),
	}
}

// Get takes name of the assembly, and returns the corresponding assembly object, and an error if there is any.
func (c *uploaders) Push(opts bucketv1.UploadOption) (err error) {
	err = c.client.Put().
		SetHeaders(opts.AuthHeaders).
		Multipart(opts.LocalFilePath).
		Push(opts.RemoteUrl)
	return
}

// Copyright (c) 2018 Rio Advancement Inc.

package v1

import (
	rest "gitlab.com/rioos/beedi/pkg/client/rest"
)

// DownloadersGetter has a method to return a DownloaderInterface.
// A group's client should implement this interface.
type DownloadersGetter interface {
	Downloaders() DownloaderInterface
}

// DownloaderInterface has methods to work with Downloader resources.
type DownloaderInterface interface {
	WGet(name, path string) error
}

// downloaders implements DownloaderInterface
type downloaders struct {
	client rest.Interface
	ns     string
}

// newDownloaders returns a Downloader
func newDownloader(c *CoreV1Client) *downloaders {
	return &downloaders{
		client: c.RESTClient(),
	}
}

// Get takes name of the assembly, and returns the corresponding assembly object, and an error if there is any.
func (c *downloaders) WGet(url, path string) (err error) {
	err = c.client.Get().
		WGet(url, path)
	return
}

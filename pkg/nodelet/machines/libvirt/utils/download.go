/* Copyright (c) 2018 Rio Advancement Inc. */

package utils

import (
	"fmt"
	"io"
	"io/ioutil"
	"net/http"

	"github.com/golang/glog"
)

// Downloader is an interface for downloading files from web
type Downloader interface {
	// DownloadFile downloads the specified file and returns path
	// to it
	DownloadFile(location string) (string, error)
}

type defaultDownloader struct {
	protocol string
}

// NewDownloader returns the default downloader for 'protocol'.
// The default downloader downloads a file via an URL constructed as
// 'protocol://location' and saves it in temporary file in default
// system directory for temporary files
func NewDownloader(protocol string) Downloader {
	return &defaultDownloader{protocol}
}

func (d *defaultDownloader) DownloadFile(location string) (string, error) {
	url := fmt.Sprintf("%s://%s", d.protocol, location)

	tempFile, err := ioutil.TempFile("", "virtlet_")
	if err != nil {
		return "", err
	}
	defer tempFile.Close()

	glog.V(2).Infof("Start downloading %s", url)

	resp, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	_, err = io.Copy(tempFile, resp.Body)
	if err != nil {
		return "", err
	}
	glog.V(2).Infof("Data from url %s saved in %s", url, tempFile.Name())
	return tempFile.Name(), nil
}

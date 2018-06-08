/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import ()

func FormUrl(opt interface{}) (resources []string) {
	switch t := opt.(type) {
	case UploadOption:
		resources = []string{"buckets", t.BucketName, "files", t.FileName, "upload"}
	case DownloadOption:
		resources = []string{"buckets", t.BucketName, "files", t.FileName, "download"}
	}
	return
}

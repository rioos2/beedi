/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import ()

func FormUrl(accountId, bucketName, fileName string) []string {
	resource := []string{"buckets", bucketName, "files", fileName, "download"}
	return resource
}

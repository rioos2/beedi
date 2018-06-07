/* Copyright (c) 2018 Rio Advancement Inc. */

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

type Bucket struct {
	metav1.TypeMeta `json:"type_meta"`

	metav1.ObjectMeta `json:"object_meta"`

	Id string `json:"id"`

	Metadata map[string]string `json:"metadata"`
}

// BucketList is the whole list of all Buckets which have been uploaded in openio-s3.
type BucketList struct {
	metav1.TypeMeta `json:",inline"`

	metav1.ListMeta `json:"metadata,omitempty"`

	Items []Bucket `json:"items,omitempty"`
}

type BucketStorage struct {
	metav1.TypeMeta `json:",inline"`

	Url string `json:"url,omitempty"`
}

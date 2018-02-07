// Copyright (c) 2018 Rio Advancement Inc.

package meta

import (
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1/unstructured"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
)

// InterfacesForUnstructured returns VersionInterfaces suitable for
// dealing with unstructured.Unstructured objects.
func InterfacesForUnstructured(schema.GroupVersion) (*VersionInterfaces, error) {
	return &VersionInterfaces{
		ObjectConvertor:  &unstructured.UnstructuredObjectConverter{},
		MetadataAccessor: NewAccessor(),
	}, nil
}

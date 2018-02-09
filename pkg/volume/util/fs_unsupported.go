// +build !linux,!darwin

/* Copyright (c) 2018 Rio Advancement Inc. */

package util

import (
	"fmt"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/resource"
)

// FSInfo unsupported returns 0 values for available and capacity and an error.
func FsInfo(path string) (int64, int64, int64, int64, int64, int64, error) {
	return 0, 0, 0, 0, 0, 0, fmt.Errorf("FsInfo not supported for this build.")
}

func Du(path string) (*resource.Quantity, error) {
	return nil, fmt.Errorf("Du not supported for this build.")
}

func Find(path string) (int64, error) {
	return 0, fmt.Errorf("Find not supported for this build.")
}

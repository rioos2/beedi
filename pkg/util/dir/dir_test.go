/* Copyright (c) 2018 Rio Advancement Inc. */

package dir

import (
	"testing"
)

func TestCopyDirFail(t *testing.T) {
	err := CopyDir("/var/tmp/rioos/dir1", "/var/tmp/rioos/dir2")
	if err == nil {
		t.Fatal("error copy directory :", err)
	}
}

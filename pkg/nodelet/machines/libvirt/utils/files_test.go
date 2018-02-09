/* Copyright (c) 2018 Rio Advancement Inc. */

package utils

/*
import (
	"io/ioutil"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	testutils "gitlab.com/rioos/beedi/pkg/nodelet/machine/utils/testing"
)

func TestFileUtils(t *testing.T) {
	tmpDir, err := ioutil.TempDir("", "genisoimage-test")
	if err != nil {
		t.Fatalf("ioutil.TempDir(): %v", err)
	}
	defer os.RemoveAll(tmpDir)

	if err := WriteFiles(tmpDir, map[string][]byte{
		"image.cd/file1.txt":       []byte("foo"),
		"image.cd/anotherfile.txt": []byte("bar"),
	}); err != nil {
		t.Fatalf("WriteFiles(): %v", err)
	}

	isoPath := filepath.Join(tmpDir, "image.iso")
	srcPath := filepath.Join(tmpDir, "image.cd")
	if err := GenIsoImage(isoPath, "isoimage", srcPath); err != nil {
		t.Fatalf("GenIsoImage(): %v", err)
	}

	m, err := testutils.IsoToMap(isoPath)
	if err != nil {
		t.Fatalf("IsoToMap(): %v", err)
	}
	expectedFiles := map[string]interface{}{
		"file1.txt":       "foo",
		"anotherfile.txt": "bar",
	}
	if !reflect.DeepEqual(m, expectedFiles) {
		t.Errorf("bad iso content: %#v instead of %#v", m, expectedFiles)
	}
}
*/

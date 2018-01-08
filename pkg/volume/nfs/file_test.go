package nfs

import (
	"testing"
)

const (
	testpath = "/var/tmp/test-file"
)

func TestReadLines(t *testing.T) {
	//  path := "/home/vijay/exports"
   _, err := readLines(testpath)
	 if err != nil {
		 t.Fatal("error reading files expected nil got :",err)
	 }
}

// writeLines writes the lines to the given file.
func TestWriteLines(t *testing.T) {
	 lines := []string{"hello", "welcome", "rioos", "digital","cloud"}
	err := writeLines(lines, testpath)
	if err != nil {
		t.Fatal("error write files expected nil got :",err)
	}
}

func TestRemoveString(t *testing.T)  {
		 lines := []string{"hello", "welcome", "rioos", "digital","cloud"}
		 newLines, err := removeString(lines, 4)
		 if err != nil {
	 		t.Fatal("error remove string from slice expected nil got :",err)
	 	}
		if len(newLines) != (len(lines)-1) {
			t.Fatal("error remove string from slice expected len :",len(lines)-1, " got :",len(newLines))
		}
}

func TestAppendStringToFile(t *testing.T) {
	 err := appendStringToFile(testpath,"and bloxkchain")
	if err != nil {
	 t.Fatal("error remove string from slice expected nil got :",err)
 }
}

func TestRemoveStringFromFile(t *testing.T) {
	TestWriteLines(t)
  err := removeStringFromFile(path, "/var/lib/rioos/storages/nfs/856945707184046080")
	if err != nil {
	 t.Fatal("error remove string from slice expected nil got :",err)
 }
}

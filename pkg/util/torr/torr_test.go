/* Copyright (c) 2017 RioCorp Inc. */

package torr

import (
  "testing"
)

func createTestTar(base string, paths []string) error {
  return nil
}

func TestUntarSuccess(t *testing.T) {
  testTar := "/var/tmp/rioos/test2.tar.gz"
   tor := NewTorr(testTar, "/var/tmp/rioos/2548-ad")
   err := tor.Untar()
  //  if err != nil {
  //    t.Fatal("failed to untar : ",err)
  //  }
   t.Fatal("failed to untar : ",err)

}


func TestUntarFailBaseEmpty(t *testing.T) {
  testTar := "/var/tmp/rioos/test.tar.gz"
   tor := NewTorr(testTar, "")
   err := tor.Untar()
   if err != nil {
     t.Fatal("err should not to be nil but got: ",err)
   }
}

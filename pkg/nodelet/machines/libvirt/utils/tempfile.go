/* Copyright (c) 2017 RioCorp Inc. */

package utils

import (
	"io/ioutil"
	"os"
)

func Tempfile() (string, error) {
	f, err := ioutil.TempFile("", "virtlet-test-")
	if err != nil {
		return "", err
	}

	f.Close()
	os.Remove(f.Name())

	return f.Name(), nil
}

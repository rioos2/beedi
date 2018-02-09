// +build !linux

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

// Reads the job configuration from file or a directory of files.
package config

import "errors"

func (s *sourceFile) watch() error {
	return errors.New("source file is unsupported in this build")
}

// +build !linux

/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package util

func GetPids(cgroupPath string) ([]int, error) {
	return nil, nil
}

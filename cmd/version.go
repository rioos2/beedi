// Copyright (c) 2018 Rio Advancement Inc.

package cmd

import (
	"fmt"
	vers "gitlab.com/rioos/beedi/pkg/version"
	"io/ioutil"
	"os"
	"path/filepath"
	"strings"
)

func Set(pkg, commit, date string) {
	pwd, err := os.Getwd()
	if err != nil {
		fmt.Printf("\n%s", err)
		os.Exit(1)
	}
	buff, err := ioutil.ReadFile(filepath.Join(pwd, "VERSION"))
	if err != nil {
		fmt.Printf("\n%s", err)
		os.Exit(1)
	}
	vers.Set(strings.TrimSpace(string(buff)), pkg, commit, date)
}

/* Copyright (c) 2018 Rio Advancement Inc. */

package utils

import "github.com/davecgh/go-spew/spew"

func init() {
	// Make spew output more readable for k8s runtime API objects
	spew.Config.DisableMethods = true
	spew.Config.DisablePointerMethods = true
}

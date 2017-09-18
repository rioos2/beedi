/* Copyright (c) 2017 RioCorp Inc. */

package utils

import "github.com/davecgh/go-spew/spew"

func init() {
	// Make spew output more readable for k8s runtime API objects
	spew.Config.DisableMethods = true
	spew.Config.DisablePointerMethods = true
}

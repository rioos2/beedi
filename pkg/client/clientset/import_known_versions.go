// Copyright (c) 2018 Rio Advancement Inc.

package clientset

// These imports are the API groups the client will support.
import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/api"
	_ "gitlab.com/rioos/beedi/pkg/api/install"
)

func init() {
	if missingVersions := api.Registry.ValidateEnvRequestedVersions(); len(missingVersions) != 0 {
		panic(fmt.Sprintf("RIO_API_VERSIONS contains versions that are not installed: %q.", missingVersions))
	}
}

// Copyright (c) 2017 RioCorp Inc.

package clientset

// These imports are the API groups the client will support.
import (
	"fmt"

	"gitlab.com/rioos/beedi/pkg/api"
	_ "gitlab.com/rioos/beedi/pkg/api/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/apps/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/authentication/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/authorization/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/autoscaling/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/batch/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/certificates/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/extensions/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/policy/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/rbac/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/settings/install"
	_ "gitlab.com/rioos/beedi/pkg/apis/storage/install"
)

func init() {
	if missingVersions := api.Registry.ValidateEnvRequestedVersions(); len(missingVersions) != 0 {
		panic(fmt.Sprintf("KUBE_API_VERSIONS contains versions that are not installed: %q.", missingVersions))
	}
}

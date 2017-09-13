package virtruntime

import (
  "k8s.io/api/core/v1"
)


// Assembly must not be nil.
func IsHostNetworkAssembly(assembly *v1.Assembly) bool {
	return false
}

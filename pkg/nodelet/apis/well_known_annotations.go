// Copyright (c) 2018 Rio Advancement Inc.

package apis

const (
	// When nodelet is started with the "external" cloud provider, then
	// it sets this annotation on the node to denote an ip address set from the
	// cmd line flag. This ip is verified with the cloudprovider as valid by
	// the cloud-controller-manager
	AnnotationProvidedIPAddr = "alpha.rioos.sh/provided-node-ip"
)

// Copyright (c) 2018 Rio Advancement Inc.

package runtime

// This file contains all constants defined in CRI.

// Required runtime condition type.
const (
	// RuntimeReady means the runtime is up and ready to accept basic containers.
	RuntimeReady = "RuntimeReady"
	// NetworkReady means the runtime network is up and ready to accept containers which require network.
	NetworkReady = "NetworkReady"

	RioosContainerNetwork     = "rioos:container:network"
	RioosCotainerGateway      = "rioos:container:gateway"
	RioosContainerIPAddress   = "rioos:container:ipaddress"
	RioosContainerIPPrefixLen = "rioos:container:ipprefixlen"
)

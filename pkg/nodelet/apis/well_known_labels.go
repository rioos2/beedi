// Copyright (c) 2017 RioCorp Inc.

package apis

const (
	LabelHostname          = "rioos.io/hostname"
	LabelZoneFailureDomain = "failure-domain.beta.rioos.io/zone"
	LabelZoneRegion        = "failure-domain.beta.rioos.io/region"

	LabelInstanceType = "beta.rioos.io/instance-type"

	LabelOS   = "beta.rioos.io/os"
	LabelArch = "beta.rioos.io/arch"
)

// When the --failure-domains scheduler flag is not specified,
// DefaultFailureDomains defines the set of label keys used when TopologyKey is empty in PreferredDuringScheduling anti-affinity.
var DefaultFailureDomains string = LabelHostname + "," + LabelZoneFailureDomain + "," + LabelZoneRegion

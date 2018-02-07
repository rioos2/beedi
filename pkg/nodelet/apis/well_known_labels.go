// Copyright (c) 2018 Rio Advancement Inc.

package apis

const (
	LabelHostname          = "rioos.sh/hostname"
	LabelZoneFailureDomain = "failure-domain.beta.rioos.sh/zone"
	LabelZoneRegion        = "failure-domain.beta.rioos.sh/region"

	LabelInstanceType = "beta.rioos.sh/instance-type"

	LabelOS   = "beta.rioos.sh/os"
	LabelArch = "beta.rioos.sh/arch"
)

// When the --failure-domains scheduler flag is not specified,
// DefaultFailureDomains defines the set of label keys used when TopologyKey is empty in PreferredDuringScheduling anti-affinity.
var DefaultFailureDomains string = LabelHostname + "," + LabelZoneFailureDomain + "," + LabelZoneRegion

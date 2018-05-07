// Copyright (c) 2018 Rio Advancement Inc.

package ports

const (
	// ProxyStatusPort is the default port for the proxy metrics server.
	// May be overridden by a flag at startup.
	ProxyStatusPort = 10249
	// NodeletPort is the default port for the nodelet server on each host machine.
	// May be overridden by a flag at startup.
	NodeletPort = 10250
	// SchedulerPort is the default port for the scheduler status server.
	// May be overridden by a flag at startup.
	SchedulerPort = 10251
	// ControllerManagerPort is the default port for the controller manager status server.
	// May be overridden by a flag at startup.
	ControllerManagerPort = 10252
	// CloudControllerManagerPort is the default port for the cloud controller manager server.
	// This value may be overriden by a flag at startup.
	CloudControllerManagerPort = 10253
	// NodeletReadOnlyPort exposes basic read-only services from the nodelet.
	// May be overridden by a flag at startup.
	// This is necessary for heapster to collect monitoring stats from the nodelet
	// until heapster can transition to using the SSL endpoint.
	// TODO(roberthbailey): Remove this once we have a better solution for heapster.

	NodeletCadvisorPort = 10254

	NodeletReadOnlyPort = 10255
	// ProxyHealthzPort is the default port for the proxy healthz server.
	// May be overridden by a flag at startup.
	ProxyHealthzPort = 10256
	// GulpdPort is the default port for the controller manager status server.
	// May be overridden by a flag at startup.
	GulpdPort = 10257
	// StorletPort is the default port for the storlet manager status server.
	// May be overridden by a flag at startup.
	StorletPort = 10259

	StorletCadvisorPort = 10260
)

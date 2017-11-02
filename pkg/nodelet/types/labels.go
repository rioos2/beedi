// Copyright (c) 2017 RioCorp Inc.

package types

const (
	RioosPodNameLabel       = "io.rioos.pod.name"
	RioosPodNamespaceLabel  = "io.rioos.pod.namespace"
	RioosPodUIDLabel        = "io.rioos.pod.uid"
	RioosContainerNameLabel = "io.rioos.container.name"
)

func GetContainerName(labels map[string]string) string {
	return labels[RioosContainerNameLabel]
}

func GetPodName(labels map[string]string) string {
	return labels[RioosPodNameLabel]
}

func GetPodUID(labels map[string]string) string {
	return labels[RioosPodUIDLabel]
}

func GetPodNamespace(labels map[string]string) string {
	return labels[RioosPodNamespaceLabel]
}

const (
	RioOSAssemblyNameLabel      = "io.rioos.assembly.name"
	RioOSAssemblyNamespaceLabel = "io.rioos.assembly.namespace"
	RioOSAssemblyUIDLabel       = "io.rioos.assembly.uid"
	RioOSInstanceNameLabel      = "io.rioos.instance.name"
)

func GetInstanceName(labels map[string]string) string {
	return labels[RioOSInstanceNameLabel]
}

func GetAssemblyName(labels map[string]string) string {
	return labels[RioOSAssemblyNameLabel]
}

func GetAssemblyUID(labels map[string]string) string {
	return labels[RioOSAssemblyUIDLabel]
}

func GetAssemblyNamespace(labels map[string]string) string {
	return labels[RioOSAssemblyNamespaceLabel]
}

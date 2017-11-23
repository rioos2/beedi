// Copyright (c) 2017 RioCorp Inc.

package types

const (
	RioosAssemblyNameLabel       = "io.rioos.assembly.name"
	RioosAssemblyNamespaceLabel  = "io.rioos.assembly.namespace"
	RioosAssemblyUIDLabel        = "io.rioos.assembly.uid"
	RioosContainerNameLabel      = "io.rioos.container.name"
	RioosAssemblyFactoryUIDLabel = "io.rioos.assemblyfactory.uid"
)

func GetContainerName(labels map[string]string) string {
	return labels[RioosContainerNameLabel]
}

func GetPodName(labels map[string]string) string {
	return labels[RioosAssemblyNameLabel]
}

func GetPodUID(labels map[string]string) string {
	return labels[RioosAssemblyUIDLabel]
}

func GetPodNamespace(labels map[string]string) string {
	return labels[RioosAssemblyNamespaceLabel]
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

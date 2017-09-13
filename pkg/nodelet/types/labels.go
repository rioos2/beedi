// Copyright (c) 2017 RioCorp Inc.

package types

const (
	KubernetesPodNameLabel       = "io.kubernetes.pod.name"
	KubernetesPodNamespaceLabel  = "io.kubernetes.pod.namespace"
	KubernetesPodUIDLabel        = "io.kubernetes.pod.uid"
	KubernetesContainerNameLabel = "io.kubernetes.container.name"
)

func GetContainerName(labels map[string]string) string {
	return labels[KubernetesContainerNameLabel]
}

func GetPodName(labels map[string]string) string {
	return labels[KubernetesPodNameLabel]
}

func GetPodUID(labels map[string]string) string {
	return labels[KubernetesPodUIDLabel]
}

func GetPodNamespace(labels map[string]string) string {
	return labels[KubernetesPodNamespaceLabel]
}

const (
	RioOSAssemblyNameLabel       = "io.rioos.assembly.name"
	RioOSAssemblyNamespaceLabel  = "io.rioos.assembly.namespace"
	RioOSAssemblyUIDLabel        = "io.rioos.assembly.uid"
	RioOSInstanceNameLabel = "io.rioos.instance.name"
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

// Copyright (c) 2018 Rio Advancement Inc.

package types

const (
	RioosAssemblyNameLabel       = "rioos_assembly_id"
	RioosAssemblyAccountLabel    = "rioos_sh_assembly_namespace"
	RioosAssemblyUIDLabel        = "rioos_sh_assembly_uid"
	RioosContainerNameLabel      = "rioos_sh_container_name"
	RioosAssemblyFactoryUIDLabel = "rioos_assemblyfactory_id"
	RioosAssemblyUID             = "RIOOS_SH_ASSEMBLY_ID"
	RioosAccountUID              = "RIOOS_SH_ACCOUNT_ID"
	RioosAssemblyName            = "RIOOS_SH_ASSEMBLY"
	RioosAssemblyNamespace       = "ASSEMBLY_ORIGIN"
	RioosNetworkDNS              = "_DNS"
	RioosHostName                = "SET_HOSTNAME"
	RioosNetworkGatewaySuffix    = "_GATEWAY"
	RioosNetworkGateway6Suffix   = "_GATEWAY6"
	RioosNetworkInterfacePrefix  = "ETH"
	RioosNetworkSubnetSuffix     = "_MAC"
	RioosNetworkMacSuffix        = "_MAC"
	RioosNetworkNetmaskSuffix    = "_MASK"
	RioosNetworkIP4Suffix        = "_IP"
	RioosNetworkIP6Suffix        = "_IP6"
	RioosCloudInitFile           = "FILES"
	RioosNetwork                 = "NETWORK"
	RioosNodeName                = "NODE_NAME"

	RioosInstanceTotalNetwork = "rioos:instance:network:count"
	RioOSInstanceBridgeName   = "rioos:instance:bridge::name"
	RioOSInstanceBridgeType   = "rioos:instance:bridge::type"
	RioOSMachineMacAddr       = "rioos:machine:mca::addr"
)

// NETWORK='YES'
// NODE_NAME='dns'
// SET_HOSTNAME='dns'
// ETH0_CONTEXT_FORCE_IPV4=''
// ETH0_DNS='8.8.8.8 8.8.4.4'
// ETH0_GATEWAY='198.168.2.1'
// ETH0_GATEWAY6=''
// ETH0_IP='192.168.2.51'
// ETH0_IP6=''
// ETH0_IP6_PREFIX_LENGTH=''
// ETH0_IP6_ULA=''
// ETH0_MAC='02:00:c0:a8:02:33'
// ETH0_MASK='255.255.252.0'
// ETH0_MTU=''
// ETH0_NETWORK=''
// ETH0_SEARCH_DOMAIN=''
// ETH0_VLAN_ID=''
// ETH0_VROUTER_IP=''
// ETH0_VROUTER_IP6=''
// ETH0_VROUTER_MANAGEMENT=''
// FILES='/megam/init.sh'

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
	return labels[RioosAssemblyAccountLabel]
}

const (
	RioOSAssemblyNameLabel      = "rioos_sh_assembly_name"
	RioOSAssemblyNamespaceLabel = "rioos_sh_assembly_namespace"
	RioOSAssemblyUIDLabel       = "rioos_sh_assembly_uid"
	RioOSInstanceNameLabel      = "rioos_sh_instance_name"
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

func GetAssemblyAccount(labels map[string]string) string {
	return labels[RioosAssemblyAccountLabel]
}

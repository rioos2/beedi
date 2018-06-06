package v1

const (
	RioosSecretTrustedKey = "trusted_key"
	RioosRSAPublicKey     = "rioos_sh/ssh_pubkey"
	RioosRSAPrivateKey    = "rioos_sh/ssh_privatekey"
	RioOSSecurityDefault  = "default"
	PrivateKeyFile        = "id_rsa"
	PublicKeyFile         = "id_rsa.pub"

	CONTAINER_HOST_PORT        = "rioos_sh_host_port"
	CONTAINER_PORT             = "rioos_sh_container_port"
	RioosMachineVNCPort        = "rioos_sh_vnc_port"
	RioosMachineVNCProtocal    = "rioos_sh_vnc_protocal"
	RioosMachineVNCHost        = "rioos_sh_vnc_host"
	RioosStorageInternalDevice = "rioos_sh_storage_internal-device"
	PlanProviderName           = "rioos_sh_instance_providedby"
	CONTAINER_IMAGE            = "rioos_sh_container_image_name"
	RioOSImageExtension        = "rioos_sh_image_extension"
	RioosInstanceID            = "rioos_sh_instance_id"
	RioosAssemblyNode          = "rioos_sh_scheduled_node"
	RioosAssemblyStorageType   = "rioos_sh_storage_type"
	RioosDistroDiskDriver      = "rioos_sh_disk_dirver"
	USER_EMAIL                 = "RIOOS_SH_EMAIL"
	USER_PASSWORD              = "RIOOS_SH_PASSWORD"
	USER_SECRET                = "RIOOS_SH_AGENT_SECRET"
	SYNC_JOB_ANNOTATIONS       = "rioos_sh_syncjob"
	RioosServiceNode           = "rioos_sh_scheduled_node"
	RioosAssemblyCPUMetrics    = "container_cpu_user_seconds_total"
	RioosApplicationJob        = "rioos_sh_containers"
	RioosAccountId             = "rioos_sh_account_id"
	RioosMachineJob            = "rioos_sh_machines"
	RioosCephSecretId          = "rioos_sh_ceph_secret_id"

	// Labels used for Loadbalance container
	RioosLBImageName          = "rioos_sh_loadbalancer_imagename"
	RioosLBImageCategory      = "rioos_sh_loadbalancer_imagein"
	RioosLBContainerCPU       = "rioos_sh_loadbalancer_cpu"
	RioosLBContainerMemory    = "rioos_sh_loadbalancer_memory"
	RioosLBContainerDisk      = "rioos_sh_loadbalancer_disk"
	RioosServiceInstanceId    = "rioos_sh_service_instance_id"
	RioOSMarketImageExtension = "rioos_sh_market_image_extension"

	DefaultAPIVersion = "v1"
	//AssemblyFailure some standard reasons
	NetworkReady               = "Ready"
	NetworkFull                = "selected subnet full"
	CloningFailed              = "failed while pull source image"
	StorageUnavailable         = "selected storage full"
	FailedReschedule           = "StartRescheudle"
	FailureReschedule          = "rescheduling assembly cause of failure"
	InsufficientResource       = "InsufficientResource"
	NoNodesAvailable           = "NodeUnavailable"
	AssemblyInfraContainerName = "ASSEMBLY"
	RepositoryToken            = "rioos_sh_git_repository_token"
	RepositoryUserName         = "rioos_sh_git_repository_username"

	RioOSBlockChainNetwork = "rioos_sh_blockchain_network"
	RioOSFabric            = "fabric"
	RioOSEtherium          = "etherium"

	RioOSContainer  = "container"
	RioOSMachine    = "machine"
	RioOSBlockchain = "blockchain"

	KindAssemblyFactory = "AssemblyFactory"
	KindPlanFactory     = "PlanFactory"
	KindAssembly        = "Assembly"
	KindService         = "Service"
	NetworkFullReason   = "Ip not available"
	NoOperation         = "rioos_sh/noop"
)

var BlockchainNetworks = []string{RioOSFabric, RioOSEtherium}
var PlanCategories = []string{RioOSContainer, RioOSMachine, RioOSBlockchain}

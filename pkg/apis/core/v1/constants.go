package v1

const (
	RioosMachineVNCPort     = "rioos_machine_vnc_port"
	RioosMachineVNCProtocal = "rioos_machine_vnc_protocal"
	RioosMachineVNCHost     = "rioos_machine_vnc_host"

	RioosSecreteTrustedKey     = "trusted_key"
	RioosRSAPublicKey          = "rsa_pub"
	RioosRSAPrivateKey         = "rsa_pri"
	RioOSSecurtyDefault        = "default"
	RioosStorageInternalDevice = "rioos:storage:internal:device"

	CONTAINER_HOST_PORT      = "http.host.port"
	CONTAINER_PORT           = "http.container.port"
	PlanProviderName         = "digital:rioos:instance::provided_by"
	PlanVersion              = "version"
	RioOSImageExtention      = "digital:rioos:image::extention"
	CONTAINER_IMAGE          = "digital:rioos:container_image::name"
	RioosInstanceID          = "digital:rioos:instance:id"
	RioosAssemblyNode        = "digital:rioos:scheduled::node"
	RioosAssemblyStorageType = "digital:rioos:storage::type"
	RioosDistroDiskDriver    = "digital:rioos:disk:dirver"

	//AssemblyFailure some standard reasons
	NetworkFull        = "selected subnet full"
	CloningFailed      = "failed while pull source image"
	StorageUnavailable = "selected storage full"
	FailureReschedule  = "rescheduling asssembly cause of failure"
)

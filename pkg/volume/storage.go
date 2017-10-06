package volume

// Provisioner is an interface that creates templates for PersistentVolumes
// and can create the volume as a new resource in the infrastructure provider.
type Connector interface {
	// Provision creates the resource by allocating the underlying volume in a
	// storage system. This method should block until completion and returns
	// PersistentVolume representing the created storage resource.
	Connect() (bool , error)

  // NewConnector creates a new volume.Mounter from an API specification.
  // Ownership of the spec pointer in *not* transferred.
  // - spec: The v1.Volume spec
  // - pod: The enclosing pod
  Clone(source, dest, id string) (string, error)

	IsExist(source string) error

	DiskCluster() error
	// 
	// CanSupportServer() bool
	//
	// CanSupportClient() bool

	GrandAccess(host string) error
}


// Provisioner is an interface that creates templates for PersistentVolumes
// and can create the volume as a new resource in the infrastructure provider.
type Cloner interface {
	// Provision creates the resource by allocating the underlying volume in a
	// storage system. This method should block until completion and returns
	// PersistentVolume representing the created storage resource.
	Clone(source, dest string) (bool, error)

  // NewConnector creates a new volume.Mounter from an API specification.
  // Ownership of the spec pointer in *not* transferred.
  // - spec: The v1.Volume spec
  // - pod: The enclosing pod

}

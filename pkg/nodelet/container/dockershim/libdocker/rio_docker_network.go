
package libdocker

import (
  dockertypes "github.com/docker/engine-api/types"
)


func (d *rioDockerClient) ListNetwork(options dockertypes.NetworkListOptions) ([]dockertypes.NetworkResource, error) {
	ctx, cancel := d.getTimeoutContext()
	defer cancel()
	containers, err := d.client.NetworkList(ctx, options)
	if ctxErr := contextError(ctx); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, err
	}
	return containers, nil
}

func (d *rioDockerClient) CreateNetwork(name string, opts dockertypes.NetworkCreate) (*dockertypes.NetworkCreateResponse, error) {
	ctx, cancel := d.getTimeoutContext()
	defer cancel()
	createResp, err := d.client.NetworkCreate(ctx, name, opts)
	if ctxErr := contextError(ctx); ctxErr != nil {
		return nil, ctxErr
	}
	if err != nil {
		return nil, err
	}
	return &createResp, nil
}

func (d *rioDockerClient) RemoveNetwork(networkID string) error {
	ctx, cancel := d.getTimeoutContext()
	defer cancel()

	err := d.client.NetworkRemove(ctx, networkID)
	if ctxErr := contextError(ctx); ctxErr != nil {
		return ctxErr
	}
	if err != nil {
		return err
	}
	return nil
}


// func (d *rioDockerClient) InspectNetwork(id string) (*dockertypes.ContainerJSON, error) {
// 	ctx, cancel := d.getTimeoutContext()
// 	defer cancel()
// 	containerJSON, err := d.client.NetworkInspect(ctx, id)
// 	if ctxErr := contextError(ctx); ctxErr != nil {
// 		return nil, ctxErr
// 	}
// 	if err != nil {
// 		return nil, err
// 	}
// 	return &containerJSON, nil
// }

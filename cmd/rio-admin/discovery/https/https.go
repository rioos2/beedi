/*
Copyright (c) 2018 Rio Advancement Inc.
*/

package https

import (
	"io/ioutil"
	"net/http"

	"gitlab.com/rioos/beedi/cmd/rio-admin/discovery/file"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
	clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
)

// RetrieveValidatedClusterInfo connects to the API Server and makes sure it can talk
// securely to the API Server using the provided CA cert and
// optionally refreshes the cluster-info information from the cluster-info ConfigMap
func RetrieveValidatedClusterInfo(httpsURL string) (*clientcmdapi.Cluster, error) {
	response, err := http.Get(httpsURL)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()

	rioconfig, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return nil, err
	}

	clusterinfo, err := clientcmd.Load(rioconfig)
	if err != nil {
		return nil, err
	}
	return file.ValidateClusterInfo(clusterinfo)
}

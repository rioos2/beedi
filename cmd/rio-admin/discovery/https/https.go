/*
Copyright 2016 The RioOS Authors.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package https

import (
	"io/ioutil"
	"net/http"

	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"
	clientcmdapi "gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd/api"
	"gitlab.com/rioos/beedi/cmd/rio-admin/discovery/file"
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

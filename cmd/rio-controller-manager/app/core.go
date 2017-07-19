/*
Copyright 2017 The Rioos Authors.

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

// Package app implements a server that runs a set of active
// components.  This includes replication controllers, service endpoints and
// nodes.
//
package app

// import (
// 	"fmt"
//
// 	"k8s.io/api/core/v1"
// 	"k8s.io/client-go/dynamic"
// 	"gitlab.com/rioos/beedi/pkg/api"
// 	 "gitlab.com/rioos/beedi/pkg/client/clientset_generated/clientset"
// 	 namespacecontroller "gitlab.com/rioos/beedi/pkg/controller/namespace"
// )
//

// func startNamespaceController(ctx ControllerContext) (bool, error) {
// 	// TODO: should use a dynamic RESTMapper built from the discovery results.
// 	restMapper := api.Registry.RESTMapper()
//
// 	// the namespace cleanup controller is very chatty.  It makes lots of discovery calls and then it makes lots of delete calls
// 	// the ratelimiter negatively affects its speed.  Deleting 100 total items in a namespace (that's only a few of each resource
// 	// including events), takes ~10 seconds by default.
// 	nsKubeconfig := ctx.ClientBuilder.ConfigOrDie("namespace-controller")
// 	nsKubeconfig.QPS *= 10
// 	nsKubeconfig.Burst *= 10
// 	namespaceKubeClient := clientset.NewForConfigOrDie(nsKubeconfig)
// 	namespaceClientPool := dynamic.NewClientPool(nsKubeconfig, restMapper, dynamic.LegacyAPIPathResolverFunc)
//
// 	discoverResourcesFn := namespaceKubeClient.Discovery().ServerPreferredNamespacedResources
//
// 	namespaceController := namespacecontroller.NewNamespaceController(
// 		namespaceKubeClient,
// 		namespaceClientPool,
// 		discoverResourcesFn,
// 		ctx.InformerFactory.Core().V1().Namespaces(),
// 		ctx.Options.NamespaceSyncPeriod.Duration,
// 		v1.FinalizerKubernetes,
// 	)
// 	go namespaceController.Run(int(ctx.Options.ConcurrentNamespaceSyncs), ctx.Stop)
//
// 	return true, nil
// }

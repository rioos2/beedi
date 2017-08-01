package app

import (
	// "gitlab.com/rioos/beedi/pkg/controller/deployment"
 "gitlab.com/rioos/beedi/pkg/controller/replicaset"
 "gitlab.com/rioos/beedi/pkg/controller/assemblycreate"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

// func startDeploymentController(ctx ControllerContext) (bool, error) {
// 	if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1beta1", Resource: "deployments"}] {
// 		return false, nil
// 	}
// 	go deployment.NewDeploymentController(
// 		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
// 		ctx.InformerFactory.Core().V1().Assemblys(),
// 		ctx.ClientBuilder.ClientOrDie("deployment-controller"),
// 	).Run(int(ctx.Options.ConcurrentDeploymentSyncs), ctx.Stop)
// 	return true, nil
// }

func startReplicaSetController(ctx ControllerContext) (bool, error) {
	if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1beta1", Resource: "replicasets"}] {
		return false, nil
	}
	go replicaset.NewReplicaSetController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("replicaset-controller"),
		replicaset.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}

func startAssemblyCreateController(ctx ControllerContext) (bool, error) {
	if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1beta1", Resource: "assemblycreate"}] {
		return false, nil
	}
	go assemblycreate.NewAssemblyCreateController(
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblycreate-controller"),
		assemblycreate.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}

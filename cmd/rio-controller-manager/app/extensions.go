package app

import (
 "fmt"
 "gitlab.com/rioos/beedi/pkg/controller/assemblyfactory"
 "gitlab.com/rioos/beedi/pkg/controller/assemblycreate"
	"k8s.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/pkg/controller/deployment"
)


func startAssemblyFactoryController(ctx ControllerContext) (bool, error) {
	// if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1beta1", Resource: "assemblyfactory"}] {
	// 	return false, nil
	// }
	go assemblyfactory.NewAssemblyFactoryController(
  ctx.InformerFactory.Extensions().V1beta1().Deployments(),
		ctx.InformerFactory.Core().V1().AssemblyFactorys(),
		ctx.InformerFactory.Core().V1().Assemblys(),
		ctx.ClientBuilder.ClientOrDie("assemblyfactory-controller"),
		assemblyfactory.BurstReplicas,
	).Run(int(ctx.Options.ConcurrentRSSyncs), ctx.Stop)
	return true, nil
}


func startAssemblyCreateController(ctx ControllerContext) (bool, error) {
 fmt.Println("boomboomboomboomboomboomboomboomboomboom")
	if !ctx.AvailableResources[schema.GroupVersionResource{Group: "extensions", Version: "v1beta1", Resource: "assemblycreate"}] {
  fmt.Println("boomboomboomboomboomboomboomboomboomboom2222222222")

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

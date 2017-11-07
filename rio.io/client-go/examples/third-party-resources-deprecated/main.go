/*
Copyright 2017 The Rioos Authors.



You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0


distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

// Note: the example only works with the code within the same release/branch.
package main

import (
	"context"
	"flag"
	"fmt"

	apiv1 "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	apierrors "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/api/errors"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	rioclient "gitlab.com/rioos/beedi/pkg/client/clientset"
	"gitlab.com/rioos/beedi/pkg/client/rest"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/clientcmd"

	// Uncomment the following line to load the gcp plugin (only required to authenticate against GKE clusters).
	// _ "gitlab.com/rioos/beedi/rio.io/client-go/plugin/pkg/client/auth/gcp"

	tprv1 "gitlab.com/rioos/beedi/rio.io/client-go/examples/third-party-resources-deprecated/apis/tpr/v1"
	exampleclient "gitlab.com/rioos/beedi/rio.io/client-go/examples/third-party-resources-deprecated/client"
	examplecontroller "gitlab.com/rioos/beedi/rio.io/client-go/examples/third-party-resources-deprecated/controller"
)

func main() {
	rioconfig := flag.String("rioconfig", "", "Path to a rio config. Only required if out-of-cluster.")
	flag.Parse()

	// Create the client config. Use rioconfig if given, otherwise assume in-cluster.
	config, err := buildConfig(*rioconfig)
	if err != nil {
		panic(err)
	}

	clientset, err := rioclient.NewForConfig(config)
	if err != nil {
		panic(err)
	}

	// initialize third party resource if it does not exist
	err = exampleclient.CreateTPR(clientset)
	if err != nil && !apierrors.IsAlreadyExists(err) {
		panic(err)
	}

	// make a new config for our extension's API group, using the first config as a baseline
	exampleClient, exampleScheme, err := exampleclient.NewClient(config)
	if err != nil {
		panic(err)
	}

	// wait until TPR gets processed
	err = exampleclient.WaitForExampleResource(exampleClient)
	if err != nil {
		panic(err)
	}

	// start a controller on instances of our TPR
	controller := examplecontroller.ExampleController{
		ExampleClient: exampleClient,
		ExampleScheme: exampleScheme,
	}

	ctx, cancelFunc := context.WithCancel(context.Background())
	defer cancelFunc()
	go controller.Run(ctx)

	// Create an instance of our TPR
	example := &tprv1.Example{
		ObjectMeta: metav1.ObjectMeta{
			Name: "example1",
		},
		Spec: tprv1.ExampleSpec{
			Foo: "hello",
			Bar: true,
		},
		Status: tprv1.ExampleStatus{
			State:   tprv1.ExampleStateCreated,
			Message: "Created, not processed yet",
		},
	}
	var result tprv1.Example
	err = exampleClient.Post().
		Resource(tprv1.ExampleResourcePlural).
		Namespace(apiv1.NamespaceDefault).
		Body(example).
		Do().Into(&result)
	if err == nil {
		fmt.Printf("CREATED: %#v\n", result)
	} else if apierrors.IsAlreadyExists(err) {
		fmt.Printf("ALREADY EXISTS: %#v\n", result)
	} else {
		panic(err)
	}

	// Poll until Example object is handled by controller and gets status updated to "Processed"
	err = exampleclient.WaitForExampleInstanceProcessed(exampleClient, "example1")
	if err != nil {
		panic(err)
	}
	fmt.Print("PROCESSED\n")

	// Fetch a list of our TPRs
	exampleList := tprv1.ExampleList{}
	err = exampleClient.Get().Resource(tprv1.ExampleResourcePlural).Do().Into(&exampleList)
	if err != nil {
		panic(err)
	}
	fmt.Printf("LIST: %#v\n", exampleList)
}

func buildConfig(rioconfig string) (*rest.Config, error) {
	if rioconfig != "" {
		return clientcmd.BuildConfigFromFlags("", rioconfig)
	}
	return rest.InClusterConfig()
}

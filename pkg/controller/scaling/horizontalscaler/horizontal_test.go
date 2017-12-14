/*Copyright 2017 The Rioos Authors.*/

package podautoscaler

/*import (
	"fmt"
	"testing"

	// "gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/apis/autoscaling/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	//"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type fixture struct {
	t        *testing.T
	client   *fake.Clientset
	hsLister []*v1.HorizontalScaler
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{}
	f.t = t
	return f
}

func newHS() *v1.HorizontalScaler {
  var minReplicas int32
  minReplicas = 3
	return &v1.HorizontalScaler{
		ObjectMeta: metav1.ObjectMeta{
			Name:      "007",
			Namespace: "default",
		},
		Id:                 "string",
		Name:               "string",
		ScaleType:          "AUTOHS",
		RepresentationSkew: "ACTIVE",
		State:              "ABLETOSCALE",
		Spec: v1.HorizontalScalerSpec{
			ScaleTargetRef: "12345",
			MinReplicas:    &minReplicas,
			MaxReplicas:    10,
			Metrics: []v1.MetricSpec{
				{
					Type: "Resource",
					Resource: &v1.ResourceMetricSource{
						Name:           "memory",
						MinTargetValue: "20",
						MaxTargetValue: "50",
						MetricTimeSpec: v1.MetricTimeSpec{
							ScaleUpBy:         "1000mb",
							ScaleUpWaitTime:   "5m",
							ScaleDownBy:       "1000mb",
							ScaleDownWaitTime: "5m",
						},
					},
				},
			},
		},
		Status: v1.HorizontalScalerStatus{
			CurrentReplicas: 3,
			DesiredReplicas: 0,
		},
	}
}

func alwaysReady() bool { return true }

func (f *fixture) newController() (*HorizontalScalerController, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = &fake.Clientset{}

	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	hsInformer := informerFactory.Autoscaling().V1().HorizontalScalers()

	controller := NewHorizontalScalerController(f.client.Core(),f.client.Autoscalingv1(),hsInformer,controller.NoResyncPeriodFunc(),f.client)
	controller.hsListerSynced = alwaysReady
	controller.eventRecorder = record.NewFakeRecorder(100)
	for _, hs := range f.hsLister {
		informerFactory.Autoscaling().V1().HorizontalScalers().Informer().GetIndexer().Add(hs)
	}
	f.client.ClearActions() // ignore any client calls made in init()

	return controller, f.client, informerFactory
}

func TestCalculatePlan(t *testing.T) {
  var minReplicastwo,minReplicasone int32
  minReplicasone = 3
  minReplicastwo = 3
  fmt.Printf("%#v",minReplicastwo)
	table := &v1.HorizontalScalerList{
		Items: []v1.HorizontalScaler{
			{
        ObjectMeta: metav1.ObjectMeta{
          Name:      "001",
          Namespace: "default",
        },
        Id:                 "001",
        Name:               "003",
        ScaleType:          "AUTOHS",
        RepresentationSkew: "ACTIVE",
        State:              "ABLETOSCALE",
        Spec: v1.HorizontalScalerSpec{
          ScaleTargetRef: "12345",
          MinReplicas:    &minReplicasone,
          MaxReplicas:    5,
          Metrics: []v1.MetricSpec{
            {
              Type: "Resource",
              Resource: &v1.ResourceMetricSource{
                Name:           "memory",
                MinTargetValue: "20",
                MaxTargetValue: "80",
                MetricTimeSpec: v1.MetricTimeSpec{
                  ScaleUpBy:         "1000mb",
                  ScaleUpWaitTime:   "5m",
                  ScaleDownBy:       "1000mb",
                  ScaleDownWaitTime: "5m",
                },
              },
            },
          },
        },
        Status: v1.HorizontalScalerStatus{
          CurrentReplicas: 3,
          DesiredReplicas: 0,
        },
			},
      /*{
        ObjectMeta: metav1.ObjectMeta{
          Name:      "002",
          Namespace: "default",
        },
        Id:                 "002",
        Name:               "002",
        ScaleType:          "AUTOHS",
        RepresentationSkew: "ACTIVE",
        State:              "ABLETOSCALE",
        Spec: v1.HorizontalScalerSpec{
          ScaleTargetRef: "12345",
          MinReplicas:    &minReplicastwo,
          MaxReplicas:    10,
          Metrics: []v1.MetricSpec{
            {
              Type: "Resource",
              Resource: &v1.ResourceMetricSource{
                Name:           "memory",
                MinTargetValue: "20",
                MaxTargetValue: "30",
                MetricTimeSpec: v1.MetricTimeSpec{
                  ScaleUpBy:         "1000mb",
                  ScaleUpWaitTime:   "5m",
                  ScaleDownBy:       "1000mb",
                  ScaleDownWaitTime: "5m",
                },
              },
            },
          },
        },
        Status: v1.HorizontalScalerStatus{
          CurrentReplicas: 3,
          DesiredReplicas: 1,
        },
      },//not to start
		},
	}
	f := newFixture(t)
	for _, item := range table.Items {
		controller, _, _ := f.newController()
    metricDesiredReplicas, _, _, _, err := controller.computeResourcesForMetrics(&item)
		if err != nil {
			t.Errorf("unexpected error: %#v", err)
		}
    fmt.Printf("\n\nmetricDesiredReplicas:(%#v)\n,metricName:(%#v)\n,metricStatuses:(%#v)\n,metricTimestamp:(%#v)\n",controller.shouldScale(item.Status.CurrentReplicas,metricDesiredReplicas))
    if controller.shouldScale(item.Status.CurrentReplicas,metricDesiredReplicas) {
    }
	}
}

// func TestGoodreconcileAutoscaler(t *testing.T) {
//
// 	f := newFixture(t)
// 	defaultHS := newHS()
// 	f.hsLister = append(f.hsLister, defaultHS)
//
// 	controller, _, _ := f.newController()
//   // err := controller.reconcileAutoscaler(defaultHS.ObjectMeta.Namespace + "/" + defaultHS.ObjectMeta.Name)
// 	err := controller.reconcileAutoscaler(newHS())
// 	if err != nil {
// 		t.Fatalf("Error while call reconcileAutoscaler, Err:%v", err)
// 	}
// }
*/

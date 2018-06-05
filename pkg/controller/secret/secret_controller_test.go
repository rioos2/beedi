/*Copyright (c) 2018 Rio Advancement Inc.*/

package secret

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	informers "gitlab.com/rioos/beedi/pkg/client/informers"
	"gitlab.com/rioos/beedi/pkg/controller"
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/cache"
	"gitlab.com/rioos/beedi/rio.io/client-go/tools/record"
)

type fixture struct {
	t            *testing.T
	client       *fake.Clientset
	secretLister []*v1.Secret
}

func newFixture(t *testing.T) *fixture {
	f := &fixture{}
	f.t = t
	return f
}

func newSecret(name string) *v1.Secret {
	return &v1.Secret{
		Id: "001",
		ObjectMeta: metav1.ObjectMeta{
			Name:      name,
			Namespace: "default"},
		Type: "blockchain",
	}
}

func (f *fixture) newController() (*SecretController, *fake.Clientset, informers.SharedInformerFactory) {
	f.client = &fake.Clientset{}

	informerFactory := informers.NewSharedInformerFactory(f.client, controller.NoResyncPeriodFunc())
	secretInformer := informerFactory.Core().V1().Secrets()

	controller := NewSecretController(secretInformer, f.client, 500)
	controller.secretListerSynced = map[string]cache.InformerSynced{
		"secret": secretInformer.Informer().HasSynced,
	}
	controller.eventRecorder = record.NewFakeRecorder(100)
	for _, as := range f.secretLister {
		informerFactory.Core().V1().Secrets().Informer().GetIndexer().Add(as)
	}
	f.client.ClearActions() // ignore any client calls made in init()

	return controller, f.client, informerFactory
}

func TestGoodSyncSecret(t *testing.T) {
	f := newFixture(t)
	secret := newSecret("test-secret")
	f.secretLister = append(f.secretLister, secret)
	controller, _, _ := f.newController()
	err := controller.HandleSecret(f.secretLister)
	if err != nil {
		t.Fatalf("Error while handle secret, Err:%#v", err)
	}
}

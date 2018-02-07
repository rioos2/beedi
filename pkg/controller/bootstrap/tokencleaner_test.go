// Copyright (c) 2018 Rio Advancement Inc.

package bootstrap

/*
import (
	"testing"
	"time"

	"github.com/davecgh/go-spew/spew"

	"gitlab.com/rioos/beedi/pkg/api"
	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/runtime/schema"
	"gitlab.com/rioos/beedi/pkg/client/clientset/fake"
	core "gitlab.com/rioos/beedi/rio.io/client-go/testing"
)

func init() {
	spew.Config.DisableMethods = true
}

func newTokenCleaner() (*TokenCleaner, *fake.Clientset) {
	options := DefaultTokenCleanerOptions()
	cl := fake.NewSimpleClientset()
	return NewTokenCleaner(cl, options), cl
}

func TestCleanerNoExpiration(t *testing.T) {
	cleaner, cl := newTokenCleaner()

	secret := newTokenSecret("tokenID", "tokenSecret")
	cleaner.secrets.Add(secret)

	cleaner.evalSecret(secret)

	expected := []core.Action{}

	verifyActions(t, expected, cl.Actions())
}

func TestCleanerExpired(t *testing.T) {
	cleaner, cl := newTokenCleaner()

	secret := newTokenSecret("tokenID", "tokenSecret")
	addSecretExpiration(secret, timeString(-time.Hour))
	cleaner.secrets.Add(secret)

	cleaner.evalSecret(secret)

	expected := []core.Action{
		core.NewDeleteAction(
			schema.GroupVersionResource{Version: "v1", Resource: "secrets"},
			api.NamespaceSystem,
			secret.ObjectMeta.Name),
	}

	verifyActions(t, expected, cl.Actions())
}

func TestCleanerNotExpired(t *testing.T) {
	cleaner, cl := newTokenCleaner()

	secret := newTokenSecret("tokenID", "tokenSecret")
	addSecretExpiration(secret, timeString(time.Hour))
	cleaner.secrets.Add(secret)

	cleaner.evalSecret(secret)

	expected := []core.Action{}

	verifyActions(t, expected, cl.Actions())
}
*/

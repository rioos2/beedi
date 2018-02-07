// Copyright (c) 2018 Rio Advancement Inc.

package app

import (
	"errors"
	"fmt"
	"reflect"

	"gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/types"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authentication/authenticator"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authentication/authenticatorfactory"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authorization/authorizer"
	"gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authorization/authorizerfactory"

	clientset "gitlab.com/rioos/beedi/pkg/client/clientset"
	authenticationclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authentication/v1"
	authorizationclient "gitlab.com/rioos/beedi/pkg/client/clientset/typed/authorization/v1"

	"gitlab.com/rioos/beedi/pkg/apis/componentconfig"
	"gitlab.com/rioos/beedi/pkg/nodelet/container/server"
)

// BuildAuth creates an authenticator, an authorizer, and a matching authorizer attributes getter compatible with the nodelet's needs
func BuildAuth(nodeName types.NodeName, client clientset.Interface, config componentconfig.NodeletConfiguration) (server.AuthInterface, error) {
	// Get clients, if provided
	var (
		tokenClient authenticationclient.TokenReviewInterface
		sarClient   authorizationclient.SubjectAccessReviewInterface
	)
	if client != nil && !reflect.ValueOf(client).IsNil() {
		tokenClient = client.AuthenticationV1().TokenReviews()
		sarClient = client.AuthorizationV1().SubjectAccessReviews()
	}

	authenticator, err := BuildAuthn(tokenClient, config.Authentication)
	if err != nil {
		return nil, err
	}

	attributes := server.NewNodeAuthorizerAttributesGetter(nodeName)

	authorizer, err := BuildAuthz(sarClient, config.Authorization)
	if err != nil {
		return nil, err
	}

	return server.NewNodeletAuth(authenticator, attributes, authorizer), nil
}

// BuildAuthn creates an authenticator compatible with the nodelet's needs
func BuildAuthn(client authenticationclient.TokenReviewInterface, authn componentconfig.NodeletAuthentication) (authenticator.Request, error) {
	authenticatorConfig := authenticatorfactory.DelegatingAuthenticatorConfig{
		Anonymous:    authn.Anonymous.Enabled,
		CacheTTL:     authn.Webhook.CacheTTL.Duration,
		ClientCAFile: authn.X509.ClientCAFile,
	}

	if authn.Webhook.Enabled {
		if client == nil {
			return nil, errors.New("no client provided, cannot use webhook authentication")
		}
		authenticatorConfig.TokenAccessReviewClient = client
	}
	authenticator, _, err := authenticatorConfig.New()
	return authenticator, err
}

// BuildAuthz creates an authorizer compatible with the nodelet's needs
func BuildAuthz(client authorizationclient.SubjectAccessReviewInterface, authz componentconfig.NodeletAuthorization) (authorizer.Authorizer, error) {
	switch authz.Mode {
	case componentconfig.NodeletAuthorizationModeAlwaysAllow:
		return authorizerfactory.NewAlwaysAllowAuthorizer(), nil

	case componentconfig.NodeletAuthorizationModeWebhook:
		if client == nil {
			return nil, errors.New("no client provided, cannot use webhook authorization")
		}
		authorizerConfig := authorizerfactory.DelegatingAuthorizerConfig{
			SubjectAccessReviewClient: client,
			AllowCacheTTL:             authz.Webhook.CacheAuthorizedTTL.Duration,
			DenyCacheTTL:              authz.Webhook.CacheUnauthorizedTTL.Duration,
		}
		return authorizerConfig.New()

	case "":
		return nil, fmt.Errorf("No authorization mode specified")

	default:
		return nil, fmt.Errorf("Unknown authorization mode %s", authz.Mode)

	}
}

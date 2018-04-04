/*
Copyright 2017 The RioOS.Digital Authors.
*/

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
)

const (
	apiVersion = "v1"
	kind       = "Secret"
)

func (s *Secret) SecurityType() string {
	if s.Metadata != nil && s.Metadata[RioosSecretTrustedKey] != "" {
		return s.Metadata[RioosSecretTrustedKey]
	}
	return RioOSSecurityDefault
}

func (s *Secret) PublicKey() string {
	return s.datakey(RioosRSAPublicKey)
}

func (s *Secret) PrivateKey() string {
	return s.datakey(RioosRSAPrivateKey)
}

func (s *Secret) datakey(key string) string {
	if s.Data != nil {
		return s.Data[key]
	}
	return ""
}

func NewSecret(stype SecretType, obj metav1.ObjectMeta) *Secret {
	secrets := &Secret{
		Type:     stype,
		Metadata: map[string]string{"origin": "rioos_system"},
		TypeMeta: metav1.TypeMeta{
			Kind:       kind,
			APIVersion: apiVersion,
		},
		ObjectMeta: obj,
	}
	return secrets
}

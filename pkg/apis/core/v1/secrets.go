/*
Copyright 2017 The RioOS.Digital Authors.
*/

package v1

import (
	metav1 "gitlab.com/rioos/beedi/rio.io/apimachinery/pkg/apis/meta/v1"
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

func NewSecretCreate() *Secret {
	BlockOwnerDeletion := true
	del := int64(2)
	secrets := &Secret{
		Type: SecurtySSHAuth,
		Metadata: map[string]string{"origin": "rioos_system"},
		TypeMeta: metav1.TypeMeta{
			Kind:       "Secret",
			APIVersion: "v1",
		},
		ObjectMeta: metav1.ObjectMeta{
			OwnerReferences: []metav1.OwnerReference{{
				APIVersion:         "v1",
				BlockOwnerDeletion: &BlockOwnerDeletion,
				Kind:               "Secret",
				Name:               "ceph-id-rsa",
				UID:                "",
			},
			},
			DeletionGracePeriodSeconds: &del,
			Finalizers:                 []string{},
		},
	}
	return secrets
}

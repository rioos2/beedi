/*
Copyright 2017 The RioOS.Digital Authors.
*/

package v1

import (
	sv1 "gitlab.com/rioos/beedi/pkg/apis/storage/v1"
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

func NewSecretCreate() *Secret {
	secrets := &Secret{
		Type:     SecurtySSHAuth,
		Metadata: map[string]string{"origin": "rioos_system"},
		TypeMeta: metav1.TypeMeta{
			Kind:       kind,
			APIVersion: apiVersion,
		},
		ObjectMeta: metav1.ObjectMeta{
			Name: "ceph-id-rsa",
		},
	}
	return secrets
}

func NewObject(sid string) metav1.ObjectMeta {
	block := true
	name := "StorageConnector"
	obj := &metav1.ObjectMeta{
		Name: sv1.RioosCephSecretKey,
	}
	obj.Finalizers = []string{}
	obj.SetOwnerReferences([]metav1.OwnerReference{
		{
			APIVersion:         apiVersion,
			Kind:               kind,
			UID:                sid,
			Name:               name,
			BlockOwnerDeletion: &block,
		},
	})
	return *obj
}

func CephSecretCreate(secretData, storageId string) *Secret {
	secrets := &Secret{
		Type:     SecretTypeBasicAuth,
		Metadata: map[string]string{"origin": "rioos_system"},
		TypeMeta: metav1.TypeMeta{
			Kind:       kind,
			APIVersion: apiVersion,
		},
		Data:       map[string]string{sv1.RioosCephSecretKey: secretData},
		ObjectMeta: NewObject(storageId),
	}
	return secrets
}

/*
Copyright 2017 The RioOS.Digital Authors.
*/

package v1


func (s *Secret) SecurityType() string {
  if s.Metadata != nil && s.Metadata[RioosSecreteTrustedKey] != "" {
    return s.Metadata[RioosSecreteTrustedKey]
  }
  return RioOSSecurtyDefault
}

func (s *Secret) PublicKey() string {
  return s.datakey(RioosRSAPublicKey)
}

func (s *Secret) PrivateKey() string {
  return s.datakey(RioosRSAPrivateKey)
}

func (s *Secret) datakey(key string) string {
  if s.Data != nil  {
    return s.Data[key]
  }
  return ""
}

// Copyright (c) 2018 Rio Advancement Inc.

package useraccount

import (
	//	"bytes"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rsa"
	b64 "encoding/base64"
	"fmt"

	jwt "github.com/dgrijalva/jwt-go"
	"gitlab.com/rioos/beedi/pkg/apis/core/v1"
	apiserverserviceaccount "gitlab.com/rioos/beedi/rio.io/apiserver/pkg/authentication/serviceaccount"
	"gitlab.com/rioos/beedi/rio.io/client-go/util/cert"
	//"github.com/golang/glog"
)

const (
	Issuer = "rioos_sh/useraccount"

	SubjectClaim         = "sub"
	IssuerClaim          = "iss"
	UserAccountNameClaim = "rioos_sh/useraccount/user-account.name"
	UserAccountUIDClaim  = "rioos_sh/useraccount/user-account.uid"
	SecretNameClaim      = "rioos_sh/useraccount/secret.name"
	SecretUIDClaim       = "rioos_sh/useraccount/secret.uid"
	OriginClaim          = "rioos_sh/useraccount/origin"
)

type TokenGenerator interface {
	// GenerateToken generates a token which will identify the given ServiceAccount.
	// The returned token will be stored in the given (and yet-unpersisted) Secret.
	GenerateToken(userAccount v1.Account, secret v1.Secret) (string, error)
}

// JWTTokenGenerator returns a TokenGenerator that generates signed JWT tokens, using the given privateKey.
// privateKey is a PEM-encoded byte array of a private RSA key.
// JWTTokenAuthenticator()
func JWTTokenGenerator(privateKey interface{}) TokenGenerator {
	return &jwtTokenGenerator{privateKey}
}

type jwtTokenGenerator struct {
	privateKey interface{}
}

// ReadPrivateKey is a helper function for reading a private key from a PEM-encoded file
func ParsePrivateKey(data string) (interface{}, error) {
	uDec, _ := b64.StdEncoding.DecodeString(data)

	key, err := cert.ParsePrivateKeyPEM(uDec)
	if err != nil {

		return nil, fmt.Errorf("error reading private key file : %v", err)
	}
	return key, nil
}

func (j *jwtTokenGenerator) GenerateToken(userAccount v1.Account, secret v1.Secret) (string, error) {
	var method jwt.SigningMethod
	switch privateKey := j.privateKey.(type) {
	case *rsa.PrivateKey:
		method = jwt.SigningMethodRS256
	case *ecdsa.PrivateKey:
		switch privateKey.Curve {
		case elliptic.P256():
			method = jwt.SigningMethodES256
		case elliptic.P384():
			method = jwt.SigningMethodES384
		case elliptic.P521():
			method = jwt.SigningMethodES512
		default:
			return "", fmt.Errorf("unknown private key curve, must be 256, 384, or 521")
		}
	default:
		return "", fmt.Errorf("unknown private key type %T, must be *rsa.PrivateKey or *ecdsa.PrivateKey", j.privateKey)
	}
	token := jwt.New(method)

	claims, _ := token.Claims.(jwt.MapClaims)

	// Identify the issuer
	claims[IssuerClaim] = Issuer

	// Username
	claims[SubjectClaim] = apiserverserviceaccount.MakeUserAccountname("", userAccount.Email)

	// Persist enough structured info for the authenticator to be able to look up the service account and secret
	//claims[OriginClaim] = userAccount.Namespace
	claims[UserAccountNameClaim] = userAccount.Email
	claims[UserAccountUIDClaim] = userAccount.ApiKey
	claims[SecretNameClaim] = secret.Name
	claims[SecretUIDClaim] = secret.Id

	// Sign and get the complete encoded token as a string
	return token.SignedString(j.privateKey)
}

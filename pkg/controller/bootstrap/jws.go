// Copyright (c) 2017 RioCorp Inc.

package bootstrap

import (
	"fmt"
	"strings"
  "github.com/golang/glog"
	jose "github.com/square/go-jose"
)

// computeDetachedSig takes content and token details and computes a detached
// JWS signature.  This is described in Appendix F of RFC 7515.  Basically, this
// is a regular JWS with the content part of the signature elided.
func computeDetachedSig(content, tokenID, tokenSecret string) (string, error) {
	jwk := &jose.JsonWebKey{
		Key:   []byte(tokenSecret),
		KeyID: tokenID,
	}
  fmt.Printf("\n    1. new singer jose.HS256")
	signer, err := jose.NewSigner(jose.HS256, jwk)
	if err != nil {
		return "", fmt.Errorf("can't make a HS256 signer from the given token: %v", err)
	}
	fmt.Printf("\n    2. signer.Sign(with content) ")
	jws, err := signer.Sign([]byte(content))
	if err != nil {
		return "", fmt.Errorf("can't HS256-sign the given token: %v", err)
	}
 fmt.Printf("\n    3. sined  %v", jws)
	fullSig, err := jws.CompactSerialize()
	if err != nil {
		return "", fmt.Errorf("can't serialize the given token: %v", err)
	}
	fmt.Printf("\n    4. Full sign   %#v", fullSig)
	return stripContent(fullSig)
}

// stripContent will remove the content part of a compact JWS
//
// The `go-jose` library doesn't support generating signatures with "detatched"
// content. To make up for this we take the full compact signature, break it
// apart and put it back together without the content section.
func stripContent(fullSig string) (string, error) {
	parts := strings.Split(fullSig, ".")
	if len(parts) != 3 {
		return "", fmt.Errorf("compact JWS format must have three parts")
	}

	return parts[0] + ".." + parts[2], nil
}

// DetachedTokenIsValid checks whether a given detached JWS-encoded token matches JWS output of the given content and token
func DetachedTokenIsValid(detachedToken, content, tokenID, tokenSecret string) bool {
	glog.V(4).Infof("verify jsw format of content ")
 fmt.Printf("****************************** content: %s \n tokenID : %s  \n tokenSecret : %s  ",content, tokenID, tokenSecret)
	newToken, err := computeDetachedSig(content, tokenID, tokenSecret)
	if err != nil {
		return false
	}
	fmt.Printf("\n  %s ==========   %s", detachedToken, newToken)
	return detachedToken == newToken
}

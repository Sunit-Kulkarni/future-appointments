package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"encoding/pem"
	"math/big"
)

// KeyPair is a stub signing key: the private key for Mint and the JWKS for Verify.
type KeyPair struct {
	PrivateKeyPEM string
	JWKS          string

	privateKey *rsa.PrivateKey
}

// NewKeyPair generates a 2048-bit RSA key with key ID StubKeyID.
func NewKeyPair() (KeyPair, error) {
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return KeyPair{}, err
	}
	der, err := x509.MarshalPKCS8PrivateKey(key)
	if err != nil {
		return KeyPair{}, err
	}
	b64 := func(i *big.Int) string { return base64.RawURLEncoding.EncodeToString(i.Bytes()) }
	jwks, err := json.Marshal(map[string][]map[string]string{"keys": {{
		"kty": "RSA",
		"use": "sig",
		"alg": "RS256",
		"kid": StubKeyID,
		"n":   b64(key.N),
		"e":   b64(big.NewInt(int64(key.E))),
	}}})
	if err != nil {
		return KeyPair{}, err
	}
	return KeyPair{
		PrivateKeyPEM: string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der})),
		JWKS:          string(jwks),
		privateKey:    key,
	}, nil
}

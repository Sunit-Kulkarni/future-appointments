// Package auth verifies access tokens for the edge gateway.
//
// Tokens are RS256 JWTs checked against a JWKS. Locally that JWKS is a stub key
// pair each developer generates; an identity provider replaces it by setting
// jwks_url, issuer and audience in config.
package auth

import (
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"strconv"
	"sync"
	"time"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/golang-jwt/jwt/v5"
	"sdk.encore.dev/v2/config"
	"sdk.encore.dev/v2/secrets"
)

// Settings configures token verification.
type Settings struct {
	// Issuer is the expected iss claim.
	Issuer string `json:"issuer"`
	// Audience is the expected aud claim.
	Audience string `json:"audience"`
	// JWKSURL is the identity provider's JWKS endpoint. Takes precedence over JWKS.
	JWKSURL string `json:"jwks_url,omitempty"`
	// JWKS is an inline key set, used by the local stub.
	JWKS string `json:"jwks,omitempty"`
}

var settings = config.New[Settings]("auth")

// signingKey is the stub's private key (PKCS #8 PEM). Only Mint uses it.
var signingKey = secrets.New[string]("JWTSigningKey")

// User is the authenticated caller, as services see it in Request Context.
type User struct {
	ID int32 `json:"id"`
}

// ErrNoKeys means neither jwks nor jwks_url is configured, so every token is rejected.
var ErrNoKeys = errors.New("auth: no JWKS configured")

// Verify checks a token's signature, issuer, audience and expiry and returns its user.
func Verify(raw string) (User, error) {
	s := settings.Get()
	kf, err := keys(s)
	if err != nil {
		return User{}, err
	}
	var claims jwt.RegisteredClaims
	_, err = jwt.ParseWithClaims(raw, &claims, kf.Keyfunc,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithIssuer(s.Issuer),
		jwt.WithAudience(s.Audience),
		jwt.WithExpirationRequired(),
	)
	if err != nil {
		return User{}, err
	}
	return userFor(claims.Subject)
}

// userFor maps a verified subject to our user. For the stub, sub is users.id;
// an identity provider's subject would be looked up here instead.
func userFor(sub string) (User, error) {
	id, err := strconv.ParseInt(sub, 10, 32)
	if err != nil || id <= 0 {
		return User{}, fmt.Errorf("auth: subject %q is not a user ID", sub)
	}
	return User{ID: int32(id)}, nil
}

// StubKeyID is the kid of the stub's key.
const StubKeyID = "dev"

// Mint signs a stub token for userID that expires after ttl.
func Mint(userID int32, ttl time.Duration) (string, error) {
	block, _ := pem.Decode([]byte(signingKey.Value()))
	if block == nil {
		return "", errors.New("auth: JWTSigningKey is not set; run go run ./edge/cmd/dev-keys")
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return "", fmt.Errorf("auth: parse JWTSigningKey: %w", err)
	}
	s := settings.Get()
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, jwt.RegisteredClaims{
		Issuer:    s.Issuer,
		Audience:  jwt.ClaimStrings{s.Audience},
		Subject:   strconv.Itoa(int(userID)),
		IssuedAt:  jwt.NewNumericDate(time.Now()),
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(ttl)),
	})
	tok.Header["kid"] = StubKeyID
	return tok.SignedString(key)
}

var (
	cacheMu  sync.Mutex
	cacheKey Settings
	cacheKF  keyfunc.Keyfunc
)

// keys returns the key set for s, rebuilding it only when the key source changes.
func keys(s Settings) (keyfunc.Keyfunc, error) {
	cacheMu.Lock()
	defer cacheMu.Unlock()
	src := Settings{JWKSURL: s.JWKSURL, JWKS: s.JWKS}
	if cacheKF != nil && cacheKey == src {
		return cacheKF, nil
	}
	var (
		kf  keyfunc.Keyfunc
		err error
	)
	switch {
	case s.JWKSURL != "":
		kf, err = keyfunc.NewDefault([]string{s.JWKSURL})
	case s.JWKS != "":
		kf, err = keyfunc.NewJWKSetJSON(json.RawMessage(s.JWKS))
	default:
		return nil, ErrNoKeys
	}
	if err != nil {
		return nil, fmt.Errorf("auth: load JWKS: %w", err)
	}
	cacheKey, cacheKF = src, kf
	return kf, nil
}

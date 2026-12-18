package auth

import (
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"sdk.encore.dev/v2/encoretest"
)

// setup gives the test its own key pair and returns the private key.
func setup(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	encoretest.Begin(t)
	pair, err := NewKeyPair()
	if err != nil {
		t.Fatal(err)
	}
	encoretest.SetConfig(t, settings, Settings{Issuer: "test-issuer", Audience: "test-audience", JWKS: pair.JWKS})
	encoretest.SetSecret(t, signingKey, pair.PrivateKeyPEM)
	return pair.privateKey
}

func sign(t *testing.T, key any, method jwt.SigningMethod, kid string, claims jwt.RegisteredClaims) string {
	t.Helper()
	tok := jwt.NewWithClaims(method, claims)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func validClaims() jwt.RegisteredClaims {
	return jwt.RegisteredClaims{
		Issuer:    "test-issuer",
		Audience:  jwt.ClaimStrings{"test-audience"},
		Subject:   "7",
		ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Minute)),
	}
}

func TestMintThenVerify(t *testing.T) {
	t.Parallel()
	setup(t)

	tok, err := Mint(7, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	got, err := Verify(tok)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if got.ID != 7 {
		t.Errorf("user ID = %d, want 7", got.ID)
	}
}

func TestVerify_Rejects(t *testing.T) {
	t.Parallel()
	key := setup(t)
	other, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	with := func(f func(*jwt.RegisteredClaims)) jwt.RegisteredClaims {
		c := validClaims()
		f(&c)
		return c
	}
	valid := sign(t, key, jwt.SigningMethodRS256, StubKeyID, validClaims())
	parts := strings.Split(valid, ".")

	cases := []struct {
		name  string
		token string
	}{
		{"expired", sign(t, key, jwt.SigningMethodRS256, StubKeyID, with(func(c *jwt.RegisteredClaims) {
			c.ExpiresAt = jwt.NewNumericDate(time.Now().Add(-time.Minute))
		}))},
		{"no expiry", sign(t, key, jwt.SigningMethodRS256, StubKeyID, with(func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil }))},
		{"wrong issuer", sign(t, key, jwt.SigningMethodRS256, StubKeyID, with(func(c *jwt.RegisteredClaims) { c.Issuer = "evil" }))},
		{"wrong audience", sign(t, key, jwt.SigningMethodRS256, StubKeyID, with(func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"other"} }))},
		{"non-numeric subject", sign(t, key, jwt.SigningMethodRS256, StubKeyID, with(func(c *jwt.RegisteredClaims) { c.Subject = "user_01" }))},
		{"zero subject", sign(t, key, jwt.SigningMethodRS256, StubKeyID, with(func(c *jwt.RegisteredClaims) { c.Subject = "0" }))},
		{"signed by another key", sign(t, other, jwt.SigningMethodRS256, StubKeyID, validClaims())},
		{"unknown key ID", sign(t, key, jwt.SigningMethodRS256, "nope", validClaims())},
		{"HS256", sign(t, []byte("guessable"), jwt.SigningMethodHS256, StubKeyID, validClaims())},
		{"tampered payload", parts[0] + "." + strings.ToUpper(parts[1][:1]) + parts[1][1:] + "." + parts[2]},
		{"garbage", "not-a-token"},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if u, err := Verify(c.token); err == nil {
				t.Errorf("Verify accepted the token as user %d", u.ID)
			}
		})
	}
}

func TestVerify_NoKeysConfigured(t *testing.T) {
	t.Parallel()
	key := setup(t)
	encoretest.SetConfig(t, settings, Settings{Issuer: "test-issuer", Audience: "test-audience"})

	_, err := Verify(sign(t, key, jwt.SigningMethodRS256, StubKeyID, validClaims()))
	if !errors.Is(err, ErrNoKeys) {
		t.Errorf("err = %v, want ErrNoKeys", err)
	}
}

func TestMint_NoSigningKey(t *testing.T) {
	t.Parallel()
	setup(t)
	encoretest.SetSecret(t, signingKey, "")

	if _, err := Mint(1, time.Minute); err == nil {
		t.Error("Mint succeeded without a signing key")
	}
}

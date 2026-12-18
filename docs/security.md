# Security

## How a request is authenticated

1. Public traffic enters through the `edge` gateway ([`edge/main.go`](../edge/main.go)).
2. Its `authenticate` middleware runs on `/trainers/*` and `/appointments`. It reads `Authorization: Bearer <token>` and verifies the token with [`edge/auth`](../edge/auth/auth.go). A missing or invalid token gets `401 unauthenticated`.
3. On success it removes the `Authorization` header and sets the `user` Request Context field to `{"id": <users.id>}`.
4. `appointments` reads `user` ([`appointments/user.go`](../appointments/user.go)). A request without it gets `401`, which covers calls that skip the gateway. Bookings are always for that user.

`GET /health` is not matched, so it is public.

Encore strips client-supplied Request Context where requests enter the app and signs it between services, so clients can't forge `user`.

## Tokens

Tokens are RS256 JWTs. `edge/auth` checks the signature against a JWKS, the issuer, the audience and the expiry, configured in [`edge/auth.config.toml`](../edge/auth.config.toml):

| Setting | Meaning |
| --- | --- |
| `issuer`, `audience` | Expected `iss` and `aud` claims. |
| `jwks` | Inline key set (the local stub). |
| `jwks_url` | An identity provider's JWKS endpoint; takes precedence over `jwks`. |

With neither `jwks` nor `jwks_url`, every token is rejected.

## The stub

There is no identity provider yet. Locally, each developer signs their own tokens:

```bash
go run ./edge/cmd/dev-keys                              # once per machine
encore exec go run ./edge/cmd/mint-token --user 1       # prints a token for users.id 1
```

`dev-keys` generates an RSA key pair: the public JWKS goes to `edge/auth.user.config.toml` and the private key to the `edge.JWTSigningKey` user secret. Both are gitignored and stay on the machine. No key is committed; tests generate their own.

The token's `sub` is the user's `users.id`.

## Replacing the stub with an identity provider

1. Set `issuer`, `audience` and `jwks_url` to the provider's values.
2. In `userFor` ([`edge/auth/auth.go`](../edge/auth/auth.go)), look up our user by the provider's subject instead of parsing it as `users.id`.
3. Delete `edge/cmd/dev-keys`, `edge/cmd/mint-token`, `Mint` and the `JWTSigningKey` secret.

Services are unaffected: they only see the `user` field.

## Known gaps

- Any signed-in user can list any trainer's appointments (SUN-19).

## Checks

```bash
encore test            # includes systest/, which calls the gateway without valid tokens
scripts/smoke.sh       # fresh instance: 401 without a token, 200 with one
```

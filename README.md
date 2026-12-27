# Go JWT Gatekeeper: HS256 Auth Middleware

A lightweight Go HTTP middleware that validates HS256 JSON Web Tokens using only the standard library: Bearer token extraction, HMAC-SHA256 signature verification with constant time comparison, and expiry claim checking, wrapping standard http.Handler interfaces with zero external dependencies.

Full write-up: https://muhammadrauf.com/go-jwt-middleware-hs256-validation/

## Features

- Bearer token extraction from the Authorization header
- HMAC-SHA256 signature verification over the exact encoded header.payload bytes
- Constant time signature comparison with hmac.Equal, resisting timing side channels
- Signature verified before the payload is decoded or trusted
- Expiry (exp) claim checking
- Standard middleware shape: func(http.Handler) http.Handler
- Zero external dependencies, Go 1.20 or newer

## Installation

```bash
git clone https://github.com/muhammadrauf786/Go-JWT-Gatekeeper.git
cd Go-JWT-Gatekeeper
go test ./auth/... -v
```

Note: the module is named auth_middleware, a local path, so this package cannot be go get imported from GitHub as published. Vendor it, copy the auth folder, or rename the module first.

## Usage

```go
package main

import (
    "net/http"
    "os"

    "auth_middleware/auth"
)

func main() {
    secret := []byte(os.Getenv("JWT_SECRET"))
    if len(secret) < 32 {
        panic("JWT_SECRET must be at least 32 bytes")
    }
    protected := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
        w.Write([]byte("secret data"))
    })
    handler := auth.Middleware(auth.JWTConfig{Secret: secret})(protected)
    http.ListenAndServe(":8080", handler)
}
```

```bash
curl -i http://localhost:8080/protected
# 401 Unauthorized: Missing or invalid Authorization header

curl -i http://localhost:8080/protected -H "Authorization: Bearer <signed-jwt>"
# 200 OK
```

## Configuration

JWTConfig holds one field, Secret []byte. Load it from an environment variable or secret manager, never hardcode it, and use at least 32 random bytes for HS256. The code itself does not validate secret length.

## Testing

```bash
go test ./auth/... -v
```

One test function covers four cases: no header 401, valid token 200, expired token 401, invalid signature 401.

## Limitations

- The header segment is never decoded: alg and typ are not checked, so a token mislabelled RS256 but HMAC signed with the secret is accepted, and garbage header bytes pass if the HMAC is correct. Algorithm confusion is avoided only because verification is always HS256, not because the algorithm is pinned
- A token with no exp claim, or exp zero, never expires
- sub is parsed then discarded: verified claims are not placed in the request context, so handlers cannot identify or authorize the caller
- iss, aud, nbf, and iat are not checked, so tokens from a sibling service sharing the secret are accepted
- No clock skew leeway, and a token is still valid at the exact exp second
- Secret length is not validated: an empty or nil secret verifies tokens signed with an empty key
- No key ID, key rotation, or revocation: rotating the secret invalidates every live token
- Bearer prefix is case sensitive with exactly one space, although HTTP auth schemes are case insensitive
- Distinct error messages reveal which validation stage failed, and no WWW-Authenticate header is set
- Token size is unbounded before splitting, decoding, and HMAC
- Module path auth_middleware is local and not go-gettable
- For production APIs prefer a maintained JWT library with pinned valid methods, required expiry, and issuer and audience validation

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md).

## License

MIT. See [LICENSE](LICENSE). Copyright holder as stated in the LICENSE file.

Maintainer: Muhammad Rauf. Related work: https://muhammadrauf.com/ai-solutions/

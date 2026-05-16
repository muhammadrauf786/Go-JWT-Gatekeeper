# Go Custom Auth Middleware (JWT Gatekeeper)

![License](https://img.shields.io/badge/license-MIT-blue.svg)

This repository implements a lightweight Go HTTP middleware for JWT (JSON Web Token) validation. Securing API endpoints from unauthorized access is a crucial requirement for any backend service. This project parses Bearer tokens, validates HMAC-SHA256 signatures safely, and checks expiration timestamps without relying on heavy external JWT frameworks.

> **White-Hat Educational Disclaimer:** This tool is purely for educational backend engineering and security demonstration. It complies fully with GitHub's Terms of Service and Community Guidelines. 

## Features
- **Header Parsing:** Safely extracts the JWT from `Authorization: Bearer <token>`.
- **Signature Verification:** Uses Go's native `crypto/hmac` with constant-time equality checks (`hmac.Equal`) to prevent timing side-channel attacks.
- **Expiration Check:** Validates the standard `exp` claim.
- **Zero External Dependencies:** Built entirely using Go standard libraries.

## Setup & Testing
This project requires Go 1.20+.

```bash
# Run tests
go test ./auth/... -v
```

## License
MIT License. See the `LICENSE` file for details.

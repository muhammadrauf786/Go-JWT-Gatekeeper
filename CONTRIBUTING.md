# Contributing

Thanks for your interest in Go JWT Gatekeeper.

## Setup

- Go 1.20 or newer
- Clone the repo and run `go test ./auth/... -v`

## Process

- Open an issue first for claim validation, algorithm pinning, or API shape changes.
- Every behaviour change needs tests, including no exp, wrong alg label, empty secret, lowercase bearer, and issuer or audience mismatch.
- Security claims need a forged token test that is rejected, not only valid token tests.
- Standard library only unless a dependency is clearly justified.
- One focused change per pull request, with test output in the description.

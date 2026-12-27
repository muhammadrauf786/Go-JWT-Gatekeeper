# Changelog

## [0.1.0] - 2026-12-27

Initial public release, published 2026-12-27.

Repository created: 2026-08-02. First commit committer date: 2026-05-16, which predates repository creation and is labelled here for honesty, not as the release date.

### Added

- HS256 JWT validation middleware in Go: Bearer extraction, HMAC-SHA256 verification with hmac.Equal, expiry checking, standard http.Handler wrapping, zero dependencies
- Four test cases in one test function, read during the professional publishing check, not run because Go was unavailable in the checking environment
- Professional README and community files, with verified limitations including the unread header, no-exp tokens never expiring, discarded subject claim, unchecked issuer and audience, and unvalidated secret length

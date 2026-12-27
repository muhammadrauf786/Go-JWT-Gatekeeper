# Security Policy

Supported version: v0.1.0, the initial public release.

Known limits: the JWT header is never decoded so alg is not pinned, tokens without exp never expire, iss and aud are not checked, verified claims are not propagated, and secret length is not validated, so an empty secret accepts tokens signed with an empty key. Do not use this as a production auth boundary without hardening. Report security concerns privately through https://muhammadrauf.com/ai-solutions/ with a minimal reproduction.

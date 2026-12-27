## What changed

## How tested

- [ ] `go test ./auth/... -v` passes
- [ ] Edge cases considered: no exp, wrong alg label, empty secret, lowercase bearer, iss and aud mismatch

## Checklist

- [ ] Security claims backed by a rejected forged token test
- [ ] Limitations stay honest in README

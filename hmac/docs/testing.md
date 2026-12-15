# Tests and origin

## Run the tests

From the repository root:

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

It needs `daomai` and a `tigr_sha256` checkout (v0.2.1 or newer) beside this one; `-Daomai` and `-Sha256Dir` override the defaults. The runner builds `tests/test_hmac.tg` natively (the interpreter takes minutes) and runs it.

## Coverage

1442 checks, all pass:

- RFC 4231 cases 1, 2, 3, 6 and 7.
- RFC 5869 appendix A.1 and A.3.
- PBKDF2-HMAC-SHA256 known answers (1, 2 and 4096 iterations).
- Streaming, reset, verification and error cases.
- 1416 differential vectors: 432 HMAC, 864 HKDF and 120 PBKDF2, with SHA-224/256/384/512 and HMAC key lengths from 0 to 200 bytes, around the block sizes.

The differential vectors do not cover `sha512_224` or `sha512_256`.

The vectors were made by Go's `crypto/hmac`, `crypto/hkdf` and `crypto/pbkdf2` (Go 1.27) and re-checked by RustCrypto `hmac` 0.12, `hkdf` 0.12 and `pbkdf2` 0.12. The generators are in [tests/generators](../../tests/generators). The same test also ran as a native Linux x64 binary under WSL Debian.

## Origin

Implemented from RFC 2104, FIPS 198-1, RFC 5869 and RFC 8018. Behavior is compared with RustCrypto `hmac`, `hkdf`, `pbkdf2` (MIT or Apache-2.0) and the Go standard library (BSD-3-Clause); no code was copied from them.

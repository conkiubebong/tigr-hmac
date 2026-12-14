# Module map

**tigr-hmac**: HMAC, HKDF and PBKDF2.

- Distribution: `tigr-hmac`. Import names: `hmac`, `hkdf`, `pbkdf2`.
- Dependency: `tigr-sha256` v0.2.1 (`sha2`: `Hasher`, `new_hasher`, `bytes_to_hex`; `subtle`: `ct_eq_bytes`).

## Capabilities

| Task | Public API | Source owner |
| --- | --- | --- |
| HMAC | `Hmac`, `hmac`, `hmac_verify`, `hmac_sha224/256/384/512` | `hmac/` |
| HKDF | `hkdf`, `hkdf_extract`, `hkdf_expand` | `hkdf.tg` |
| PBKDF2 | `pbkdf2_hmac` | `pbkdf2.tg` |

## Source ownership

- `hmac/__init__.tg`: imports `sha2`, `subtle`.
- `hkdf.tg`: imports `hmac`, `sha2`.
- `pbkdf2.tg`: imports `hmac`.

## Dependencies

- `tigr-sha256`: `sha2` (hmac/__init__.tg, hkdf.tg), `subtle` (hmac/__init__.tg).

## Documentation, tests and benchmarks

- `hmac/docs/`: user documentation; [index](docs/README.md).
- `tests/`: run `tests/run_tests.ps1`; benchmark in `tests/benchmarks/bench_mac.tg`.

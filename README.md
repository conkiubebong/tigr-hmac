# tigr-hmac

Message authentication and key derivation for Tigr: HMAC, HKDF and PBKDF2, over every hash in `tigr-sha256` (SHA-224, SHA-256, SHA-384, SHA-512 and the SHA-512/t variants).

## Capabilities

Install with `daomai install tigr-hmac`. Imports: `hmac`, `hkdf`, `pbkdf2`. Dependency: `tigr-sha256` v0.2.1 (`sha2`, `subtle`). Verified targets: Windows x64 and Linux x64.

| Task | Public API | Source |
| --- | --- | --- |
| HMAC one-shot | `hmac(hash_name, key, data)`, `hmac_sha256(key, data)`, `hmac_sha512`, `hmac_sha224`, `hmac_sha384` | `hmac.tg` |
| HMAC streaming, many MACs under one key | `Hmac(hash_name, key)`: `update`, `update_range`, `digest`, `hexdigest`, `mac(data)`, `verify(tag)`, `reset` | `hmac.tg` |
| Constant-time tag check | `Hmac.verify`, `hmac_verify(hash_name, key, data, tag)` | `hmac.tg` |
| HKDF (RFC 5869) | `hkdf(hash_name, salt, ikm, info, length)`, `hkdf_extract`, `hkdf_expand` | `hkdf.tg` |
| PBKDF2 (RFC 8018) | `pbkdf2_hmac(hash_name, password, salt, iterations, dklen)` | `pbkdf2.tg` |

`hash_name` is `"sha224"`, `"sha256"`, `"sha384"`, `"sha512"`, `"sha512_224"` or `"sha512_256"`. Keys, data and results are `list[int]` of bytes `0..255`. Invalid arguments raise `ValueError` (an HKDF output longer than `255 * HashLen`, PBKDF2 with fewer than 1 iteration).

```tigr
from hmac import hmac_sha256, Hmac
from hkdf import hkdf
from pbkdf2 import pbkdf2_hmac

tag = hmac_sha256([107, 101, 121], [100, 97, 116, 97])
okm = hkdf("sha256", [], [1, 2, 3], [105, 110, 102, 111], 42)
dk = pbkdf2_hmac("sha256", [112, 119], [115, 97, 108, 116], 10000, 32)

m = Hmac("sha256", [107, 101, 121])
m.update([100, 97])
m.update([116, 97])
print(m.verify(tag))          # True, constant-time compare
```

Install the dependency first if your DaoMai does not do it: `daomai install tigr-sha256`.

## Design

- **HMAC keeps the keyed inner and outer states.** The key is hashed and padded once; every MAC copies a prepared state, so a MAC of a short message costs two compressions and PBKDF2 does not repeat the key setup per iteration (RustCrypto's `hmac` does the same with its `Hmac` clone, Go's `hmac.New` re-hashes the pads on `Reset`).
- **One class, any hash.** Tigr has no traits; `Hmac` takes the hash by name and uses `sha2.Hasher`, so the code is written once for the six hashes.
- **Key material is cleared** after the pads are built (best effort; the runtime may hold copies).
- **Small API.** From RustCrypto `hmac`, `hkdf`, `pbkdf2` and Go `crypto/hmac`, `crypto/hkdf`, `crypto/pbkdf2` only the common core is ported. `verify` compares in constant time (Go: `hmac.Equal`; Rust: `verify_slice`).

## Constant time

Verification uses `subtle.ct_eq_bytes` (no early exit, length public). The HMAC data path has no secret-dependent branches or table indexes; the hash underneath is the same. As in `tigr-sha256`: no hardware timing measurement was made, and Tigr guarantees nothing about the generated code.

## Performance

Native release build, DaoMai 0.2.4, Windows x64 (`benchmarks/bench_mac.tg`):

| Operation | Result |
| --- | --- |
| HMAC-SHA256, long message | about 35 MB/s |
| HMAC-SHA512, long message | about 46 MB/s |
| HMAC-SHA256, 8-byte messages under one key | about 64,000 MACs/s |
| PBKDF2-HMAC-SHA256 | about 70,000 iterations/s (600,000 iterations take about 8.5 s) |

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

Needs `daomai` and a `tigr-sha256` checkout beside this one (v0.2.1 or newer). The runner builds `tests/test_hmac.tg` natively (the interpreter takes minutes) and runs it: 1442 checks, all pass. They are RFC 4231 cases 1, 2, 3, 6 and 7, RFC 5869 appendix A.1 and A.3, PBKDF2-HMAC-SHA256 answers (1, 2, 4096 iterations), error cases, and 1416 differential vectors (432 HMAC, 864 HKDF, 120 PBKDF2; SHA-224/256/384/512; key lengths 0 to 200, around the block sizes). The vectors were made by Go's `crypto/hmac`, `crypto/hkdf`, `crypto/pbkdf2` (Go 1.27) and re-checked by RustCrypto `hmac` 0.12, `hkdf` 0.12, `pbkdf2` 0.12 (`tests/generators/`). The same test also ran as a native Linux x64 binary under WSL Debian.

## Origin

Implemented from RFC 2104, FIPS 198-1, RFC 5869 and RFC 8018. Behavior is compared with RustCrypto `hmac`, `hkdf`, `pbkdf2` (MIT or Apache-2.0) and the Go standard library (BSD-3-Clause); no code was copied from them.

## Licenses

- [LICENSE-MIT](LICENSE-MIT)
- [LICENSE-APACHE](LICENSE-APACHE)

# Design and constant time

## Design

- **HMAC keeps the keyed inner and outer states.** The key is hashed and padded once; every MAC copies a prepared state, so a MAC of a short message costs two compressions and PBKDF2 does not repeat the key setup per iteration.
- **One class, any hash.** Tigr has no traits; `Hmac` takes the hash by name and uses `sha2.Hasher`, so the code is written once for the six hashes.
- **Key material is cleared** after the pads are built (best effort; the runtime may hold copies). Your own `key` list is not modified.
- **Small API.** From RustCrypto `hmac`, `hkdf`, `pbkdf2` and Go `crypto/hmac`, `crypto/hkdf`, `crypto/pbkdf2` only the common core is ported. `verify` compares in constant time (Go: `hmac.Equal`; Rust: `verify_slice`).

## Constant time

Verification uses `subtle.ct_eq_bytes` (no early exit, length public). The HMAC data path has no secret-dependent branches or table indexes; the hash underneath is the same. As in `tigr_sha256`: no hardware timing measurement was made, and Tigr guarantees nothing about the generated code.

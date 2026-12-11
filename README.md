# tigr-hmac

HMAC-SHA224/256/384/512, HKDF extract/expand, and PBKDF2 in pure Tigr. Keys and data are `list[int]` of byte values 0–255.

## Install

```
daomai install tigr-hmac
```

## Quick start

```tigr
from hmac import hmac_sha256, Hmac
from hkdf import hkdf
from pbkdf2 import pbkdf2_hmac

# One-shot HMAC-SHA256
key: list[int] = [1, 2, 3, 4]
msg: list[int] = [104, 101, 108, 108, 111]
tag: list[int] = hmac_sha256(key, msg)

# Streaming HMAC
m: Hmac = Hmac("sha512", key)
m.update(msg)
tag2: list[int] = m.digest()

# HKDF key derivation
okm: list[int] = hkdf("sha256", [], key, [], 32)

# PBKDF2
dk: list[int] = pbkdf2_hmac("sha256", key, msg, 100000, 32)
```

## API

### `hmac_sha256(key: list[int], data: list[int]) -> list[int]`
Compute HMAC-SHA256; returns 32 bytes.

### `hmac_sha512(key: list[int], data: list[int]) -> list[int]`
Compute HMAC-SHA512; returns 64 bytes.

### `hmac_sha224(key: list[int], data: list[int]) -> list[int]`
Compute HMAC-SHA224; returns 28 bytes.

### `hmac_sha384(key: list[int], data: list[int]) -> list[int]`
Compute HMAC-SHA384; returns 48 bytes.

### `hmac(hash_name: str, key: list[int], data: list[int]) -> list[int]`
Compute HMAC with any supported hash name (`"sha256"`, `"sha512"`, etc.).

### `hmac_verify(hash_name: str, key: list[int], data: list[int], tag: list[int]) -> bool`
Constant-time comparison of a computed tag against a received one.

### `Hmac`
Streaming HMAC over any hash. Reuse across messages under the same key — the keyed inner/outer states are computed once.

- `__init__(hash_name: str, key: list[int])` — Create a new HMAC state.
- `update(data: list[int]) -> None` — Feed bytes.
- `digest() -> list[int]` — Tag for all data absorbed so far (state unchanged).
- `hexdigest() -> str` — Hex-encoded tag.
- `mac(data: list[int]) -> list[int]` — Tag for `data` only, independent of streaming state.
- `verify(tag: list[int]) -> bool` — Constant-time check against streaming digest.
- `reset() -> None` — Reset to the initial keyed state.

### `hkdf(hash_name: str, salt: list[int], ikm: list[int], info: list[int], length: int) -> list[int]`
HKDF extract-and-expand (RFC 5869). Returns `length` output bytes.

### `hkdf_extract(hash_name: str, salt: list[int], ikm: list[int]) -> list[int]`
HKDF extract step only; returns a pseudorandom key (PRK).

### `hkdf_expand(hash_name: str, prk: list[int], info: list[int], length: int) -> list[int]`
HKDF expand step only.

### `pbkdf2_hmac(hash_name: str, password: list[int], salt: list[int], iterations: int, dklen: int) -> list[int]`
PBKDF2 with HMAC (RFC 8018). `iterations` must be ≥ 1.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ✅ |

## License
MIT or Apache-2.0 — see LICENSE files.

# tigr_hmac

Message authentication and key derivation for Tigr: HMAC, HKDF and PBKDF2 over the SHA-2 family of `tigr_sha256` (SHA-224, SHA-256, SHA-384, SHA-512 and the SHA-512/t variants). Tested on Windows x64 and Linux x64.

## Install

```
daomai install tigr_hmac
```

It depends on `tigr_sha256` v0.2.1 (`sha2`, `subtle`). If your DaoMai does not install dependencies, run `daomai install tigr_sha256` first.

## Quick start

```tigr
from hmac import hmac_sha256, hmac_verify

def main() -> None:
    key: list[int] = [107, 101, 121]           # "key"
    data: list[int] = [100, 97, 116, 97]       # "data"
    tag = hmac_sha256(key, data)
    print(len(tag))                            # 32
    print(hmac_verify("sha256", key, data, tag))   # True, constant-time compare

main()
```

Keys, data and results are `list[int]` of bytes (0 to 255).

## Imports

| Import | Gives | Page |
|---|---|---|
| `hmac` | HMAC, one-shot and streaming, tag verification | [HMAC](hmac/docs/hmac.md) |
| `hkdf` | HKDF (RFC 5869) | [Key derivation](hmac/docs/kdf.md#hkdf) |
| `pbkdf2` | PBKDF2 (RFC 8018) | [Key derivation](hmac/docs/kdf.md#pbkdf2) |

PBKDF2 is slow in Tigr compared with native libraries; see [performance](hmac/docs/performance.md) before choosing an iteration count.

Full index: [hmac/docs/README.md](hmac/docs/README.md). Licence: [MIT](hmac/LICENSE-MIT) or [Apache-2.0](hmac/LICENSE-APACHE).

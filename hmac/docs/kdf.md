# Key derivation

See [hash names](README.md#hash-names) for `hash_name`.

## HKDF

Use HKDF (RFC 5869) to derive keys from material that is already high in entropy, such as a shared secret.

| Function | Gives |
|---|---|
| `hkdf(hash_name, salt, ikm, info, length)` | extract, then expand |
| `hkdf_extract(hash_name, salt, ikm)` | the pseudo-random key; an empty salt means one digest length of zero bytes |
| `hkdf_expand(hash_name, prk, info, length)` | `length` bytes of output keying material |

`length` must be from 0 to 255 times the digest size (8160 bytes for SHA-256), otherwise `ValueError` is raised.

```tigr
from hkdf import hkdf, hkdf_extract, hkdf_expand

def main() -> None:
    salt: list[int] = []
    secret: list[int] = [1, 2, 3]
    info: list[int] = [105, 110, 102, 111]
    okm = hkdf("sha256", salt, secret, info, 42)
    prk = hkdf_extract("sha256", salt, secret)
    print(len(okm))                                        # 42
    print(okm == hkdf_expand("sha256", prk, info, 42))     # True

main()
```

## PBKDF2

`pbkdf2_hmac(hash_name, password, salt, iterations, dklen)` derives `dklen` bytes from a password (RFC 8018). `iterations` below 1 or a negative `dklen` raise `ValueError`.

```tigr
from pbkdf2 import pbkdf2_hmac

def main() -> None:
    password: list[int] = [112, 119]
    salt: list[int] = [115, 97, 108, 116]
    dk = pbkdf2_hmac("sha256", password, salt, 10000, 32)
    print(len(dk))                     # 32

main()
```

Pick the iteration count with [the measured speed](performance.md) in mind, and run the derivation off the UI thread. The module does not generate salts.

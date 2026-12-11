# tigr-hmac

HMAC, HKDF and PBKDF2 message authentication and key derivation for Tigr.

## Install

```sh
daomai install tigr-hmac
```

## Import

```python
import hmac
```

## Origin

Implemented from RFC 2104, RFC 5869 and RFC 8018; behavior compared with RustCrypto hmac/hkdf/pbkdf2 and Go crypto/hmac, crypto/hkdf, crypto/pbkdf2.

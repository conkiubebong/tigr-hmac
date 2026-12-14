# tigr-hmac documentation

- [HMAC](hmac.md): one-shot, streaming, many MACs under one key, verification.
- [Key derivation](kdf.md): HKDF and PBKDF2.
- [Design and constant time](design.md): why the code is written this way, and the limits of the guarantee.
- [Performance](performance.md): measured speed.
- [Tests and origin](testing.md): how to run the tests, what they cover, where the algorithms come from.

Keys, data and results are `list[int]` with values 0 to 255.

## Hash names

`hash_name` is `"sha224"`, `"sha256"`, `"sha384"`, `"sha512"`, `"sha512_224"` or `"sha512_256"`. It is passed to `new_hasher` of `tigr-sha256`, which also accepts upper case and `-` or `/` in place of `_`. An unknown name raises `ValueError`.

## Platforms

The tests are run on Windows x64 and Linux x64. Other targets have not been verified.

## Where the code is

The [module map](../MODULE_MAP.md) lists each file and its public names.

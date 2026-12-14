# HMAC

## One-shot

`hmac(hash_name, key, data)` returns the tag. `hmac_sha224`, `hmac_sha256`, `hmac_sha384` and `hmac_sha512` take `(key, data)`. See [hash names](README.md#hash-names).

```tigr
from hmac import hmac, hmac_sha512

def main() -> None:
    key: list[int] = [107, 101, 121]
    data: list[int] = [100, 97, 116, 97]
    print(len(hmac_sha512(key, data)))             # 64
    print(len(hmac("sha512_256", key, data)))      # 32

main()
```

## Streaming

Use `Hmac(hash_name, key)` when the data arrives in pieces.

```tigr
from hmac import Hmac, hmac_sha256

def main() -> None:
    key: list[int] = [107, 101, 121]
    m = Hmac("sha256", key)
    m.update([100, 97])
    m.update([116, 97])
    print(m.digest() == hmac_sha256(key, [100, 97, 116, 97]))   # True
    print(len(m.hexdigest()))                                   # 64

main()
```

## Many MACs under one key

`mac(data)` returns the tag of `data` alone and leaves the streaming state untouched. The key is prepared once, when the object is created.

```tigr
from hmac import Hmac

def main() -> None:
    m = Hmac("sha256", [107, 101, 121])
    for message in [[1], [2], [3]]:
        print(len(m.mac(message)))     # 32

main()
```

## Verifying a tag

Do not compare tags with `==`. `Hmac.verify(tag)` checks a tag against the streaming state, and `hmac_verify(hash_name, key, data, tag)` does it in one call. Both compare in constant time and return `False` when the length differs, so a truncated tag is rejected.

```tigr
from hmac import Hmac, hmac_sha256

def main() -> None:
    key: list[int] = [107, 101, 121]
    tag = hmac_sha256(key, [1, 2, 3])
    m = Hmac("sha256", key)
    m.update([1, 2, 3])
    print(m.verify(tag))               # True
    tag[0] = tag[0] ^ 1
    print(m.verify(tag))               # False

main()
```

## Members of `Hmac`

| Member | Effect |
|---|---|
| `update(data)` | add bytes |
| `update_range(data, start, end)` | add `data[start:end]` without copying |
| `digest()`, `hexdigest()` | tag of everything added so far; more data may follow |
| `verify(tag)` | constant-time check of `tag` against `digest()` |
| `mac(data)` | tag of `data` alone, independent of the streaming state |
| `reset()` | discard the streaming data, keep the key |
| `block_size`, `digest_size` | sizes of the hash, in bytes |

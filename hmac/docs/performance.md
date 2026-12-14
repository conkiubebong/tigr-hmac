# Performance

Native release build, DaoMai 0.2.4, Windows x64, with [bench_mac.tg](../../tests/benchmarks/bench_mac.tg). Figures from other compiler versions or machines will differ.

| Operation | Result |
| --- | --- |
| HMAC-SHA256, long message | about 35 MB/s |
| HMAC-SHA512, long message | about 46 MB/s |
| HMAC-SHA256, 8-byte messages under one key | about 64,000 MACs/s |
| PBKDF2-HMAC-SHA256 | about 70,000 iterations/s (600,000 iterations take about 8.5 s) |

Build the benchmark from the repository root, with `tigr-sha256` checked out beside it:

```sh
daomai build tests/benchmarks/bench_mac.tg --path . --path ../tigr-sha256 --release -o bench.exe
```

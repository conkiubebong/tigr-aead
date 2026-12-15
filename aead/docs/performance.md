# Performance and design

## Measured throughput

Native release build, DaoMai 0.2.4, Windows x64, 1 MiB messages, with [bench_aead.tg](../../tests/benchmarks/bench_aead.tg). GHASH was measured at about 10 MB/s and one AES block stream at about 14 MB/s. Figures from other compiler versions or machines will differ.

| Cipher | seal / open |
| --- | --- |
| ChaCha20-Poly1305 | about 15-16 MB/s |
| AES-128-GCM | about 5-6 MB/s (about 1.8 before the AES rewrite) |
| AES-256-GCM | about 4-5 MB/s |

Build the benchmark from the repository root, with `tigr_sha256` checked out beside it:

```sh
daomai build tests/benchmarks/bench_aead.tg --path . --path ../tigr_sha256 --release -o bench.exe
```

## Design

- **Go's `cipher.AEAD` shape in one class.** Tigr has no interfaces; `Aead` holds the choice and forwards. `seal` appends the tag like Go, instead of returning it separately like RustCrypto's detached mode.
- **Constant-time tag check** through `subtle.ct_eq_bytes`; failure releases no plaintext.
- **GHASH is bit-serial with masks** (no table indexed by secret data). It is slower than a table or carry-less multiply, and about as fast as AES here.
- **AES keeps the S-box**, derived from its definition at load time. See [the limits](constant-time.md).
- **ChaCha20 and Poly1305 use plain `int`** words masked to 32 bits and 26-bit limbs.

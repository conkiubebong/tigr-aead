# tigr-aead

Authenticated encryption for Tigr: AES-GCM, ChaCha20-Poly1305 and XChaCha20-Poly1305, with the building blocks AES, ChaCha20 and Poly1305, behind one small interface.

## Capabilities

Install with `daomai install tigr-aead`. Imports: `aead`, `aes`, `aes_gcm`, `chacha20`, `poly1305`, `chacha20poly1305`. Dependency: `tigr-sha256` (`subtle` for the constant-time tag compare). Verified targets: Windows x64 and Linux x64.

| Task | Public API | Source |
| --- | --- | --- |
| One interface over all AEADs | `new_aead(name, key)` with `seal`, `open`, `try_open`, `nonce_size`, `tag_size`, `overhead` | `aead.tg` |
| AES-128/192/256 block cipher | `Aes(key)`: `encrypt_block`, `decrypt_block`, `encrypt_at` | `aes.tg` |
| AES-GCM (any nonce length, 12 recommended) | `AesGcm(key)`: `seal`, `open` | `aes_gcm.tg` |
| ChaCha20 stream, HChaCha20 | `chacha20_xor`, `chacha20_block`, `hchacha20` | `chacha20.tg` |
| Poly1305 | `poly1305(key, msg)`, `Poly1305` | `poly1305.tg` |
| ChaCha20-Poly1305 (RFC 8439), XChaCha20-Poly1305 | `ChaCha20Poly1305(key)`, `new_xchacha20poly1305(key)` | `chacha20poly1305.tg` |

Names for `new_aead`: `aes-128-gcm`, `aes-192-gcm`, `aes-256-gcm`, `chacha20-poly1305`, `xchacha20-poly1305`. Keys, nonces, data and results are `list[int]` of bytes. `seal` returns ciphertext followed by the 16-byte tag. `open` raises `ValueError` when authentication fails and returns nothing of the plaintext; `try_open` returns an `OpenResult` with `ok` and `plaintext` instead.

```tigr
from aead import new_aead

a = new_aead("chacha20-poly1305", key32)
sealed = a.seal(nonce12, [104, 105], [1, 2, 3])      # plaintext "hi", additional data [1, 2, 3]
r = a.try_open(nonce12, sealed, [1, 2, 3])
print(r.ok)
```

Never reuse a key and nonce pair. The module does not generate nonces or keys; it has no secure random source.

## Design

- **Go's `cipher.AEAD` shape in one class.** Tigr has no interfaces; `Aead` holds the choice and forwards. `seal` appends the tag like Go, instead of returning it separately like RustCrypto's detached mode.
- **Constant-time tag check** through `subtle.ct_eq_bytes`; failure releases no plaintext.
- **GHASH is bit-serial with masks** (no table indexed by secret data). It is slower than a table or carry-less multiply, and about as fast as AES here.
- **AES keeps the 256-byte S-box**, derived from its definition at load time. See the limits below.
- **ChaCha20 and Poly1305 use plain `int`** words masked to 32 bits and 26-bit limbs.

## Constant time: what is and is not claimed

- ChaCha20, Poly1305, GHASH and the tag compare use no secret-dependent branch or table index.
- AES indexes the S-box by secret bytes, so it is exposed to cache-timing attacks (the classic weakness of software AES). The table is small (4 cache lines), which makes such attacks harder but not impossible. Where an attacker can time your process, use ChaCha20-Poly1305.
- Tigr gives no guarantee about generated code and no hardware timing measurements were made.
- `Aes.decrypt_block` is not tuned and is not used by GCM or the AEADs.

## Performance

Native release build, DaoMai 0.2.4, Windows x64, 1 MiB messages (`benchmarks/bench_aead.tg`; GHASH measured at about 10 MB/s and one AES block stream at about 14 MB/s):

| Cipher | seal / open |
| --- | --- |
| ChaCha20-Poly1305 | about 15-16 MB/s |
| AES-128-GCM | about 5-6 MB/s (about 1.8 before the AES rewrite) |
| AES-256-GCM | about 4-5 MB/s |

## Tests

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

with `tigr-sha256` checked out beside this repository. `tests/test_aead.tg`: 1141 checks, all pass, on Windows x64 and as a native Linux x64 binary under WSL Debian. They are FIPS 197 appendix C, NIST/McGrew-Viega GCM test cases 1-4, 13, 14, RFC 8439 sections 2.3.2, 2.4.2, 2.5.2 and 2.8.2, the XChaCha20 HChaCha20 vector, tamper and wrong-AAD rejection, and 677 differential vectors: AES blocks, GCM (key sizes 128/192/256, nonce sizes 1 to 60 bytes, lengths around block boundaries), ChaCha20-Poly1305, XChaCha20-Poly1305, Poly1305 (including all-ones keys), ChaCha20 streams, HChaCha20. They come from Go (`crypto/aes`, `crypto/cipher`, `golang.org/x/crypto` chacha20, chacha20poly1305, poly1305) and were re-checked by RustCrypto `aes`, `aes-gcm`, `chacha20poly1305`, `chacha20`, `poly1305` (GCM lines with nonces other than 12 bytes are Go only). Generators: `tests/generators/`.

## Origin

Implemented from FIPS 197, NIST SP 800-38D, RFC 8439 and draft-irtf-cfrg-xchacha. Behavior compared with Go (BSD-3-Clause) and RustCrypto (MIT or Apache-2.0); no code was copied.

## Licenses

- [LICENSE-MIT](LICENSE-MIT)
- [LICENSE-APACHE](LICENSE-APACHE)

# tigr_aead

Authenticated encryption for Tigr: AES-GCM, ChaCha20-Poly1305 and XChaCha20-Poly1305 behind one small interface, plus the building blocks AES, ChaCha20 and Poly1305. Tested on Windows x64 and Linux x64.

## Install

```
daomai install tigr_aead
```

It depends on `tigr_sha256` (`subtle`, for the constant-time tag compare).

## Quick start

```tigr
from aead import new_aead

def main() -> None:
    key: list[int] = [7] * 32        # demo only: use a secret random key
    nonce: list[int] = [1] * 12      # never reuse a nonce with the same key
    a = new_aead("chacha20-poly1305", key)
    sealed = a.seal(nonce, [104, 105], [1, 2, 3])   # plaintext "hi", additional data [1, 2, 3]
    r = a.try_open(nonce, sealed, [1, 2, 3])
    print(r.ok)                      # True

main()
```

Keys, nonces, data and results are `list[int]` of bytes (0 to 255). Never reuse a key and nonce pair. The module does not generate nonces or keys.

## Imports

| Import | Gives | Page |
|---|---|---|
| `aead` | one interface over all the AEADs | [The `aead` interface](aead/docs/aead.md) |
| `aes_gcm` | AES-GCM | [Ciphers](aead/docs/ciphers.md#aes-gcm) |
| `chacha20poly1305` | ChaCha20-Poly1305, XChaCha20-Poly1305 | [Ciphers](aead/docs/ciphers.md#chacha20-poly1305-and-xchacha20-poly1305) |
| `aes` | AES block cipher | [Ciphers](aead/docs/ciphers.md#aes-block-cipher) |
| `chacha20` | ChaCha20 stream and HChaCha20 | [Ciphers](aead/docs/ciphers.md#chacha20) |
| `poly1305` | Poly1305 one-time authenticator | [Ciphers](aead/docs/ciphers.md#poly1305) |

Read [what is and is not constant time](aead/docs/constant-time.md) before using AES where an attacker can time your process.

Full index: [aead/docs/README.md](aead/docs/README.md). Licence: [MIT](aead/LICENSE-MIT) or [Apache-2.0](aead/LICENSE-APACHE).

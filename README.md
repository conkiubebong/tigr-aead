# tigr-aead

Authenticated encryption (AEAD) for Tigr: AES-128-GCM, AES-192-GCM, AES-256-GCM, ChaCha20-Poly1305 and XChaCha20-Poly1305. Encrypt and authenticate data in one step; decryption fails loudly when ciphertext has been tampered with. Runs on Windows x64 and Linux x64.

## Install

```
daomai install tigr-aead
```

## Quick start

```tigr
from aead import new_aead

key: list[int] = [0] * 32          # 32 bytes for AES-256-GCM
nonce: list[int] = [0] * 12        # 12-byte nonce — never reuse with the same key
plaintext: list[int] = [72, 101, 108, 108, 111]  # b"Hello"
aad: list[int] = []                # optional associated data

a = new_aead("aes-256-gcm", key)
sealed: list[int] = a.seal(nonce, plaintext, aad)   # ciphertext + 16-byte tag
plain: list[int] = a.open(nonce, sealed, aad)        # raises ValueError if tampered

# Non-raising variant
result = a.try_open(nonce, sealed, aad)
if result.ok:
    print("decrypted")
```

## API

### `new_aead(name: str, key: list[int]) -> Aead`
Create an AEAD instance. `name` is one of `"aes-128-gcm"`, `"aes-192-gcm"`, `"aes-256-gcm"`, `"chacha20-poly1305"`, `"xchacha20-poly1305"`. Raises `ValueError` for a wrong key length.

### `Aead`
Holds the cipher and exposes `nonce_size`, `tag_size` and `overhead`.

### `Aead.seal(nonce: list[int], plaintext: list[int], aad: list[int]) -> list[int]`
Encrypt and authenticate. Returns ciphertext followed by the 16-byte authentication tag.

### `Aead.open(nonce: list[int], sealed: list[int], aad: list[int]) -> list[int]`
Decrypt and verify. Raises `ValueError` when authentication fails.

### `Aead.try_open(nonce: list[int], sealed: list[int], aad: list[int]) -> OpenResult`
Non-raising variant of `open`. Returns an `OpenResult` with `ok: bool` and `plaintext: list[int]`.

### `OpenResult`
Result type for `try_open`. Fields: `ok: bool`, `plaintext: list[int]`.

## Platform support

| Platform | Status |
|----------|--------|
| Windows x64 | ✅ |
| Linux x64 | ✅ |
| Android ARM64 | ❌ |

## License
MIT or Apache-2.0 — see LICENSE files.

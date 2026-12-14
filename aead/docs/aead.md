# The `aead` interface

`new_aead(name, key)` returns an `Aead` object. The same calls work for every algorithm.

| Name | Key bytes | Nonce bytes |
|---|---|---|
| `aes-128-gcm` | 16 | 12 recommended (any non-empty length) |
| `aes-192-gcm` | 24 | 12 recommended (any non-empty length) |
| `aes-256-gcm` | 32 | 12 recommended (any non-empty length) |
| `chacha20-poly1305` | 32 | exactly 12 |
| `xchacha20-poly1305` | 32 | exactly 24 |

Upper case is accepted, and `_` may be written for `-`. An unknown name or a wrong key length raises `ValueError`.

## Seal and open

```tigr
from aead import new_aead

def main() -> None:
    key: list[int] = [7] * 32        # demo only: use a secret random key
    a = new_aead("aes-256-gcm", key)
    nonce: list[int] = [1] * a.nonce_size
    plaintext: list[int] = [104, 101, 108, 108, 111]
    header: list[int] = [118, 49]    # authenticated, not encrypted
    sealed = a.seal(nonce, plaintext, header)
    print(len(sealed))               # 21: ciphertext followed by the 16-byte tag
    print(a.open(nonce, sealed, header) == plaintext)   # True

main()
```

Pass `[]` when there is no additional data.

## Failed authentication

`open` raises `ValueError` when authentication fails and returns nothing of the plaintext. `try_open` returns an `OpenResult` with `ok` and `plaintext` instead; on failure `plaintext` is empty.

```tigr
from aead import new_aead

def main() -> None:
    a = new_aead("xchacha20-poly1305", [7] * 32)
    nonce: list[int] = [1] * a.nonce_size
    sealed = a.seal(nonce, [1, 2, 3], [])
    sealed[0] = sealed[0] ^ 1        # tamper with one byte
    r = a.try_open(nonce, sealed, [])
    print(r.ok)                      # False
    print(len(r.plaintext))          # 0

main()
```

`try_open` turns every `ValueError` from `open` into `ok == False`, so a nonce of the wrong length or a message shorter than the tag is reported the same way as a forged tag.

## Members

| Member | Meaning |
|---|---|
| `seal(nonce, plaintext, aad)` | ciphertext followed by the tag |
| `open(nonce, sealed, aad)` | plaintext, or `ValueError` |
| `try_open(nonce, sealed, aad)` | `OpenResult` |
| `name` | the name you passed |
| `key_size` | length of the key in bytes |
| `nonce_size` | 12, or 24 for XChaCha20-Poly1305 |
| `tag_size`, `overhead` | 16 |

Never reuse a key and nonce pair. The module does not generate nonces or keys; it has no secure random source.

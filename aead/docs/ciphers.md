# Ciphers

The types behind the [`aead` interface](aead.md), and the primitives they are built from. All sizes are in bytes. Invalid key or nonce lengths raise `ValueError` except where noted.

## AES-GCM

`AesGcm(key)` takes a 16, 24 or 32 byte key. `seal(nonce, plaintext, aad)` returns ciphertext followed by the 16-byte tag; `open(nonce, sealed, aad)` returns the plaintext or raises `ValueError`. Any non-empty nonce length is accepted; 12 is recommended.

```tigr
from aes_gcm import AesGcm

def main() -> None:
    g = AesGcm([7] * 16)             # demo key
    nonce: list[int] = [1] * 12
    sealed = g.seal(nonce, [1, 2, 3], [])
    print(g.open(nonce, sealed, []) == [1, 2, 3])       # True

main()
```

The same file also defines `Ghash`, the GCM authentication hash.

## ChaCha20-Poly1305 and XChaCha20-Poly1305

`ChaCha20Poly1305(key)` is the RFC 8439 construction with a 32-byte key and a 12-byte nonce. `new_xchacha20poly1305(key)` returns the same class set up for 24-byte nonces.

```tigr
from chacha20poly1305 import ChaCha20Poly1305, new_xchacha20poly1305

def main() -> None:
    key: list[int] = [7] * 32        # demo key
    a = ChaCha20Poly1305(key)
    sealed = a.seal([1] * 12, [1, 2, 3], [])
    print(a.open([1] * 12, sealed, []) == [1, 2, 3])    # True
    x = new_xchacha20poly1305(key)
    print(len(x.seal([1] * 24, [1, 2, 3], [])))         # 19

main()
```

## AES block cipher

`Aes(key)` encrypts single 16-byte blocks. It is not an encryption mode: use `AesGcm` for messages.

| Method | Effect |
|---|---|
| `encrypt_block(block)` | encrypt a 16-byte block |
| `encrypt_at(data, off)` | encrypt `data[off:off+16]` |
| `decrypt_block(block)` | inverse of `encrypt_block`; not tuned for speed and not used by the AEADs |

```tigr
from aes import Aes

def main() -> None:
    c = Aes([7] * 32)
    block: list[int] = [0] * 16
    print(c.decrypt_block(c.encrypt_block(block)) == block)   # True

main()
```

## ChaCha20

| Function | Gives |
|---|---|
| `chacha20_xor(key, nonce, counter, data)` | `data` XOR keystream, starting at block `counter`; the same call decrypts |
| `chacha20_block(key, nonce, counter)` | one 64-byte keystream block |
| `hchacha20(key, nonce16)` | the 32-byte XChaCha20 subkey |

The key is 32 bytes and the nonce 12 bytes (`hchacha20` takes 16). `chacha20_xor` and `hchacha20` check these lengths; `chacha20_block` does not, so check them yourself. The block counter is 32 bits and wraps around. This is a stream cipher without authentication.

```tigr
from chacha20 import chacha20_xor

def main() -> None:
    key: list[int] = [7] * 32        # demo key
    nonce: list[int] = [1] * 12
    ct = chacha20_xor(key, nonce, 1, [104, 105])
    print(chacha20_xor(key, nonce, 1, ct) == [104, 105])   # True

main()
```

## Poly1305

`poly1305(key, message)` returns the 16-byte tag for a 32-byte key. A Poly1305 key must never be used for two messages.

For data that arrives in pieces use the `Poly1305(key)` class: call `update(data)` any number of times, then `finalize()` once. `finalize()` consumes the state.

```tigr
from poly1305 import Poly1305, poly1305

def main() -> None:
    key: list[int] = [7] * 32        # demo key
    p = Poly1305(key)
    p.update([1, 2])
    p.update([3])
    print(p.finalize() == poly1305(key, [1, 2, 3]))        # True

main()
```

To check a received tag, compare with `ct_eq_bytes` from the `subtle` module of `tigr_sha256`, not with `==`.

# Module map

**tigr-aead**: authenticated encryption.

- Distribution: `tigr-aead`. Imports: `aead`, `aes`, `aes_gcm`, `chacha20`, `poly1305`, `chacha20poly1305`.
- Dependency: `tigr-sha256` (`subtle`: `ct_eq_bytes`).

## Capabilities

| Task | Public API | Source owner |
| --- | --- | --- |
| Unified AEAD | `new_aead`, `Aead`, `OpenResult` | `aead/` |
| AES | `Aes` | `aes.tg` |
| AES-GCM | `AesGcm`, `Ghash` | `aes_gcm.tg` |
| ChaCha20 | `chacha20_xor`, `chacha20_block`, `hchacha20` | `chacha20.tg` |
| Poly1305 | `Poly1305`, `poly1305` | `poly1305.tg` |
| ChaCha20-Poly1305 | `ChaCha20Poly1305`, `new_xchacha20poly1305` | `chacha20poly1305.tg` |

## Source ownership and imports

- `aead/__init__.tg`: `aes_gcm`, `chacha20poly1305`.
- `aes_gcm.tg`: `aes`, `subtle` (tigr-sha256).
- `chacha20poly1305.tg`: `chacha20`, `poly1305`, `subtle` (tigr-sha256).
- `aes.tg`, `chacha20.tg`, `poly1305.tg`: no imports.

## Documentation, tests and benchmarks

- `aead/docs/`: user documentation; [index](docs/README.md).
- `tests/`: run `tests/run_tests.ps1`; benchmark in `tests/benchmarks/bench_aead.tg`.

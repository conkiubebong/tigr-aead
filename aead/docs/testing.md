# Tests and origin

## Run the tests

From the repository root, with `tigr-sha256` checked out beside it:

```sh
powershell -NoProfile -ExecutionPolicy Bypass -File tests/run_tests.ps1
```

The runner builds `tests/test_aead.tg` natively (`--release`) and runs it. Pass `-Daomai path\to\daomai.exe` if `daomai` is not on `PATH`.

## Coverage

1141 checks, all pass, on Windows x64 and as a native Linux x64 binary under WSL Debian:

- FIPS 197 appendix C.
- NIST (McGrew-Viega) GCM test cases 1 to 4, 13 and 14.
- RFC 8439 sections 2.3.2, 2.4.2, 2.5.2 and 2.8.2.
- The XChaCha20 HChaCha20 vector.
- Tamper and wrong-additional-data rejection.
- 677 differential vectors: AES blocks, GCM (key sizes 128/192/256, nonce sizes 1 to 60 bytes, lengths around block boundaries), ChaCha20-Poly1305, XChaCha20-Poly1305, Poly1305 (including all-ones keys), ChaCha20 streams and HChaCha20.

The vectors come from Go (`crypto/aes`, `crypto/cipher`, and the `golang.org/x/crypto` packages chacha20, chacha20poly1305 and poly1305) and were re-checked by RustCrypto `aes`, `aes-gcm`, `chacha20poly1305`, `chacha20` and `poly1305`. GCM lines with nonces other than 12 bytes are Go only. The generators are in [tests/generators](../../tests/generators).

## Origin

Implemented from FIPS 197, NIST SP 800-38D, RFC 8439 and draft-irtf-cfrg-xchacha. Behavior was compared with Go (BSD-3-Clause) and RustCrypto (MIT or Apache-2.0); no code was copied.

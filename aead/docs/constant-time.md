# Constant time: what is and is not claimed

- ChaCha20, Poly1305, GHASH and the tag compare use no secret-dependent branch or table index. The tag compare is `subtle.ct_eq_bytes` from `tigr-sha256`; a failed check releases no plaintext.
- AES indexes the S-box by secret bytes, so it is exposed to cache-timing attacks (the classic weakness of software AES). The table has 256 entries, which is small, but that only makes such attacks harder, not impossible. Where an attacker can time your process, use ChaCha20-Poly1305.
- Tigr gives no guarantee about generated code and no hardware timing measurements were made.
- `Aes.decrypt_block` is not tuned and is not used by GCM or the AEADs.

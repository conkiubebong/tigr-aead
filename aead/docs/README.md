# tigr-aead documentation

- [The `aead` interface](aead.md): choosing an algorithm, sealing, opening, errors.
- [Ciphers](ciphers.md): AES-GCM, ChaCha20-Poly1305, AES, ChaCha20 and Poly1305 used directly.
- [Constant time](constant-time.md): what is and is not claimed.
- [Performance and design](performance.md): measured throughput and why the code is written this way.
- [Tests and origin](testing.md): how to run the tests, what they cover, where the algorithms come from.

Keys, nonces, data and results are `list[int]` with values 0 to 255.

## Platforms

The tests are run on Windows x64 and Linux x64. Other targets have not been verified.

## Where the code is

The [module map](../MODULE_MAP.md) lists each file and its public names.

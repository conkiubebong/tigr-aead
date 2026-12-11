// Cross-checks tests/vectors/aead.txt (made by Go) with RustCrypto: aes,
// aes-gcm, chacha20poly1305 (incl. XChaCha), chacha20 and poly1305.
// GCM lines with a nonce that is not 12 bytes are skipped (Go only).
// Usage: cargo run --release -- ../../vectors/aead.txt
use aes::cipher::BlockEncrypt;
use aes_gcm::aead::{Aead, KeyInit, Payload};
use chacha20::cipher::{KeyIvInit, StreamCipher, StreamCipherSeek};

fn main() {
    let path = std::env::args().nth(1).expect("vector file");
    let text = std::fs::read_to_string(path).unwrap();
    let mut counts = std::collections::BTreeMap::new();
    let mut skipped = 0;
    for line in text.lines() {
        let f: Vec<&str> = line.split('\t').collect();
        let d = |i: usize| hex::decode(f[i]).unwrap();
        match f[0] {
            "aes" => {
                let key = d(1);
                let mut b = aes::Block::clone_from_slice(&d(2));
                match key.len() {
                    16 => aes::Aes128::new_from_slice(&key).unwrap().encrypt_block(&mut b),
                    24 => aes::Aes192::new_from_slice(&key).unwrap().encrypt_block(&mut b),
                    _ => aes::Aes256::new_from_slice(&key).unwrap().encrypt_block(&mut b),
                }
                assert_eq!(hex::encode(b), f[3]);
            }
            "gcm" => {
                let (key, nonce, pt, aad) = (d(1), d(2), d(3), d(4));
                if nonce.len() != 12 {
                    skipped += 1;
                    continue;
                }
                let p = Payload { msg: &pt, aad: &aad };
                let n = aes_gcm::Nonce::from_slice(&nonce);
                let out = match key.len() {
                    16 => aes_gcm::Aes128Gcm::new_from_slice(&key).unwrap().encrypt(n, p).unwrap(),
                    24 => aes_gcm::AesGcm::<aes::Aes192, aes_gcm::aead::consts::U12>::new_from_slice(&key).unwrap().encrypt(n, p).unwrap(),
                    _ => aes_gcm::Aes256Gcm::new_from_slice(&key).unwrap().encrypt(n, p).unwrap(),
                };
                assert_eq!(hex::encode(out), f[5]);
            }
            "ccp" => {
                let (key, nonce, pt, aad) = (d(1), d(2), d(3), d(4));
                let c = chacha20poly1305::ChaCha20Poly1305::new_from_slice(&key).unwrap();
                let out = c.encrypt(chacha20poly1305::Nonce::from_slice(&nonce), Payload { msg: &pt, aad: &aad }).unwrap();
                assert_eq!(hex::encode(out), f[5]);
            }
            "xccp" => {
                let (key, nonce, pt, aad) = (d(1), d(2), d(3), d(4));
                let c = chacha20poly1305::XChaCha20Poly1305::new_from_slice(&key).unwrap();
                let out = c.encrypt(chacha20poly1305::XNonce::from_slice(&nonce), Payload { msg: &pt, aad: &aad }).unwrap();
                assert_eq!(hex::encode(out), f[5]);
            }
            "poly1305" => {
                let key = d(1);
                let msg = d(2);
                let tag = poly1305::Poly1305::new(poly1305::Key::from_slice(&key)).compute_unpadded(&msg);
                assert_eq!(hex::encode(tag), f[3]);
            }
            "chacha20" => {
                let (key, nonce, input) = (d(1), d(2), d(4));
                let ctr: u32 = f[3].parse().unwrap();
                let mut c = chacha20::ChaCha20::new_from_slices(&key, &nonce).unwrap();
                c.seek(ctr as u64 * 64);
                let mut buf = input.clone();
                c.apply_keystream(&mut buf);
                assert_eq!(hex::encode(buf), f[5]);
            }
            "hchacha20" => {
                let key = d(1);
                let nonce = d(2);
                let out = chacha20::hchacha::<chacha20::cipher::consts::U10>(chacha20::Key::from_slice(&key), chacha20::cipher::generic_array::GenericArray::from_slice(&nonce));
                assert_eq!(hex::encode(out), f[3]);
            }
            other => panic!("unknown {}", other),
        }
        *counts.entry(f[0].to_string()).or_insert(0) += 1;
    }
    println!("rust agrees: {:?} (skipped {} non-12-byte-nonce GCM lines)", counts, skipped);
}

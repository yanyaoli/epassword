use pbkdf2::pbkdf2_hmac;
use sha2::{Digest, Sha256, Sha512};

pub const OLD_CHARS: &[u8] =
    b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789!@#$%^&*()_+-=";
pub const NEW_CHARS: &[u8] =
    b"ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789_";

pub const V2_PBKDF2_ITERATIONS: u32 = 210_000;
pub const V2_DERIVED_BYTES: usize = 64;
pub const V2_SALT_PREFIX: &str = "epassword:v2:";

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CharSetVersion {
    Old,
    New,
}

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum CryptoMode {
    V1,
    V2,
}

impl CryptoMode {
    pub fn label(self) -> &'static str {
        match self {
            CryptoMode::V1 => "v1",
            CryptoMode::V2 => "v2",
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub struct EncryptResult {
    pub password: String,
    pub mode: CryptoMode,
}

pub fn get_chars(version: CharSetVersion) -> &'static [u8] {
    match version {
        CharSetVersion::New => NEW_CHARS,
        CharSetVersion::Old => OLD_CHARS,
    }
}

pub fn sha256_bytes(message: &str) -> [u8; 32] {
    let mut hasher = Sha256::new();
    hasher.update(message.as_bytes());
    hasher.finalize().into()
}

/// v1 mapping: 100% byte-for-byte compatible with TypeScript `hashToPasswordV1`.
pub fn hash_bytes_to_password_v1(hash: &[u8; 32], version: CharSetVersion) -> String {
    let chars = get_chars(version);
    let mut out = String::with_capacity(16);

    out.push(chars[(hash[0] as usize) % 26] as char);
    out.push(chars[26 + ((hash[1] as usize) % 26)] as char);
    out.push(chars[52 + ((hash[2] as usize) % 10)] as char);
    if version == CharSetVersion::New {
        out.push(chars[62] as char);
    } else {
        out.push(chars[62 + ((hash[3] as usize) % 14)] as char);
    }

    for &b in &hash[4..16] {
        out.push(chars[(b as usize) % chars.len()] as char);
    }

    out
}

fn read_u16_be(bytes: &[u8], offset: usize) -> usize {
    (((bytes[offset] as u16) << 8) | (bytes[offset + 1] as u16)) as usize
}

/// v2 mapping: 100% identical to TypeScript `bytesToPasswordV2`.
pub fn bytes_to_password_v2(bytes: &[u8; V2_DERIVED_BYTES], version: CharSetVersion) -> String {
    let chars = get_chars(version);
    let mut result: Vec<u8> = Vec::with_capacity(16);

    result.push(chars[read_u16_be(bytes, 0) % 26]);
    result.push(chars[26 + (read_u16_be(bytes, 2) % 26)]);
    result.push(chars[52 + (read_u16_be(bytes, 4) % 10)]);
    if version == CharSetVersion::New {
        result.push(chars[62]);
    } else {
        result.push(chars[62 + (read_u16_be(bytes, 6) % 14)]);
    }

    for i in 4..16 {
        let idx = read_u16_be(bytes, i * 2) % chars.len();
        result.push(chars[idx]);
    }

    // Deterministic Fisher-Yates shuffle using bytes 32..61
    let mut offset = 32;
    for i in (1..result.len()).rev() {
        let j = read_u16_be(bytes, offset) % (i + 1);
        offset += 2;
        result.swap(i, j);
    }

    String::from_utf8(result).expect("charset is pure ASCII")
}

pub fn derive_v2_bytes(platform_input: &str, personal_salt: &str) -> [u8; V2_DERIVED_BYTES] {
    let salt = format!("{V2_SALT_PREFIX}{platform_input}");
    let mut derived = [0u8; V2_DERIVED_BYTES];
    pbkdf2_hmac::<Sha512>(
        personal_salt.as_bytes(),
        salt.as_bytes(),
        V2_PBKDF2_ITERATIONS,
        &mut derived,
    );
    derived
}

pub fn encrypt_password(
    input: &str,
    version: CharSetVersion,
    personal_salt: Option<&str>,
) -> EncryptResult {
    let trimmed_salt = personal_salt.map(str::trim).unwrap_or("");
    if !trimmed_salt.is_empty() {
        let derived = derive_v2_bytes(input, trimmed_salt);
        return EncryptResult {
            password: bytes_to_password_v2(&derived, version),
            mode: CryptoMode::V2,
        };
    }

    let hash = sha256_bytes(input);
    EncryptResult {
        password: hash_bytes_to_password_v1(&hash, version),
        mode: CryptoMode::V1,
    }
}

/// CSPRNG random password generator using rejection sampling (no modulo bias).
pub fn generate_random_password(length: usize, version: CharSetVersion) -> Result<String, String> {
    let chars = get_chars(version);
    let max_valid = (256usize / chars.len()) * chars.len();
    let mut out = String::with_capacity(length);
    let mut buf = [0u8; 32];

    while out.len() < length {
        getrandom::getrandom(&mut buf).map_err(|e| format!("CSPRNG error: {e}"))?;
        for &b in &buf {
            if out.len() >= length {
                break;
            }
            if (b as usize) < max_valid {
                out.push(chars[(b as usize) % chars.len()] as char);
            }
        }
    }

    Ok(out)
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn v1_is_deterministic_and_16_chars() {
        let a = encrypt_password("github", CharSetVersion::Old, None);
        let b = encrypt_password("github", CharSetVersion::Old, Some("   "));
        assert_eq!(a.mode, CryptoMode::V1);
        assert_eq!(a.password, b.password);
        assert_eq!(a.password.len(), 16);
    }

    #[test]
    fn v2_differs_from_v1_and_is_deterministic() {
        let v1 = encrypt_password("github", CharSetVersion::Old, None);
        let v2a = encrypt_password("github", CharSetVersion::Old, Some("my-secret-pepper-phrase"));
        let v2b = encrypt_password("github", CharSetVersion::Old, Some("my-secret-pepper-phrase"));
        let v2c = encrypt_password("gitlab", CharSetVersion::Old, Some("my-secret-pepper-phrase"));

        assert_eq!(v2a.mode, CryptoMode::V2);
        assert_eq!(v2a.password.len(), 16);
        assert_eq!(v2a.password, v2b.password);
        assert_ne!(v2a.password, v1.password);
        assert_ne!(v2a.password, v2c.password);
    }

    #[test]
    fn random_password_length_and_charset() {
        let p = generate_random_password(16, CharSetVersion::New).unwrap();
        assert_eq!(p.len(), 16);
        assert!(p.bytes().all(|b| NEW_CHARS.contains(&b)));
    }
}
